package agent

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	keadata "isc.org/stork/daemondata/kea"
	"isc.org/stork/datamodel/daemonname"

	"github.com/fsnotify/fsnotify"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)

const (
	// IPv4 Lease Memfile Column Indices below.
	v4IPAddr        = 0
	v4HWAddr        = 1
	v4ClientID      = 2
	v4ValidLifetime = 3
	v4Expire        = 4
	v4Subnet        = 5
	v4FQDNFwdUpdate = 6
	v4FQDNRevUpdate = 7
	v4Hostname      = 8
	v4State         = 9
	v4UserCtx       = 10
	v4PoolID        = 11
	v4ColCount      = 12 // Update this if a new column is added.
	// IPv6 Lease Memfile Column Indices below.
	v6IPAddr        = 0
	v6DUID          = 1
	v6ValidLifetime = 2
	v6Expire        = 3
	v6Subnet        = 4
	v6PrefLifetime  = 5
	v6LeaseType     = 6
	v6IAID          = 7
	v6Prefix        = 8
	v6FQDNFwdUpdate = 9
	v6FQDNRevUpdate = 10
	v6Hostname      = 11
	v6HWAddr        = 12
	v6State         = 13
	v6UserCtx       = 14
	v6HWType        = 15
	v6HWAddrSource  = 16
	v6PoolID        = 17
	v6ColCount      = 18 // Update this if a new column is added.
)

// The maximum number of lease updates that a MemfileSnooper will store. As
// of writing this, the Lease structure is 152 bytes. 100,000 updates limit
// each MemfileSnooper to consuming ~15 MB of RAM.
const LeaseUpdateCountLimit = 100_000

// ErrHeaders is an error indicating that the row could not be processed
// because it contains lease file headers.  It must be declared like this
// so that I can compare it with `errors.Is` in order to squash the warning
// about it. (Warning every time LFC runs is noisy for no reason.)
var ErrHeaders = errors.New("cannot parse column headers as a lease structure")

// A regular expression which matches Kea's CSV file escape sequences.
var keaCSVEscapeRegex = regexp.MustCompile(`&#x[0-9a-f][0-9a-f]`)

// How does this module work?
// Users of this module are expected to create a RowSource, then feed its output one-at-a-time into ParseRowAsLease4 or ParseRowAsLease6.
// This creates a pipeline of goroutines connected with channels which looks like this:
//
// +----------+   +-----------+   +----------+
// | FsNotify +-->| RowSource +-->| (caller) |
// +----------+   +-----------+   +----------+

// checkUint32 parses an input string as a uint32, or returns a nicely formatted error
// which explains the problem.
func checkUint32(input string, fieldName string) (uint32, error) {
	input64, err := strconv.ParseUint(input, 10, 32)
	if err != nil {
		return 0, errors.Wrapf(err, "%s is not a valid uint32: %s", fieldName, input)
	}
	return uint32(input64), nil
}

// Reverse the XML-like escaping done to certain CSV lease file fields.
//
// Kea applies a peculiar kind of escaping to some of the fields in the lease
// CSV file in order to avoid making an invalid CSV file. Instead of following
// conventional and widely supported CSV quoting rules, comma characters are
// converted to a thing that looks like an XML numeric (hexadecimal) character
// reference, but without the trailing semicolon. The decoder here mimics the
// decoder in Kea, so if Kea starts escaping some other characters in the
// future, this function should be able to stay the same.
func unescapeKeaCSVField(field string) string {
	return keaCSVEscapeRegex.ReplaceAllStringFunc(field, func(escSeq string) string {
		// Kea performs this transformation using the escapeCharacters function
		// (src/lib/util/csv_file.cc:455,
		// (https://gitlab.isc.org/isc-projects/kea/-/blob/cb234dc5eb609c421ae954fc5efeabbf71177954/src/lib/util/csv_file.cc#L455),
		// which is called in append (src/lib/dhcpsrv/csv_lease_file4.cc:71):
		// https://gitlab.isc.org/isc-projects/kea/-/blob/cb234dc5eb609c421ae954fc5efeabbf71177954/src/lib/dhcpsrv/csv_lease_file4.cc#L71
		// and append (src/lib/dhcpsrv/csv_lease_file6.cc:73):
		// https://gitlab.isc.org/isc-projects/kea/-/blob/cb234dc5eb609c421ae954fc5efeabbf71177954/src/lib/dhcpsrv/csv_lease_file6.cc#L73
		// so the escapes are applied unilaterally to the entire field. It is not
		// necessary to (for example) modify the JSON parser to expect `&#x2c`
		// instead of `,`.
		charCodeStr := strings.TrimPrefix(escSeq, "&#x")
		charCode, err := strconv.ParseInt(charCodeStr, 16, 8)
		if err != nil {
			return escSeq
		}
		return string(rune(charCode))
	})
}

// Create a new Lease4 from a CSV row, and the already-parsed values.
func newLease4(record []string, cltt uint64, lifetime uint32) (*keadata.Lease, error) {
	// #2630: Check expected column count before accessing out of array bounds.
	colCount := len(record)
	if colCount < v4ColCount {
		return nil, errors.Errorf("expected %d columns, got %d", v4ColCount, colCount)
	}
	subnet, err := checkUint32(record[v4Subnet], "subnet ID")
	if err != nil {
		return nil, err
	}
	state64, err := strconv.ParseUint(record[v4State], 10, 32)
	if err != nil {
		return nil, errors.Wrap(err, "the lease state is not valid")
	}
	if state64 > math.MaxUint8 {
		return nil, errors.Errorf("the lease state is not valid: %d", state64)
	}
	state := uint32(state64)
	fqdnRev := record[v4FQDNRevUpdate] == "1"
	fqdnFwd := record[v4FQDNFwdUpdate] == "1"
	// It feels wasteful and potentially lossy (due to Go parsing all
	// JSON numbers as float64) to deserialize this into a map and then
	// immediately re-serialize it back to JSON when sending to the
	// Stork server, but then I'd need to do another major refactor to
	// separate the model Lease type from the API lease type, which I
	// already did in the opposite direction per code review request
	// when developing this the first time.
	//
	// #2734: Kea escapes commas in the user context field; Stork must unescape
	// them before handing the string to a JSON parser.
	userCtxStr := unescapeKeaCSVField(record[v4UserCtx])
	var userCtx map[string]any
	if userCtxStr != "" {
		err = json.Unmarshal([]byte(userCtxStr), &userCtx)
		if err != nil {
			return nil, errors.Wrap(err, "the user context is not valid JSON")
		}
	}
	lease := keadata.NewLease4(
		record[v4IPAddr],
		record[v4HWAddr],
		record[v4ClientID],
		cltt,
		lifetime,
		subnet,
		fqdnFwd,
		fqdnRev,
		// #2734: Kea calls the escaped write function for the hostname too.
		unescapeKeaCSVField(record[v4Hostname]),
		state,
		userCtx,
	)
	return &lease, nil
}

// Create a new Lease6 from a CSV row, and the already-parsed values.
func newLease6(record []string, cltt uint64, lifetime uint32) (*keadata.Lease, error) {
	// #2630: Check expected column count before accessing out of array bounds.
	colCount := len(record)
	if colCount < v6ColCount {
		return nil, errors.Errorf("expected %d columns, got %d", v4ColCount, colCount)
	}
	subnet, err := checkUint32(record[v6Subnet], "subnet ID")
	if err != nil {
		return nil, err
	}
	state64, err := strconv.ParseUint(record[v6State], 10, 32)
	if err != nil {
		return nil, errors.Wrap(err, "the lease state is not valid")
	}
	if state64 > math.MaxUint8 {
		return nil, errors.Errorf("the lease state is not valid: %d", state64)
	}
	state := uint32(state64)
	prefixLen64, err := strconv.ParseUint(record[v6Prefix], 10, 8)
	if err != nil {
		return nil, errors.Wrap(err, "the prefix length is not valid")
	}
	var prefixLen uint8
	if prefixLen64 > 128 {
		return nil, errors.Errorf("the prefix length is too long: %d", prefixLen64)
	}
	prefixLen = uint8(prefixLen64)
	fqdnRev := record[v6FQDNRevUpdate] == "1"
	fqdnFwd := record[v6FQDNFwdUpdate] == "1"

	prefLifetime, err := checkUint32(record[v6PrefLifetime], "preferred lifetime")
	if err != nil {
		return nil, err
	}
	iaid, err := checkUint32(record[v6IAID], "IAID")
	if err != nil {
		return nil, err
	}
	hwtypeStr := record[v6HWType]
	var hwtype *uint32
	if hwtypeStr != "" {
		hwtypeUint, err := checkUint32(hwtypeStr, "HWType")
		if err != nil {
			return nil, err
		}
		hwtype = &hwtypeUint
	}
	// #2734: Kea escapes commas in the user context field; Stork must unescape
	// them before handing the string to a JSON parser.
	userCtxStr := unescapeKeaCSVField(record[v6UserCtx])
	var userCtx map[string]any
	if userCtxStr != "" {
		err = json.Unmarshal([]byte(userCtxStr), &userCtx)
		if err != nil {
			return nil, errors.Wrap(err, "the user context is not valid JSON")
		}
	}

	lease := keadata.NewLease6(
		record[v6IPAddr],
		record[v6DUID],
		record[v6LeaseType],
		cltt,
		lifetime,
		subnet,
		prefLifetime,
		iaid,
		prefixLen,
		fqdnFwd,
		fqdnRev,
		// #2734: Kea calls the escaped write function for the hostname too.
		unescapeKeaCSVField(record[v6Hostname]),
		record[v6HWAddr],
		state,
		userCtx,
		hwtype,
		record[v6HWAddrSource],
	)
	return &lease, nil
}

// A thing which produces parsed rows from a CSV file as the file changes.
type RowSource interface {
	// Start doing whatever work the RowSource is doing to find rows. The
	// `chan []string` will receive rows one at a time as they are added to the
	// lease memfile. The `chan [][]string` will receive one batch of rows each
	// time the LFC process runs, containing all of the rows that are still in
	// the file.
	Start() (chan []string, chan [][]string)
	EnsureWatching(path string) error
	Stop()
}

// A tool to produce rows from a CSV lease file over time, efficiently.
//
// RowSource watches a file using the `fsnotify` library and emits string slices
// as produced by the CSV parser. The slices are provided through the `results`
// channel. RowSource will pay attention to file rename and replacement events.
// When the watched file is renamed, it will be read one last time to process any
// data that may have been written prior to the rename, and then it will wait for a
// new file to appear with the original name. It will also look for a file with
// the same name, but `.2` appended, as this contains leases that were the result
// of an LFC cleanup. Leases from this file will be emitted on a second channel,
// in one batch each time LFC happens.
type FSNotifyRowSource struct {
	path            string
	lfcPath         string
	results         chan []string
	postLFCContents chan [][]string
	memfile         *os.File
	reader          *csv.Reader
	watcher         *fsnotify.Watcher
	running         bool
	stop            chan bool
	lastSeen        []string
}

// Create a new RowSource which watches the file described by `path`.
// When `error` is non-nil, the first return value is undefined.
func NewRowSource(path string) (RowSource, error) {
	realPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	lfcPath := realPath + ".2"
	results := make(chan []string, 1)
	postLFCContents := make(chan [][]string, 1)
	stop := make(chan bool)
	memfile, err := os.Open(realPath)
	if err != nil {
		return nil, err
	}
	// Don't open the LFC file here, because:
	// a) it might not exist yet, and
	// b) it's better not to hold the file handle open constantly when we only
	//    use it for a few milliseconds each time LFC finishes.
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	err = watcher.Add(filepath.Dir(realPath))
	if err != nil {
		return nil, err
	}
	reader := csv.NewReader(memfile)
	// #2734: Kea uses a custom encoding for putting JSON into the memfile (user
	// context). It is incompatible with standard CSV quoting rules.
	reader.LazyQuotes = true
	rs := FSNotifyRowSource{
		realPath,
		lfcPath,
		results,
		postLFCContents,
		memfile,
		reader,
		watcher,
		false,
		stop,
		[]string{},
	}
	log.WithField("file", path).Info("Watching file")
	return &rs, nil
}

// Read the watched file and emit rows into the channel until reaching EOF.
func (rs *FSNotifyRowSource) readToEOF() {
	for {
		log.Trace("readToEOF: start of loop")
		record, err := rs.reader.Read()
		if errors.Is(err, io.EOF) {
			log.Trace("readToEOF: end of loop because of EOF")
			return
		}
		if err != nil {
			log.WithError(err).Error("readToEOF: Failed to read file, stopping loop")
			return
		}
		log.WithField("record", record).Trace("readToEOF: read row from watched file")
		if slices.Equal(rs.lastSeen, record) {
			log.Trace("readToEOF: skipping sending this row to channel because it's the same as the last seen row.")
		} else {
			log.WithField("row", record).Trace("readToEOF: sent row to channel")
			rs.results <- record
			rs.lastSeen = record
		}
	}
}

// readToEOFAfterLFC reads the watched file and collects the rows up to EOF, then
// sends that whole list of rows through the postLFCContents channel.
func (rs *FSNotifyRowSource) readToEOFAfterLFC() {
	lfcFile, err := os.Open(rs.lfcPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.WithField("lfcPath", rs.lfcPath).
				Trace("readToEOFAfterLFC: LFC file does not exist, which is fine")
			return
		}
		log.WithError(err).Warn("unable to open post-LFC lease file")
		return
	}
	defer lfcFile.Close()
	lfcReader := csv.NewReader(lfcFile)
	results := make([][]string, 0)
	for {
		log.Trace("Start of readToEOFAfterLFC loop")
		record, err := lfcReader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			log.WithError(err).Error("Failed to read file, stopping loop")
			break
		}
		log.WithField("record", record).Trace("Read row from watched file")
		results = append(results, record)
	}
	rs.postLFCContents <- results
}

// Reopen the watched file (after it was renamed or deleted).
func (rs *FSNotifyRowSource) reopen() error {
	log.Trace("reopen: trying to reopen log file")
	// If it's already closed, the error doesn't matter.
	rs.memfile.Close()
	memfile, err := os.Open(rs.path)
	if errors.Is(err, os.ErrNotExist) {
		// If the file doesn't exist, fsnotify should tell us when it is created.
		log.Trace("reopen: log file doesn't exist")
		return nil
	} else if err != nil {
		log.WithError(err).Trace("reopen: other fs error")
		return err
	}
	log.Trace("reopen: reopened log file")
	rs.memfile = memfile
	rs.reader = csv.NewReader(memfile)
	// According to the documentation, this isn't necessary. However, at least
	// on macOS, kqueue doesn't seem to add watches for files newly created in an
	// already-watched directory.
	err = rs.watcher.Add(rs.path)
	if err != nil {
		return err
	}
	// Don't read the file again here, otherwise it might read the first row twice.
	return nil
}

// Start a background goroutine which watches the file and puts CSV-parsed rows
// into the first channel, and all of the CSV-parsed rows that are still in the
// file after LFC into the second channel.
func (rs *FSNotifyRowSource) Start() (chan []string, chan [][]string) {
	// Don't start two of them.
	if rs.running {
		return rs.results, rs.postLFCContents
	}
	go func() {
		// Ensure that we read everything that's already in the file when this starts.
		rs.readToEOFAfterLFC()
		rs.readToEOF()
		for {
			select {
			case <-rs.stop:
				return
			case err, ok := <-rs.watcher.Errors:
				if !ok {
					log.Error("Watcher error: channel closed")
					return
				}
				log.WithError(err).Error("Received error from watcher")
			case event, ok := <-rs.watcher.Events:
				log.WithField("event", event).Debug("FsNotify event received")
				if !ok {
					log.Warn("Failed to read from watcher events channel")
					return
				}
				switch event.Name {
				case rs.path:
					// These are ordered intentionally; one event can have several of these flags set:
					// * Chmod is not checked because it doesn't convey useful information for this system.
					// * Delete and rename are checked first because those indicate kea-lfc is running.
					// * Create is checked after delete/rename and before write so that the file descriptor can be opened prior to reading from the file.
					// * Write and create are checked after delete/remove because different and higher-priority steps must occur first in order to ensure the right data is being read.
					if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
						err := rs.reopen()
						if err != nil {
							log.WithError(err).Debug("Failed to reopen log file after REMOVE or RENAME; waiting for it to reappear")
						}
					}
					if event.Has(fsnotify.Create) {
						err := rs.reopen()
						if err != nil {
							log.WithError(err).Error("Failed to reopen log file after CREATE event")
							return
						}
					}
					if event.Has(fsnotify.Write) {
						rs.readToEOF()
					}
				case rs.lfcPath:
					if event.Has(fsnotify.Rename) || event.Has(fsnotify.Create) {
						rs.readToEOFAfterLFC()
					}
				default:
					log.WithField("file", event.Name).Debug("Ignoring event for other file")
				}
			}
		}
	}()
	rs.running = true
	return rs.results, rs.postLFCContents
}

// Stop the background goroutine. After this function is called, the RowSource cannot be reused.
func (rs *FSNotifyRowSource) Stop() {
	if !rs.running {
		return
	}
	// Send the stop signal first so that the unbuffered channel doesn't hang
	// forever waiting for the already-ended loop to take the stop signal out.
	rs.stop <- true
	rs.watcher.Close()
	rs.memfile.Close()
	close(rs.results)
	close(rs.postLFCContents)
	rs.running = false
}

// Ensure that the RowSource is watching the named file. If this is the same
// file as it was already watching, no state is changed. If it is a different
// file, the RowSource is stopped, reset to examine the new file, and then
// started again.
func (rs *FSNotifyRowSource) EnsureWatching(path string) error {
	if !rs.running {
		return nil
	}
	realPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	// Don't do anything if it's the same file.
	if realPath == rs.path {
		return nil
	}
	// Don't call rs.Stop() because it closes the channel, which makes things more difficult for consumers of this API.
	// Also, send the stop signal first so that the unbuffered channel doesn't hang
	// forever waiting for the already-ended loop to take the stop signal out.
	rs.stop <- true
	rs.watcher.Close()
	rs.memfile.Close()
	rs.running = false

	rs.path = realPath

	rs.memfile, err = os.Open(realPath)
	if err != nil {
		return err
	}
	rs.watcher, err = fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	err = rs.watcher.Add(filepath.Dir(realPath))
	if err != nil {
		return err
	}
	rs.reader = csv.NewReader(rs.memfile)
	rs.Start()
	return nil
}

// Parse the "Expire" and "Lifetime" columns of the provided into uint64s.
func parseExpireLifetime(record []string, expireIdx, lifetimeIdx int) (uint64, uint32, error) {
	expire, err := strconv.ParseUint(record[expireIdx], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	lifetime64, err := strconv.ParseUint(record[lifetimeIdx], 10, 32)
	lifetime := uint32(lifetime64)
	return expire, lifetime, err
}

// Parse the provided row as a [Lease4]. If the row's CLTT is less than (older
// than) minCLTT, this parser will return nil and also a nil error.
func ParseRowAsLease4(record []string, minCLTT uint64) (*keadata.Lease, error) {
	if len(record) == 0 {
		return nil, errors.New("cannot parse empty slice as a lease structure")
	}
	if record[0] == "address" {
		return nil, ErrHeaders
	}
	if strings.Contains(record[0], ":") {
		return nil, errors.Errorf("'%s' contains a colon: unexpected IPv6 address", record[0])
	}
	expire, lifetime, err := parseExpireLifetime(record, v4Expire, v4ValidLifetime)
	if err != nil {
		return nil, errors.Wrap(err, "the expiry or valid_lifetime values were not valid")
	}
	// Infinite-lifetime leases are stored as 0xFFFFFFFF. This will need to be
	// refactored come 2038.
	cltt := expire - uint64(lifetime)
	if cltt < minCLTT {
		return nil, nil
	}
	lease, err := newLease4(record, cltt, lifetime)
	if err != nil {
		return nil, err
	}
	return lease, nil
}

// Parse the provided row as a [Lease6]. If the row's CLTT is less than (older
// than) minCLTT, this parser will return nil and also a nil error.
func ParseRowAsLease6(record []string, minCLTT uint64) (*keadata.Lease, error) {
	if len(record) == 0 {
		return nil, errors.New("cannot parse empty sljice as a lease structure")
	}
	if record[0] == "address" {
		return nil, ErrHeaders
	}
	if strings.Contains(record[0], ".") {
		return nil, errors.Errorf("'%s' contains a dot: unexpected IPv4 address", record[0])
	}
	expire, lifetime, err := parseExpireLifetime(record, v6Expire, v6ValidLifetime)
	if err != nil {
		return nil, errors.Wrap(err, "the expiry or valid_lifetime values were not valid")
	}
	cltt := expire - uint64(lifetime)
	if cltt < minCLTT {
		return nil, nil
	}
	lease, err := newLease6(record, cltt, lifetime)
	if err != nil {
		return nil, err
	}
	return lease, nil
}

// A tool which uses a RowSource to collect rows from a CSV file, parses them as
// lease updates, and stores them in memory for later querying by the rest of
// the agent. This tool must always collect *lease updates*, not just the
// current state of the leases.
type MemfileSnooper interface {
	Start() error
	Stop()
	EnsureWatching(path string) error
	GetSnapshot() []*keadata.Lease
}

// The underlying real type for MemfileSnooper, which does actual work (as distinct from a mock one, generated for tests).
type RealMemfileSnooper struct {
	kind                daemonname.Name
	rs                  RowSource
	lastCLTT            uint64
	leaseUpdates        []*keadata.Lease
	leaseUpdateCountMax int
	running             bool
	stop                chan bool
	mutex               sync.Mutex
	parser              func([]string, uint64) (*keadata.Lease, error)
}

// Create a new MemfileSnooper (the Real kind) for a given daemon and using a
// given RowSource.
func NewMemfileSnooper(updateLimit int, kind daemonname.Name, rs RowSource) (MemfileSnooper, error) {
	ms := RealMemfileSnooper{
		kind:                kind,
		rs:                  rs,
		leaseUpdates:        make([]*keadata.Lease, 0),
		leaseUpdateCountMax: updateLimit,
		stop:                make(chan bool),
	}
	switch kind {
	case daemonname.DHCPv4:
		ms.parser = ParseRowAsLease4
	case daemonname.DHCPv6:
		ms.parser = ParseRowAsLease6
	default:
		return nil, errors.New("MemfileSnooper cannot snoop lease memfiles for daemons other than DHCPv4 and DHCPv6.")
	}
	return &ms, nil
}

// A structure to use as the key for identifying duplicate leases.
type leaseKey struct {
	// The IPv[46] address that was leased.
	IP string
	// The MAC address of the client which requested the lease.
	HWAddr string
	// The DUID of the client which requested the lease.
	DUID string
	// The ClientID of the client which requested the lease.
	ClientID string
}

// newLeaseKey creates a new [leaseKey] from the appropriate fields of
// a [keadata.Lease].
func newLeaseKey(lease *keadata.Lease) leaseKey {
	return leaseKey{
		IP:       lease.IPAddress,
		HWAddr:   lease.HWAddress,
		DUID:     lease.DUID.String(),
		ClientID: lease.ClientID.String(),
	}
}

// Retrieve a snapshot of the current leases (ignoring older lease updates
// which have been followed by new data) without taking any locks. The caller
// is responsible for ensuring that the mutex is locked for whatever duration is
// appropriate (which may be longer than a call of this function if it needs
// to use the result to make another change to leaseUpdates).
func (ms *RealMemfileSnooper) getSnapshotLockless() []*keadata.Lease {
	log.Trace("getSnapshotLockless: beginning snapshot processing")
	snapshot := make([]*keadata.Lease, 0)
	index := map[leaseKey]int{}
	// Set which contains integer indexes of leases that should be deleted
	// from the final snapshot. Done this way so as to avoid messing up all
	// of the saved indexes in `snapshot`.
	deletedIndices := map[int]struct{}{}
	for _, lease := range ms.leaseUpdates {
		key := newLeaseKey(lease)
		log.
			WithFields(map[string]any{
				"lease": lease,
				"key":   key,
			}).
			Trace("getSnapshotLockless: inspecting lease")
		if existsIdx, exists := index[key]; exists {
			existingLease := snapshot[existsIdx]
			log.WithField("existingLease", existingLease).Trace("getSnapshotLockless: matches existing lease")
			// Delete the lease from the snapshot if it was deleted or is expired.
			switch {
			case !lease.DeletedAt.IsZero() || lease.State == keadata.LeaseStateExpiredReclaimed || lease.State == keadata.LeaseStateReleased:
				log.Trace("getSnapshotLockless: deleting lease because it's deleted or expired")
				delete(index, key)
				deletedIndices[existsIdx] = struct{}{}
			case lease.CLTT >= existingLease.CLTT:
				log.Trace("getSnapshotLockless: replacing lease because it's newer")
				snapshot[existsIdx] = lease
			default:
				log.
					WithFields(map[string]any{
						"state":        lease.State,
						"deletedAt":    lease.DeletedAt,
						"cltt":         lease.CLTT,
						"existingCLTT": existingLease.CLTT,
					}).
					Trace("getSnapshotLockless: ignoring lease because CLTT is older than one already observed")
			}
		} else {
			log.Trace("getSnapshotLockless: lease is new")
			// Don't add to the snapshot if the lease is already deleted or expired.
			if lease.DeletedAt.IsZero() && lease.State != keadata.LeaseStateExpiredReclaimed && lease.State != keadata.LeaseStateReleased {
				log.Trace("getSnapshotLockless: added lease to snapshot")
				snapshot = append(snapshot, lease)
				index[key] = len(snapshot) - 1
			} else {
				log.
					WithFields(map[string]any{
						"deletedAt": lease.DeletedAt,
						"state":     lease.State,
					}).
					Trace("getSnapshotLockless: not adding lease to snapshot because it's deleted/expired")
			}
		}
	}
	// Remove all of the deleted leases in one go.
	finalSnapshot := make([]*keadata.Lease, 0, len(snapshot))
	for idx, lease := range snapshot {
		_, shouldDelete := deletedIndices[idx]
		if !shouldDelete {
			finalSnapshot = append(finalSnapshot, lease)
		}
	}
	return finalSnapshot
}

// Retrieve a snapshot of the current leases (ignoring older lease updates which
// have been followed by new data).
func (ms *RealMemfileSnooper) GetSnapshot() []*keadata.Lease {
	ms.mutex.Lock()
	snapshot := ms.getSnapshotLockless()
	ms.mutex.Unlock()
	return snapshot
}

// Helper function to ensure the RowSource is watching the right path. Passes
// its arguments directly to RowSource.EnsureWatching() and returns the result
// unmodified.
func (ms *RealMemfileSnooper) EnsureWatching(path string) error {
	return ms.rs.EnsureWatching(path)
}

// Stop collecting leases. The MemfileSnooper cannot be used again after calling
// this function.
func (ms *RealMemfileSnooper) Stop() {
	if !ms.running {
		return
	}
	ms.stop <- true
	ms.rs.Stop()
	ms.running = false
}

func (ms *RealMemfileSnooper) appendLease(lease *keadata.Lease) {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()
	currentLen := len(ms.leaseUpdates)
	if currentLen < ms.leaseUpdateCountMax {
		ms.leaseUpdates = append(ms.leaseUpdates, lease)
		ms.lastCLTT = lease.CLTT
		return
	}
	snapshot := ms.getSnapshotLockless()
	if len(snapshot) == currentLen {
		// Log an error and intentionally do not update the data. Stale data will prompt an administrator to investigate, and find the log messages indicating the problem.
		log.Errorf("The number of stored lease updates has exceeded the configured memory limit. Set STORK_AGENT_LEASE_TRACKING_MAX_UPDATE_COUNT to a larger number than %d", ms.leaseUpdateCountMax)
		// Future enhancement: remove all defunct leases next, then only fail if the list hasn't shrunk after that.
		// Future enhancement: check whether this lease update obviates a prior one. If it does, remove the old one and insert the new one.
		return
	} else {
		ms.leaseUpdates = snapshot
	}
	ms.leaseUpdates = append(ms.leaseUpdates, lease)
	ms.lastCLTT = lease.CLTT
}

func (ms *RealMemfileSnooper) processLFCSnapshot(snapshot [][]string) {
	// TODO: review the time and memory complexity of this function if we have
	// performance problems.
	leasesInSnapshot := map[leaseKey]*keadata.Lease{}
	// Step 1: parse the rows of the LFC snapshot into lease structures and build
	// an index of them, keyed on IP/DUID/MAC/ClientID.
	for _, row := range snapshot {
		// Always use CLTT 0 so that none of the rows are suppressed;
		// we need duplicates to tell what was deleted.
		parsed, err := ms.parser(row, 0)
		if err != nil {
			if !errors.Is(err, ErrHeaders) {
				log.WithError(err).WithField("record", row).Warn("Unable to parse this lease record")
			}
			continue
		}
		if parsed == nil {
			log.WithField("row", row).Warn("Lease record contained a negative Client Last Transaction Time, which is nonsense, something is probably wrong")
			continue
		}
		key := newLeaseKey(parsed)
		leasesInSnapshot[key] = parsed
	}
	deletedNow := time.Now()
	ms.mutex.Lock()
	defer ms.mutex.Unlock()
	// Step 2: Check each lease update that has been stored so far against the
	// index of leases from the LFC snapshot. Mark the lease update as deleted if
	// it does not appear in the LFC snapshot. Mark the LFC snapshot entry as used
	// if it matched a lease update that's already known about.
	snapshotLeasesUsed := map[leaseKey]any{}
	for _, update := range ms.leaseUpdates {
		if !update.DeletedAt.IsZero() {
			continue
		}
		key := newLeaseKey(update)
		snapshotLease, isStillInLeasefile := leasesInSnapshot[key]
		if !isStillInLeasefile || snapshotLease.State == keadata.LeaseStateExpiredReclaimed || snapshotLease.State == keadata.LeaseStateReleased {
			update.DeletedAt = deletedNow
		} else if isStillInLeasefile {
			snapshotLeasesUsed[key] = true
		}
	}
	// Step 3: The LFC snapshot leases that aren't marked as used are leases which
	// correspond to updates that the agent did not see. Put those leases into
	// history of updates.
	for key, snapshotLease := range leasesInSnapshot {
		_, snapshotLeaseUsed := snapshotLeasesUsed[key]
		if !snapshotLeaseUsed {
			ms.leaseUpdates = append(ms.leaseUpdates, snapshotLease)
		}
	}
}

// Begin collecting leases. The MemfileSnooper takes care of starting the
// RowSource; the caller does not need to do that too.
func (ms *RealMemfileSnooper) Start() error {
	if ms.running {
		return errors.New("This snooper is already running.")
	}
	channel, lfcSnapshots := ms.rs.Start()
	go func() {
		for {
			select {
			case <-ms.stop:
				return
			case snapshot, ok := <-lfcSnapshots:
				if !ok {
					return
				}
				ms.processLFCSnapshot(snapshot)
			case row, ok := <-channel:
				if !ok {
					return
				}
				parsed, err := ms.parser(row, ms.lastCLTT)
				if err != nil {
					// #2522: don't log a warning about headers. It happens every time LFC
					// runs, and therefore creates log noise that makes finding other issues
					// more difficult for no reason.
					if !errors.Is(err, ErrHeaders) {
						log.WithError(err).Warn("Unable to parse this lease record")
					}
					continue
				}
				if parsed == nil {
					// This is normal; it happens when the row is older than the most recent CLTT.
					continue
				}
				ms.appendLease(parsed)
			}
		}
	}()
	ms.running = true
	return nil
}
