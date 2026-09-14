package agent

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	gomock "go.uber.org/mock/gomock"

	keadata "isc.org/stork/daemondata/kea"
	"isc.org/stork/datamodel/daemonname"
	storkutil "isc.org/stork/util"
)

//go:generate go tool mockgen -source memfilesnooper.go -package=agent -destination=memfilesnoopermock_test.go -mock_names=RowSource=MockRowSource,MemfileSnooper=MockMemfileSnooper isc.org/agent RowSource,MemfileSnooper

// Write the lines from input to the file in output one at a time, syncing the
// file to encourage the changes to reach the disk and trigger a filesystem
// event.
func writeToLeasefile(input string, output *os.File) error {
	defer output.Close()
	infile, err := os.Open(input)
	if err != nil {
		return err
	}
	defer infile.Close()
	lf := []byte{'\n'}
	scanner := bufio.NewScanner(infile)
	for scanner.Scan() {
		bytes := scanner.Bytes()
		line := string(bytes)
		output.Write(bytes)
		output.Write(lf)
		output.Sync()
		log.WithField("line", line).Trace("Wrote line")
	}
	return nil
}

// Write the lines from input1 to the file in output1 one at a time and emits a
// value to the read channel. Then it waits for the write channel to emit a
// value. Next, rename output1 to output2, reopen output1, and write the lines
// from input2 to output1 (as before). Then emits a value to the read channel.
func writeToLeasefileWithWaitAndSwap(input1 string, input2 string, output1 *os.File, output2 *os.File, readCh, writeCh chan struct{}) error {
	output1Name := output1.Name()
	output2Name := output2.Name()
	err := writeToLeasefile(input1, output1)
	if err != nil {
		return err
	}
	output2.Close()
	os.Remove(output2Name)
	os.Rename(output1Name, output2Name)

	// Send a signal to the readCh to indicate that the first section is done,
	// then wait for a signal to continue with the second section.
	readCh <- struct{}{}
	<-writeCh

	output1Again, err := os.OpenFile(output1Name, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	err = writeToLeasefile(input2, output1Again)
	readCh <- struct{}{}
	return err
}

var errChanClosed = errors.New("channel closed unexpectedly")

// Read up to `limit` rows from `c`.
func readChanToLimit(c chan []string, limit int) ([][]string, error) {
	results := make([][]string, 0, limit)
	for len(results) < limit {
		select {
		case row, ok := <-c:
			if !ok {
				return results, errChanClosed
			}
			log.WithField("row", row).Trace("readChanToLimit: got row")
			results = append(results, row)
		case <-time.After(time.Second):
			return results, errors.New("timed out")
		}
	}
	return results, nil
}

// Confirm that RowSource reads the expected amount of data from a file in the
// simple case where the data is already there and no following is necessary.
func TestRowSourceExistingFile(t *testing.T) {
	// Arrange
	infile := "testdata/small-leases4.csv"
	expected0 := []string{
		"address",
		"hwaddr",
		"client_id",
		"valid_lifetime",
		"expire",
		"subnet_id",
		"fqdn_fwd",
		"fqdn_rev",
		"hostname",
		"state",
		"user_context",
		"pool_id",
	}
	expected1 := []string{
		"192.110.111.2",
		"03:00:00:00:00:00",
		"01:03:00:00:00:00:00",
		"3600",
		"1761257849",
		"123",
		"0",
		"0",
		"",
		"0",
		"",
		"0",
	}
	rowsource, err := NewRowSource(infile)
	require.NoError(t, err)

	// Act
	channel, _ := rowsource.Start()
	defer rowsource.Stop()
	actual, err := readChanToLimit(channel, 4)
	// Assert

	require.NoError(t, err, "Got error while reading channel")
	require.Equal(t, expected0, actual[0])
	require.Equal(t, expected1, actual[1])
}

// Confirm that RowSource continues reading rows from a file that is actively
// being written to.
func TestRowSourceContinuesReadingOverTime(t *testing.T) {
	// Arrange
	tmpdir := t.TempDir()
	err := os.MkdirAll(tmpdir, 0o750)
	require.NoError(t, err, "unable to create temporary directory for test execution")

	leasefileName := filepath.Join(tmpdir, "kea-leases4.csv")
	leasefile, err := os.Create(leasefileName)
	require.NoError(t, err, "unable to create temporary leases file")
	defer os.Remove(leasefileName)

	infile := "testdata/small-leases4.csv"
	expected0 := []string{
		"address",
		"hwaddr",
		"client_id",
		"valid_lifetime",
		"expire",
		"subnet_id",
		"fqdn_fwd",
		"fqdn_rev",
		"hostname",
		"state",
		"user_context",
		"pool_id",
	}
	expected1 := []string{
		"192.110.111.2",
		"03:00:00:00:00:00",
		"01:03:00:00:00:00:00",
		"3600",
		"1761257849",
		"123",
		"0",
		"0",
		"",
		"0",
		"",
		"0",
	}
	rowsource, err := NewRowSource(leasefileName)
	require.NoError(t, err)

	// Act
	go writeToLeasefile(infile, leasefile)
	channel, _ := rowsource.Start()
	defer rowsource.Stop()
	actual, err := readChanToLimit(channel, 4)
	// Assert

	require.NoError(t, err, "Got an error when trying to read rows")
	require.Equal(t, expected0, actual[0])
	require.Equal(t, expected1, actual[1])
}

// Confirm that RowSource continues producing rows after the file is swapped
// (a la kea-lfc). Additionally, confirm that RowSource will wait for the Create
// event (and not just error out) if it takes some time for kea-lfc to create
// the new leasefile.
func TestRowSourceFollowsAcrossFileSwap(t *testing.T) {
	delaySettings := []time.Duration{0, 50 * time.Millisecond}

	for _, delay := range delaySettings {
		t.Run(fmt.Sprintf("Delay=%d", delay), func(t *testing.T) {
			// Arrange
			log.Trace("Start of test run")
			tmpdir := t.TempDir()
			err := os.MkdirAll(tmpdir, 0o750)
			require.NoError(t, err, "unable to create temporary directory for test execution")

			preCleanupName := filepath.Join(tmpdir, "kea-leases4.csv")
			preCleanup, err := os.Create(preCleanupName)
			require.NoError(t, err, "unable to create temporary leases file (pre-cleanup)")

			postCleanupName := filepath.Join(tmpdir, "kea-leases4.csv.2")
			postCleanup, err := os.Create(postCleanupName)
			require.NoError(t, err, "unable to create temporary leases file (post-cleanup)")

			infile1 := "testdata/small-leases4.csv"
			infile2 := "testdata/small2-leases4.csv"
			expected1Addr := "192.110.111.2"
			expected2Addr := "192.110.111.5"
			expectedRows1 := 4
			expectedRows2 := 4
			rowsource, err := NewRowSource(preCleanupName)
			require.NoError(t, err)

			readCh := make(chan struct{})
			defer close(readCh)
			writeCh := make(chan struct{})
			defer close(writeCh)

			// Act
			log.Trace("beginning act segment")
			go writeToLeasefileWithWaitAndSwap(
				infile1,
				infile2,
				preCleanup,
				postCleanup,
				readCh,
				writeCh,
			)
			log.Trace("started writeToLeasefileWithWaitAndSwap")
			results, afterLFCChan := rowsource.Start()
			log.Trace("started rowsource")
			defer rowsource.Stop()
			log.Trace("deferred stopping the rowsource")

			// Wait until the first batch of rows has been read before allowing the
			// file swap to proceed.
			<-readCh
			log.Trace("read from readCh")
			parsedRows, collectErr1 := readChanToLimit(results, expectedRows1)
			log.Trace("read chan to limit")
			// Wait for the required delay.
			time.Sleep(delay)

			writeCh <- struct{}{}
			log.Trace("sent to writeCh")

			// Collect the after LFC rows from that channel.
			startupLFCRows := <-afterLFCChan
			afterLFCRows := <-afterLFCChan
			log.WithField("afterLFCRows", afterLFCRows).Trace("stored from afterLFCRows")

			// Wait for the second batch of rows to be read before allowing the hepler
			// to exit
			<-readCh
			log.Trace("read from readCh")
			parsedRows2, collectErr2 := readChanToLimit(results, expectedRows2)
			log.Trace("read chan to limit")

			// Assert
			require.NoError(t, collectErr1)
			require.NoError(t, collectErr2)
			require.Len(t, startupLFCRows, 0)           // Should be nothing in the LFC file
			require.Len(t, parsedRows, expectedRows1)   // Initial file contents
			require.Len(t, parsedRows2, expectedRows2)  // Second file contents
			require.Len(t, afterLFCRows, expectedRows1) // Same as initial file
			fileBytes, err := os.ReadFile(preCleanupName)
			require.NoError(t, err)
			fileContents := string(fileBytes)
			require.EqualValues(t, expected1Addr, parsedRows[1][0], "complete parse results: %v; file contents: '%s'", parsedRows, fileContents)
			// parsedRows and afterLFCRows should have the same contents
			for idx, parsedRow := range parsedRows {
				afterLFCRow := afterLFCRows[idx]
				require.EqualValues(t, parsedRow[0], afterLFCRow[0], "mismatch between parsed first file and after LFC rows (should be identical)")
			}
			require.EqualValues(t, expected2Addr, parsedRows2[1][0], "complete parse results: %v; file contents: '%s'", afterLFCRows, fileContents)
		})
	}
}

// Confirm that RowSource conitnues producing rows from a file when EnsureWatching is called with the same file path.
func TestRowSourceEnsureWatchingNoChange(t *testing.T) {
	// Arrange
	tmpdir := t.TempDir()
	err := os.MkdirAll(tmpdir, 0o750)
	require.NoError(t, err, "unable to create temporary directory for test execution")

	leasefileName := filepath.Join(tmpdir, "kea-leases4.csv")
	leasefile, err := os.Create(leasefileName)
	require.NoError(t, err, "unable to create temporary leases file")
	defer os.Remove(leasefileName)

	infile := "testdata/small-leases4.csv"
	infile2 := "testdata/small2-leases4.csv"
	expected0 := []string{
		"address",
		"hwaddr",
		"client_id",
		"valid_lifetime",
		"expire",
		"subnet_id",
		"fqdn_fwd",
		"fqdn_rev",
		"hostname",
		"state",
		"user_context",
		"pool_id",
	}
	expected1 := []string{
		"192.110.111.2",
		"03:00:00:00:00:00",
		"01:03:00:00:00:00:00",
		"3600",
		"1761257849",
		"123",
		"0",
		"0",
		"",
		"0",
		"",
		"0",
	}
	expected5 := []string{
		"192.110.111.5",
		"03:00:00:00:00:03",
		"01:03:00:00:00:00:03",
		"3600",
		"1761257853",
		"123",
		"0",
		"0",
		"",
		"0",
		"",
		"0",
	}
	rowsource, err := NewRowSource(leasefileName)
	require.NoError(t, err)
	batch1, err := os.ReadFile(infile)
	require.NoError(t, err)
	_, err = leasefile.Write(batch1)
	require.NoError(t, err)

	// Act
	channel, _ := rowsource.Start()
	defer rowsource.Stop()
	actual, errRead1 := readChanToLimit(channel, 4)
	errEnsure := rowsource.EnsureWatching(leasefileName)
	go func() {
		err = writeToLeasefile(infile2, leasefile)
		require.NoError(t, err, "Got an error when trying to WRITE the second set of rows")
	}()

	actualAfter, errRead2 := readChanToLimit(channel, 4)

	// Assert
	require.NoError(t, errRead1, "Got an error when trying to read the first set of rows")
	require.NoError(t, errEnsure, "Got an error when trying to EnsureWatching")
	require.NoError(t, errRead2, "Got an error when trying to read the second set of rows")
	require.Equal(t, expected0, actual[0])
	require.Equal(t, expected1, actual[1])
	require.Equal(t, expected0, actualAfter[0])
	require.Equal(t, expected5, actualAfter[1])
}

// Confirm that RowSource produces rows from a new file if EnsureWatching is
// called with a new path.
func TestRowSourceEnsureWatchingWithChange(t *testing.T) {
	// Arrange
	infile := "testdata/small-leases4.csv"
	infile2 := "testdata/small2-leases4.csv"
	expected0 := []string{
		"address",
		"hwaddr",
		"client_id",
		"valid_lifetime",
		"expire",
		"subnet_id",
		"fqdn_fwd",
		"fqdn_rev",
		"hostname",
		"state",
		"user_context",
		"pool_id",
	}
	expected1 := []string{
		"192.110.111.2",
		"03:00:00:00:00:00",
		"01:03:00:00:00:00:00",
		"3600",
		"1761257849",
		"123",
		"0",
		"0",
		"",
		"0",
		"",
		"0",
	}
	expected5 := []string{
		"192.110.111.5",
		"03:00:00:00:00:03",
		"01:03:00:00:00:00:03",
		"3600",
		"1761257853",
		"123",
		"0",
		"0",
		"",
		"0",
		"",
		"0",
	}
	rowsource, err := NewRowSource(infile)
	require.NoError(t, err)

	// Act
	channel, _ := rowsource.Start()
	defer rowsource.Stop()
	actual, errRead1 := readChanToLimit(channel, 4)

	errEnsure := rowsource.EnsureWatching(infile2)

	actualAfter, errRead2 := readChanToLimit(channel, 4)

	// Assert
	require.NoError(t, errRead1, "Got an error when trying to read the first set of rows")
	require.NoError(t, errEnsure, "Got an error when trying to EnsureWatching the new file")
	require.NoError(t, errRead2, "Got an error when trying to read the second set of rows")
	require.Equal(t, expected0, actual[0])
	require.Equal(t, expected1, actual[1])
	require.Equal(t, expected0, actualAfter[0])
	require.Equal(t, expected5, actualAfter[1])
}

// Verify that RowSource properly rejects situations where its preconditions
// (assumptions about system state) are invalid.
func TestRowSourcePreconditions(t *testing.T) {
	t.Run("Calling .Stop() on a RowSource that isn't running should not error out", func(t *testing.T) {
		rowsource, err := NewRowSource("testdata/small-leases4.csv")
		require.NoError(t, err)

		rowsource.Stop()
	})

	t.Run("Calling .Start() on a RowSource that is already running should not start a second goroutine", func(t *testing.T) {
		rowsource, err := NewRowSource("testdata/small-leases4.csv")
		require.NoError(t, err)

		_, _ = rowsource.Start()
		grCount := runtime.NumGoroutine()
		_, _ = rowsource.Start()
		grCount2 := runtime.NumGoroutine()
		require.Equal(t, grCount, grCount2, "the number of goroutines running changed after calling .Start() a second time")
	})
}

// Verify that [RowSource] emits LFC rows if there's anything in the LFC file
// when it starts.
func TestRowSourceProducesRowsFromLFCFileOnStartup(t *testing.T) {
	// Arrange
	infile := "testdata/small-leases4-initlfc.csv"
	expectedHeaders := []string{
		"address",
		"hwaddr",
		"client_id",
		"valid_lifetime",
		"expire",
		"subnet_id",
		"fqdn_fwd",
		"fqdn_rev",
		"hostname",
		"state",
		"user_context",
		"pool_id",
	}
	expectedRow1 := []string{
		"192.110.111.2",
		"03:00:00:00:00:00",
		"01:03:00:00:00:00:00",
		"3600",
		"1761257849",
		"123",
		"0",
		"0",
		"",
		"0",
		"",
		"0",
	}
	rowsource, err := NewRowSource(infile)
	require.NoError(t, err)

	// Act
	channel, lfcChan := rowsource.Start()
	defer rowsource.Stop()
	actual, err := readChanToLimit(channel, 1)
	var actualLFC [][]string
	select {
	case actualLFC = <-lfcChan:
	case <-time.After(time.Second):
		require.FailNow(t, "timed out while reading from lfcChan")
	}
	// Assert

	require.NoError(t, err, "Got error while reading channel")
	require.Len(t, actual, 1)
	require.NotNil(t, actualLFC)
	require.Equal(t, expectedHeaders, actual[0])
	require.Equal(t, expectedHeaders, actualLFC[0])
	require.Equal(t, expectedRow1, actualLFC[1])
}

// Verify that [RowSource] handles lease files which contain real data in the
// User Context column (stork#2734).
func TestRowSourceHandlesKeaUserContext(t *testing.T) {
	// Arrange
	infile := "testdata/userdata-leases6.csv"
	expected0 := []string{
		"address",
		"duid",
		"valid_lifetime",
		"expire",
		"subnet_id",
		"pref_lifetime",
		"lease_type",
		"iaid",
		"prefix_len",
		"fqdn_fwd",
		"fqdn_rev",
		"hostname",
		"hwaddr",
		"state",
		"user_context",
		"hwtype",
		"hwaddr_source",
		"pool_id",
	}
	expected1 := []string{
		"2001:db8:1:0:1::",
		"00:01:00:01:32:60:c2:e1:00:0c:01:02:03:04",
		"7200",
		"1791894145",
		"1",
		"4500",
		"0",
		"1",
		"128",
		"0",
		"0",
		"",
		"00:0c:01:02:03:04",
		"0",
		"{ \"ISC\": { \"client-classes\": [ \"ALL\"&#x2c \"all\"&#x2c \"UNKNOWN\" ] } }",
		"1",
		"2",
		"0",
	}
	rowsource, err := NewRowSource(infile)
	require.NoError(t, err)

	// Act
	channel, _ := rowsource.Start()
	defer rowsource.Stop()
	actual, err := readChanToLimit(channel, 2)
	// Assert

	require.NoError(t, err, "Got error while reading channel")
	require.Equal(t, expected0, actual[0])
	require.Equal(t, expected1, actual[1])
}

// Confirm that ParseRowAsLease4 handles the various kinds of rows as expected.
func TestParseRowAsLease4(t *testing.T) {
	// Arrange
	testCases := []struct {
		desc        string
		row         []string
		minCLTT     uint64
		expected    *keadata.Lease
		expectedErr string // Zero value means no expected error.
	}{
		{
			"Empty slice, which it should skip",
			[]string{},
			0,
			nil,
			"empty",
		},
		{
			"Headers, which it should skip.",
			[]string{
				"address",
				"hwaddr",
				"client_id",
				"valid_lifetime",
				"expire",
				"subnet_id",
				"fqdn_fwd",
				"fqdn_rev",
				"hostname",
				"state",
				"user_context",
				"pool_id",
			},
			0,
			nil,
			"headers",
		},
		{
			"Valid IPv4 data, which it should parse.",
			[]string{
				"192.110.111.2",
				"03:00:00:00:00:00",
				"",
				"3600",
				"1761257849",
				"123",
				"0",
				"0",
				"",
				"0",
				"{\"potato\":\"mashed\"}",
				"0",
			},
			0,
			&keadata.Lease{
				Family:        storkutil.IPv4,
				IPAddress:     "192.110.111.2",
				HWAddress:     "03:00:00:00:00:00",
				ClientID:      keadata.NewColonSepHexStrZero(),
				CLTT:          1761254249,
				ValidLifetime: 3600,
				LocalSubnetID: 123,
				State:         0,
				UserContext:   map[string]any{"potato": "mashed"},
			},
			"",
		},
		// This is how Kea formats the user context in real lease files.
		{
			"Valid IPv4 data with &#x2c instead of commas in the user context, which it should parse.",
			[]string{
				"192.110.111.2",
				"03:00:00:00:00:00",
				"",
				"3600",
				"1761257849",
				"123",
				"0",
				"0",
				"",
				"0",
				"{ \"ISC\": { \"client-classes\": [ \"ALL\"&#x2c \"all\"&#x2c \"UNKNOWN\" ] } }",
				"0",
			},
			0,
			&keadata.Lease{
				Family:        storkutil.IPv4,
				IPAddress:     "192.110.111.2",
				HWAddress:     "03:00:00:00:00:00",
				ClientID:      keadata.NewColonSepHexStrZero(),
				CLTT:          1761254249,
				ValidLifetime: 3600,
				LocalSubnetID: 123,
				State:         0,
				UserContext: map[string]any{
					"ISC": map[string]any{
						"client-classes": []any{"ALL", "all", "UNKNOWN"},
					},
				},
			},
			"",
		},
		{
			"Valid IPv6 data, which it should refuse to parse.",
			[]string{
				"51a4:14ec:1::",
				"01:00:00:00:00:00",
				"3600",
				"1761672649",
				"123",
				"2250",
				"0",
				"1",
				"128",
				"0",
				"0",
				"",
				"",
				"2",
				"",
				"",
				"",
				"0",
			},
			0,
			nil,
			"IPv6",
		},
		{
			"Valid IPv4 data but with CLTT too old, which it should refuse to parse.",
			[]string{
				"192.110.111.2",
				"03:00:00:00:00:00",
				"01:03:00:00:00:00:00",
				"3600",
				"1761257849",
				"123",
				"0",
				"0",
				"",
				"0",
				"",
				"0",
			},
			1761254250,
			nil,
			"",
		},
		{
			"Non-integer expiry timestamp, which it should refuse to parse.",
			[]string{
				"192.110.111.2",
				"03:00:00:00:00:00",
				"01:03:00:00:00:00:00",
				"3600",
				"CA55E11E",
				"123",
				"0",
				"0",
				"",
				"0",
				"",
				"0",
			},
			0,
			nil,
			"expiry",
		},
		{
			"Non-integer valid lifetime, which it should refuse to parse.",
			[]string{
				"192.110.111.2",
				"03:00:00:00:00:00",
				"01:03:00:00:00:00:00",
				"CA55E11E",
				"1761257849",
				"123",
				"0",
				"0",
				"",
				"0",
				"",
				"0",
			},
			0,
			nil,
			"valid_lifetime",
		},
		{
			"Non-integer subnet ID, which it should refuse to parse.",
			[]string{
				"192.110.111.2",
				"03:00:00:00:00:00",
				"01:03:00:00:00:00:00",
				"3600",
				"1761257849",
				"CA55E11E",
				"0",
				"0",
				"",
				"0",
				"",
				"0",
			},
			0,
			nil,
			"subnet ID",
		},
		{
			"Non-integer lease state, which it should refuse to parse.",
			[]string{
				"192.110.111.2",
				"03:00:00:00:00:00",
				"01:03:00:00:00:00:00",
				"3600",
				"1761257849",
				"123",
				"0",
				"0",
				"",
				"CA55E11E",
				"",
				"0",
			},
			0,
			nil,
			"lease state",
		},
		{
			"Missing column, which it should refuse to parse.",
			[]string{
				"192.110.111.2",
				"03:00:00:00:00:00",
				"01:03:00:00:00:00:00",
				"3600",
				"1761257849",
				"123",
				"0",
				"0",
				"",
				"CA55E11E",
				// Omit user context.
				// "",
				"0",
			},
			0,
			nil,
			"column",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			// Act
			actual, err := ParseRowAsLease4(tc.row, tc.minCLTT)
			// Assert
			if tc.expectedErr != "" {
				require.ErrorContains(t, err, tc.expectedErr)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.expected, actual)
		})
	}
}

// Verify that ParseRowAsLease6 parses rows which are valid IPv6 leases and
// rejects rows which are not.
func TestParseRowAsLease6(t *testing.T) {
	// Arrange
	exampleDUID := "01:00:00:00:00:00"
	exampleHWAddr := "01:02:03:04:05:06"
	hwtype := uint32(7)
	testCases := []struct {
		desc        string
		row         []string
		minCLTT     uint64
		expected    *keadata.Lease
		expectedErr string // Zero value means no expected error.
	}{
		{
			"Empty slice, which it should skip",
			[]string{},
			0,
			nil,
			"empty",
		},
		{
			"Headers, which it should skip",
			[]string{
				"address",
				"duid",
				"valid_lifetime",
				"expire",
				"subnet_id",
				"pref_lifetime",
				"lease_type",
				"iaid",
				"prefix_len",
				"fqdn_fwd",
				"fqdn_rev",
				"hostname",
				"hwaddr",
				"state",
				"user_context",
				"hwtype",
				"hwaddr_source",
				"pool_id",
			},
			0,
			nil,
			"headers",
		},
		{
			"Valid IPv4 data, which it should refuse to parse",
			[]string{
				"192.110.111.2",
				"03:00:00:00:00:00",
				"01:03:00:00:00:00:00",
				"3600",
				"1761257849",
				"123",
				"0",
				"0",
				"",
				"0",
				"",
				"0",
			},
			0,
			nil,
			"IPv4",
		},
		{
			"Valid IPv6 data, which it should parse",
			[]string{
				"51a4:14ec:1::",
				"01:00:00:00:00:00",
				"3600",
				"1761672649",
				"123",
				"2250",
				"0",
				"1",
				"128",
				"0",
				"0",
				"",
				exampleHWAddr,
				"2",
				"{\"potato\":\"fried\"}",
				"7",
				"DOCSIS CMTS",
				"0",
			},
			0,
			&keadata.Lease{
				Type:              "0",
				Family:            storkutil.IPv6,
				IPAddress:         "51a4:14ec:1::",
				DUID:              keadata.NewColonSepHexStr(&exampleDUID),
				HWAddress:         exampleHWAddr,
				CLTT:              1761669049,
				ValidLifetime:     3600,
				LocalSubnetID:     123,
				State:             2,
				PrefixLength:      128,
				IAID:              1,
				PreferredLifetime: 2250,
				HWType:            &hwtype,
				HWAddressSource:   "DOCSIS CMTS",
				UserContext:       map[string]any{"potato": "fried"},
			},
			"",
		},
		// This is how Kea formats the user context in real lease files.
		{
			"Valid IPv6 data with &#x2c instead of commas in the user context, which it should parse",
			[]string{
				"51a4:14ec:1::",
				"01:00:00:00:00:00",
				"3600",
				"1761672649",
				"123",
				"2250",
				"0",
				"1",
				"128",
				"0",
				"0",
				"",
				exampleHWAddr,
				"2",
				"{ \"ISC\": { \"client-classes\": [ \"ALL\"&#x2c \"all\"&#x2c \"UNKNOWN\" ] } }",
				"7",
				"DOCSIS CMTS",
				"0",
			},
			0,
			&keadata.Lease{
				Type:              "0",
				Family:            storkutil.IPv6,
				IPAddress:         "51a4:14ec:1::",
				DUID:              keadata.NewColonSepHexStr(&exampleDUID),
				HWAddress:         exampleHWAddr,
				CLTT:              1761669049,
				ValidLifetime:     3600,
				LocalSubnetID:     123,
				State:             2,
				PrefixLength:      128,
				IAID:              1,
				PreferredLifetime: 2250,
				HWType:            &hwtype,
				HWAddressSource:   "DOCSIS CMTS",
				UserContext: map[string]any{
					"ISC": map[string]any{
						"client-classes": []any{"ALL", "all", "UNKNOWN"},
					},
				},
			},
			"",
		},
		{
			"Valid IPv6 data but with CLTT too old, which it should refuse to parse",
			[]string{
				"51a4:14ec:1::",
				"01:00:00:00:00:00",
				"3600",
				"1761672649",
				"123",
				"2250",
				"0",
				"1",
				"128",
				"0",
				"0",
				"",
				"",
				"2",
				"",
				"",
				"",
				"0",
			},
			1761669050,
			nil,
			"",
		},
		{
			"Non-integer expiry timestamp, which it should refuse to parse.",
			[]string{
				"51a4:14ec:1::",
				"01:00:00:00:00:00",
				"3600",
				"CA55E11E",
				"123",
				"2250",
				"0",
				"1",
				"128",
				"0",
				"0",
				"",
				"",
				"2",
				"",
				"",
				"",
				"0",
			},
			0,
			nil,
			"expiry",
		},
		{
			"Non-integer valid lifetime, which it should refuse to parse.",
			[]string{
				"51a4:14ec:1::",
				"01:00:00:00:00:00",
				"CA55E11E",
				"1761672649",
				"123",
				"2250",
				"0",
				"1",
				"128",
				"0",
				"0",
				"",
				"",
				"2",
				"",
				"",
				"",
				"0",
			},
			0,
			nil,
			"valid_lifetime",
		},
		{
			"Non-integer subnet ID, which it should refuse to parse.",
			[]string{
				"51a4:14ec:1::",
				"01:00:00:00:00:00",
				"3600",
				"1761672649",
				"CA55E11E",
				"2250",
				"0",
				"1",
				"128",
				"0",
				"0",
				"",
				"",
				"2",
				"",
				"",
				"",
				"0",
			},
			0,
			nil,
			"subnet ID",
		},
		{
			"Non-integer lease state, which it should refuse to parse.",
			[]string{
				"51a4:14ec:1::",
				"01:00:00:00:00:00",
				"3600",
				"1761672649",
				"123",
				"2250",
				"0",
				"1",
				"128",
				"0",
				"0",
				"",
				"",
				"CA55E11E",
				"",
				"",
				"",
				"0",
			},
			0,
			nil,
			"lease state",
		},
		{
			"Non-integer prefix length, which it should refuse to parse.",
			[]string{
				"51a4:14ec:1::",
				"01:00:00:00:00:00",
				"3600",
				"1761672649",
				"123",
				"2250",
				"0",
				"1",
				"CA55E11E",
				"0",
				"0",
				"",
				"",
				"2",
				"",
				"",
				"",
				"0",
			},
			0,
			nil,
			"prefix length",
		},
		{
			"Missing a column, which it should refuse to parse.",
			[]string{
				"51a4:14ec:1::",
				"01:00:00:00:00:00",
				"3600",
				"1761672649",
				"123",
				"2250",
				"0",
				"1",
				"CA55E11E",
				"0",
				"0",
				"",
				"",
				"2",
				"",
				// Missing hwtype and hwaddr_source, which were added in Kea 2.1.2.
				// "",
				// "",
				"0",
			},
			0,
			nil,
			"column",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			// Act
			actual, err := ParseRowAsLease6(tc.row, tc.minCLTT)
			// Assert
			if tc.expectedErr != "" {
				require.ErrorContains(t, err, tc.expectedErr)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.expected, actual)
		})
	}
}

// Create a mock function which emits the given list of rows, one at a time,
// into the channel. It signals the wait group when complete.
func mockEmitRows(rows [][]string, wg *sync.WaitGroup) func() (chan []string, chan [][]string) {
	return func() (chan []string, chan [][]string) {
		channel := make(chan []string)
		afterLFCChan := make(chan [][]string)
		go func() {
			for _, row := range rows {
				channel <- row
			}
			wg.Done()
		}()
		return channel, afterLFCChan
	}
}

// mockEmitRowsWithPause writes groups of rows into the output channel, one at a
// time, stopping between each group until signaled. It signals the wait group
// when complete.
func mockEmitRowsWithPause(rowgroups [][][]string, continueCh chan struct{}) func() (chan []string, chan [][]string) {
	return func() (chan []string, chan [][]string) {
		channel := make(chan []string)
		afterLFCChan := make(chan [][]string)
		go func() {
			for _, rowgroup := range rowgroups {
				for _, row := range rowgroup {
					channel <- row
				}
				<-continueCh
			}
		}()
		return channel, afterLFCChan
	}
}

// Create a mock RowSource which will emit the list of rows, one at a time, into
// the channel when started. It will signal the wait group when this is
// complete.
func makeMockRowSource(ctrl *gomock.Controller, rows [][]string) (RowSource, *sync.WaitGroup) {
	rowSource := NewMockRowSource(ctrl)
	wg := sync.WaitGroup{}
	wg.Add(1)
	rowSource.EXPECT().Start().DoAndReturn(mockEmitRows(rows, &wg))
	rowSource.EXPECT().Stop()
	return rowSource, &wg
}

// Create a mock RowSource which will emit the groups of rows, one at a time,
// into the channel when started, pausing between each group until signaled via
// the continueCh.
func makeMockRowSourceWithPause(ctrl *gomock.Controller, rowgroups [][][]string, continueCh chan struct{}) RowSource {
	rowSource := NewMockRowSource(ctrl)
	rowSource.EXPECT().Start().DoAndReturn(mockEmitRowsWithPause(rowgroups, continueCh))
	rowSource.EXPECT().Stop()
	return rowSource
}

// Ensure that the MemfileSnooper collects all the leases from the RowSource.
func TestMemfileSnooperCollectsLeases(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	rows := [][]string{
		{"192.168.1.1", "00:00:00:00:00:00", "01:03:00:00:00:00:00", "3600", "1761257849", "123", "0", "0", "", "0", "", "0"},
		{"192.168.1.2", "00:00:00:00:00:01", "01:03:00:00:00:00:01", "3600", "1761257850", "123", "0", "0", "", "0", "", "0"},
		{"192.168.1.3", "00:00:00:00:00:02", "01:03:00:00:00:00:02", "3600", "1761257851", "123", "0", "0", "", "0", "", "0"},
		{"192.168.1.4", "00:00:00:00:00:03", "01:03:00:00:00:00:03", "3600", "1761257852", "123", "0", "0", "", "0", "", "0"},
		{"192.168.1.5", "00:00:00:00:00:04", "01:03:00:00:00:00:04", "3600", "1761257853", "123", "0", "0", "", "0", "", "0"},
	}
	rowSource, wg := makeMockRowSource(ctrl, rows)

	memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv4, rowSource)
	require.NoError(t, err)

	// Act
	err = memfileSnooper.Start()
	require.NoError(t, err)
	wg.Wait()
	memfileSnooper.Stop()

	// Assert
	snapshot := memfileSnooper.GetSnapshot()
	require.Len(t, snapshot, 5)
}

// Ensure that the MemfileSnooper responds appropriately in various error
// conditions, documented within.
func TestMemfileSnooperErrorConditions(t *testing.T) {
	// The snooper should skip a header row in the input without complaining (because that's normal and will happen every time it starts fresh).
	t.Run("header row in input", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		rows := [][]string{
			{"address", "hwaddr", "client_id", "valid_lifetime", "expire", "subnet_id", "fqdn_fwd", "fqdn_rev", "hostname", "state", "user_context", "pool_id"},
		}
		rowSource, wg := makeMockRowSource(ctrl, rows)

		memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv4, rowSource)
		require.NoError(t, err)

		// Act
		memfileSnooper.Start()
		wg.Wait()
		memfileSnooper.Stop()

		// Assert
		snapshot := memfileSnooper.GetSnapshot()
		require.Len(t, snapshot, 0)
	})
	// The snooper should skip lease updates with CLTTs older than the most recent
	// one it has seen.
	t.Run("old CLTT", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		rows := [][]string{
			{"192.168.1.5", "00:00:00:00:00:04", "01:03:00:00:00:00:04", "3600", "1761257853", "123", "0", "0", "", "0", "", "0"},
			{"192.168.1.4", "00:00:00:00:00:03", "01:03:00:00:00:00:03", "3600", "1761257852", "123", "0", "0", "", "0", "", "0"},
		}
		rowSource, wg := makeMockRowSource(ctrl, rows)

		memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv4, rowSource)
		require.NoError(t, err)

		// Act
		err = memfileSnooper.Start()
		require.NoError(t, err)
		wg.Wait()
		memfileSnooper.Stop()

		// Assert
		snapshot := memfileSnooper.GetSnapshot()
		require.Len(t, snapshot, 1)
	})
	// The snooper should clean itself up appropriately when the input channel from
	// the RowSource is closed.
	t.Run("channel closed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		wg := sync.WaitGroup{}
		wg.Add(1)
		rowSource := NewMockRowSource(ctrl)
		rowSource.EXPECT().Start().DoAndReturn(func() (chan []string, chan [][]string) {
			c := make(chan []string)
			c2 := make(chan [][]string)
			go func() {
				time.Sleep(time.Millisecond)
				close(c)
				wg.Done()
			}()
			return c, c2
		})
		memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv6, rowSource)
		require.NoError(t, err)

		// Act
		err = memfileSnooper.Start()
		require.NoError(t, err)
		wg.Wait()
		// Don't call stop; it will block forever trying to send to the channel.

		// Assert
		snapshot := memfileSnooper.GetSnapshot()
		require.Len(t, snapshot, 0)
	})
	// The snooper should return an error if it is asked to snoop for anything other
	// than kea-dhcp4 or kea-dhcp6.
	t.Run("invalid daemon name", func(t *testing.T) {
		ms1, err := NewMemfileSnooper(10, daemonname.CA, nil)
		require.Nil(t, ms1)
		require.ErrorContains(t, err, "daemons other than DHCPv4 and DHCPv6")

		ms2 := RealMemfileSnooper{
			kind:         daemonname.D2,
			rs:           nil,
			leaseUpdates: make([]*keadata.Lease, 0),
			stop:         make(chan bool, 1),
		}
		snapshot := ms2.GetSnapshot()
		require.Empty(t, snapshot)
	})
	// The snooper should not error or panic if .Stop() is called when it is already
	// stopped.
	t.Run(".Stop() on stopped snooper", func(t *testing.T) {
		snooper, err := NewMemfileSnooper(10, daemonname.DHCPv4, nil)
		require.NoError(t, err)

		snooper.Stop()
	})
	// The snooper should not start a second goroutine if .Start() is called more
	// than once.
	t.Run(".Start() on running snooper", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		rows := [][]string{}
		rowSource, _ := makeMockRowSource(ctrl, rows)

		memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv4, rowSource)
		require.NoError(t, err)

		err = memfileSnooper.Start()
		defer memfileSnooper.Stop()
		require.NoError(t, err)
		err = memfileSnooper.Start()
		require.ErrorContains(t, err, "already running")
	})
	t.Run("needs lease compacting to fit in limit", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		expected0 := uint64(1761257858)
		expected1 := uint64(1761257859)
		rows := [][]string{
			{"192.168.1.4", "00:00:00:00:00:03", "01:03:00:00:00:00:03", "3600", "1761257852", "123", "0", "0", "", "0", "", "0"},
			{"192.168.1.4", "00:00:00:00:00:03", "01:03:00:00:00:00:03", "3600", strconv.FormatUint(expected0, 10), "123", "0", "0", "", "0", "", "0"},
			{"192.168.1.5", "00:00:00:00:00:04", "01:03:00:00:00:00:04", "3600", strconv.FormatUint(expected1, 10), "123", "0", "0", "", "0", "", "0"},
		}
		rowSource, wg := makeMockRowSource(ctrl, rows)

		memfileSnooper, err := NewMemfileSnooper(2, daemonname.DHCPv4, rowSource)
		require.NoError(t, err)

		// Act
		err = memfileSnooper.Start()
		require.NoError(t, err)
		wg.Wait()
		memfileSnooper.Stop()

		// Assert
		snapshot := memfileSnooper.GetSnapshot()
		require.Len(t, snapshot, 2)
		require.Equal(t, expected0-3600, snapshot[0].CLTT)
		require.Equal(t, expected1-3600, snapshot[1].CLTT)
	})
	t.Run("cannot fit in limit, doesn't update", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		expected0 := uint64(1761257851)
		expected1 := uint64(1761257852)
		rows := [][]string{
			{"192.168.1.3", "00:00:00:00:00:02", "01:03:00:00:00:00:02", "3600", strconv.FormatUint(expected0, 10), "123", "0", "0", "", "0", "", "0"},
			{"192.168.1.4", "00:00:00:00:00:03", "01:03:00:00:00:00:03", "3600", strconv.FormatUint(expected1, 10), "123", "0", "0", "", "0", "", "0"},
			{"192.168.1.5", "00:00:00:00:00:04", "01:03:00:00:00:00:04", "3600", "1761257853", "123", "0", "0", "", "0", "", "0"},
		}
		rowSource, wg := makeMockRowSource(ctrl, rows)

		memfileSnooper, err := NewMemfileSnooper(2, daemonname.DHCPv4, rowSource)
		require.NoError(t, err)

		// Act
		err = memfileSnooper.Start()
		require.NoError(t, err)
		wg.Wait()
		memfileSnooper.Stop()

		// Assert
		snapshot := memfileSnooper.GetSnapshot()
		require.Len(t, snapshot, 2)
		require.Equal(t, expected0-3600, snapshot[0].CLTT)
		require.Equal(t, expected1-3600, snapshot[1].CLTT)
	})
}

// Ensure that GetSnapshot correctly de-duplicates lease updates by CLTT,
// discarding older updates in favor of newer ones.
func TestMemfileSnooperGetSnapshotDeduplicates(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	rows := [][]string{
		{
			"51a4:14ec:1::",
			"01:00:00:00:00:00",
			"3600",
			"1761672649",
			"123",
			"2250",
			"0",
			"1",
			"128",
			"0",
			"0",
			"",
			"",
			"2",
			"",
			"",
			"",
			"0",
		},
		{
			"51a4:14ec:1::",
			"01:00:00:00:00:00",
			"3600",
			"1761672650",
			"123",
			"2250",
			"0",
			"1",
			"128",
			"0",
			"0",
			"",
			"",
			"0",
			"",
			"",
			"",
			"0",
		},
		{
			"51a4:14ec:1::",
			"01:00:00:00:00:00",
			"3600",
			"1761672648",
			"123",
			"2250",
			"0",
			"1",
			"128",
			"0",
			"0",
			"",
			"",
			"1",
			"",
			"",
			"",
			"0",
		},
	}
	rowSource, wg := makeMockRowSource(ctrl, rows)

	memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv6, rowSource)
	require.NoError(t, err)

	// Act
	err = memfileSnooper.Start()
	require.NoError(t, err)
	wg.Wait()
	memfileSnooper.Stop()

	// Assert
	snapshot := memfileSnooper.GetSnapshot()
	require.Len(t, snapshot, 1)
	require.Equal(t, keadata.LeaseStateDefault, snapshot[0].State)
}

// Ensure that EnsureWatching calls EnsureWatching on the underlying RowSource.
func TestMemfileSnooperEnsureWatchingCallsRowSource(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	rowSource := NewMockRowSource(ctrl)
	rowSource.EXPECT().EnsureWatching("foo").Times(1)
	memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv6, rowSource)
	require.NoError(t, err)

	// Act
	memfileSnooper.EnsureWatching("foo")

	// Assert (ctrl.Finish does the work)
}

// Ensure that prior to leases expiring, the MemfileSnooper shows the leases,
// and then after the leases expire, it no longer shows them.
func TestMemfileSnooperGetSnapshotRemovesExpiredLeases(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Arrange
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		rowgroups := [][][]string{
			{
				{"address", "hwaddr", "client_id", "valid_lifetime", "expire", "subnet_id", "fqdn_fwd", "fqdn_rev", "hostname", "state", "user_context", "pool_id"},
				{"192.0.2.1", "00:01:02:03:04:01", "", "180", "1784635775", "1", "0", "0", "host-1.example.org", "0", "", "0"},
				{"192.0.2.2", "00:01:02:03:04:02", "", "180", "1784635775", "1", "0", "0", "host-2.example.org", "0", "", "0"},
				{"192.0.2.3", "00:01:02:03:04:03", "", "180", "1784635775", "1", "0", "0", "host-3.example.org", "0", "", "0"},
				{"192.0.2.4", "00:01:02:03:04:04", "", "180", "1784635775", "1", "0", "0", "host-4.example.org", "0", "", "0"},
			},
			{
				{"192.0.2.1", "00:01:02:03:04:01", "", "180", "1784635775", "1", "0", "0", "", "2", "", "0"},
				{"192.0.2.2", "00:01:02:03:04:02", "", "180", "1784635775", "1", "0", "0", "", "2", "", "0"},
				{"192.0.2.3", "00:01:02:03:04:03", "", "180", "1784635775", "1", "0", "0", "", "2", "", "0"},
				{"192.0.2.4", "00:01:02:03:04:04", "", "180", "1784635775", "1", "0", "0", "", "2", "", "0"},
			},
		}

		continueCh := make(chan struct{})
		defer close(continueCh)

		rowSource := makeMockRowSourceWithPause(ctrl, rowgroups, continueCh)
		memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv4, rowSource)
		require.NoError(t, err)

		// Act
		err = memfileSnooper.Start()
		require.NoError(t, err)

		// Wait for the RowSource goroutine to become durably blocked.
		// It is the case after the first batch of leases.
		synctest.Wait()

		firstSnapshot := memfileSnooper.GetSnapshot()

		// Unblock the goroutine by sending the signal to it.
		continueCh <- struct{}{}

		// Wait for the goroutine to block again.
		// We should now have the second block of rows collected.
		synctest.Wait()

		// Unblock the goroutine by sending the signal to it.
		// The goroutine should exit.
		continueCh <- struct{}{}

		// Wait for the goroutine to exit.
		synctest.Wait()

		// The last block of rows should be still collected.
		secondSnapshot := memfileSnooper.GetSnapshot()
		memfileSnooper.Stop()

		// Wait for the snooper to stop the worker goroutine.
		synctest.Wait()

		// Assert
		require.Len(t, firstSnapshot, 4)
		for _, row := range firstSnapshot {
			require.Equal(t, keadata.LeaseStateDefault, row.State)
		}
		require.Len(t, secondSnapshot, 0)
	})
}

// A bundle of rows to be sent either one at a time via the regular
// channel, or all at once via the LFC channel. Only set one of the fields.
type rowBundle struct {
	RegularRows [][]string
	LFCRows     [][]string
}

// mockEmitRowsWithArbitraryLFCSequence accepts a list of rowBundles and writes
// them one at a time into the regular/LFC channels.
//
// This allows tests to simulate any arbitrary sequence of memfile writes and
// LFC changes. Only one of the two fields in any rowBundle struct should be
// non-nil. Setting both of them will result in only the RegularRows being sent
// to the channel. Setting neither will have no effect.
//
// Example: say we want to test the following sequence of events:
// 1. Rows A, B, C are written to the memfile
// 2. Rows A, B, C are preserved after an LFC run
// 3. Expiration records for A, B are written to the memfile
// 4. Row C and expiration records A, B are preserved after an LFC run
// 5. Row C is preserved after an LFC run
//
// This can be accomplished with this input:
//
//	[]rowBundle{
//	  {RegularRows: {A, B, C}},
//	  {LFCRows: {A, B, C}},
//	  {RegularRows: {Aexp, Bexp}},
//	  {LFCRows: {C, Aexp, Bexp}},
//	  {LFCRows: {C}},
//	}
func mockEmitRowsWithArbitraryLFCSequence(rowSequence []rowBundle) func() (chan []string, chan [][]string) {
	return func() (chan []string, chan [][]string) {
		channel := make(chan []string)
		afterLFCChan := make(chan [][]string)
		go func() {
			for _, bundle := range rowSequence {
				if bundle.RegularRows != nil {
					for _, row := range bundle.RegularRows {
						channel <- row
					}
				} else if bundle.LFCRows != nil {
					afterLFCChan <- bundle.LFCRows
				}
			}
		}()
		return channel, afterLFCChan
	}
}

// Create a mock RowSource which will emit the groups of rows, one at a time,
// into the channel when started, pausing between each group until signaled via
// the readCh. It will signal the wait group when this is all complete.
func makeMockRowSourceWithLFCSwap(ctrl *gomock.Controller, beforeRows, lfcRows, afterRows [][]string) RowSource {
	return makeMockRowSourceWithArbitraryLFCSequence(ctrl,
		[]rowBundle{
			{RegularRows: beforeRows},
			{LFCRows: lfcRows},
			{RegularRows: afterRows},
		})
}

// Create a mock RowSource which will emit the rows from rowSequence one at a
// time into the appropriate regular or LFC channel. It will signal the
// WaitGroup when this is all complete. See
// [mockEmitRowsWithArbitraryLFCSequence] for an explanation of what goes in
// rowSequence.
func makeMockRowSourceWithArbitraryLFCSequence(ctrl *gomock.Controller, rowSequence []rowBundle) RowSource {
	rowSource := NewMockRowSource(ctrl)
	rowSource.
		EXPECT().
		Start().
		DoAndReturn(mockEmitRowsWithArbitraryLFCSequence(rowSequence))
	rowSource.EXPECT().Stop()
	return rowSource
}

// Verify that [MemfileSnooper.GetSnapshot] omits leases from the
// snapshot after they are no longer in the leasefile.
func TestMemfileSnooperGetSnapshotExcludesDeletedLeasesAfterLFC(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Arrange
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		beforeRows := [][]string{
			{"192.0.2.1", "00:01:02:03:04:01", "", "180", "1784635775", "1", "0", "0", "", "0", "", "0"},
			{"192.0.2.2", "00:01:02:03:04:02", "", "180", "1784635776", "1", "0", "0", "", "0", "", "0"},
			{"192.0.2.3", "00:01:02:03:04:03", "", "180", "1784635777", "1", "0", "0", "", "0", "", "0"},
			{"192.0.2.4", "00:01:02:03:04:04", "", "180", "1784635778", "1", "0", "0", "", "0", "", "0"},
		}
		// This test supposes that the first two rows have a CLTT before the cut-off
		// point where LFC will no longer keep them around.
		lfcRows := [][]string{
			{"192.0.2.3", "00:01:02:03:04:03", "", "180", "1784635777", "1", "0", "0", "", "0", "", "0"},
			{"192.0.2.4", "00:01:02:03:04:04", "", "180", "1784635778", "1", "0", "0", "", "0", "", "0"},
		}

		rowSource := makeMockRowSourceWithLFCSwap(ctrl, beforeRows, lfcRows, [][]string{})

		memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv4, rowSource)
		require.NoError(t, err)

		// Act
		err = memfileSnooper.Start()
		require.NoError(t, err)

		// Require that all of the goroutines in this bubble become blocked on
		// channel reads, ensuring that the postLFCChan message is handled prior to
		// taking the snapshot.
		synctest.Wait()

		postLFCSnap := memfileSnooper.GetSnapshot()
		memfileSnooper.Stop()

		// Assert
		require.Len(t, postLFCSnap, 2)
		require.Equal(t, postLFCSnap[0].IPAddress, "192.0.2.3")
		require.Equal(t, postLFCSnap[1].IPAddress, "192.0.2.4")
	})
}

// Verify that [MemfileSnooper.GetSnapshot] removes leases that are in the LFC
// snapshot, but which are superseded by new data in the main leasefile.
func TestMemfileSnooperGetSnapshotOmitsLFCLeasesSupersededByNewData(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Arrange
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		beforeRows := [][]string{}

		lfcRows := [][]string{
			{"192.0.2.1", "00:01:02:03:04:01", "01:02:03:01", "3", "1791493396", "1", "0", "0", "", "2", "", "0"},
			{"192.0.2.4", "00:01:02:03:04:04", "01:02:03:04", "60", "1791493453", "1", "0", "0", "host-4.example.org", "0", "", "0"},
		}
		afterRows := [][]string{
			{"192.0.2.1", "00:01:02:03:04:01", "01:02:03:01", "0", "1791493393", "1", "0", "0", "", "2", "", "0"},
			{"192.0.2.4", "00:01:02:03:04:04", "01:02:03:04", "60", "1791493453", "1", "0", "0", "", "2", "", "0"},
			{"192.0.2.4", "00:01:02:03:04:04", "01:02:03:04", "0", "1791493393", "1", "0", "0", "", "2", "", "0"},
		}

		rowSource := makeMockRowSourceWithLFCSwap(ctrl, beforeRows, lfcRows, afterRows)

		memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv4, rowSource)
		require.NoError(t, err)

		// Act
		err = memfileSnooper.Start()
		require.NoError(t, err)

		// Require that all of the goroutines in this bubble become blocked on
		// channel reads, ensuring that the postLFCChan message is handled prior to
		// taking the snapshot.
		synctest.Wait()

		postLFCSnap := memfileSnooper.GetSnapshot()
		memfileSnooper.Stop()

		// Assert
		require.Len(t, postLFCSnap, 0)
	})
}

// Verify that the [GetSnapshot] function preserves a lease which existed, then
// was deleted, and then was recreated again afterwards.
func TestMemfileSnooperGetSnapshotPreservesLeasesThatWereDeletedThenReplaced(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	rows := [][]string{
		// Default state
		{"51a4:14ec:1::", "01:00:00:00:00:00", "3600", "1761672649", "123", "2250", "0", "1", "128", "0", "0", "", "", "0", "", "", "", "0"},
		// Expired-Reclaimed
		{"51a4:14ec:1::", "01:00:00:00:00:00", "3600", "1761672650", "123", "2250", "0", "1", "128", "0", "0", "", "", "1", "", "", "", "0"},
		// Default state again
		{"51a4:14ec:1::", "01:00:00:00:00:00", "3600", "1761672655", "123", "2250", "0", "1", "128", "0", "0", "", "", "0", "", "", "", "0"},
	}
	rowSource, wg := makeMockRowSource(ctrl, rows)

	memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv6, rowSource)
	require.NoError(t, err)

	// Act
	err = memfileSnooper.Start()
	require.NoError(t, err)
	wg.Wait()
	memfileSnooper.Stop()

	// Assert
	snapshot := memfileSnooper.GetSnapshot()
	require.Len(t, snapshot, 1)
	require.Equal(t, keadata.LeaseStateDefault, snapshot[0].State)
}

// Verify that the [GetSnapshot] function doesn't include leases that are in the
// expired-reclaimed or released states in particular circumstances identified
// here:
// https://gitlab.isc.org/isc-projects/stork/-/merge_requests/1548#note_788807
func TestMemfileSnooperGetSnapshotAvoidsLingeringLeases(t *testing.T) {
	exampleTime := 1795643019
	exampleRow := func(state uint32, lifetime uint64) []string {
		return []string{
			"192.168.50.231",
			"00:00:5E:00:53:01",
			"A7:5D:28:76:32:49:16",
			fmt.Sprintf("%d", lifetime),
			fmt.Sprintf("%d", exampleTime),
			"4",
			"0",
			"0",
			"",
			fmt.Sprintf("%d", state),
			"",
			"0",
		}
	}
	exampleRowPreserved := func(cltt int) []string {
		return []string{
			"192.168.50.210",
			"00:00:5E:00:53:D2",
			"A7:5D:28:76:32:49:17",
			"72",
			fmt.Sprintf("%d", cltt),
			"4",
			"0",
			"0",
			"",
			"0",
			"",
			"0",
		}
	}
	excludedStates := []uint32{keadata.LeaseStateExpiredReclaimed, keadata.LeaseStateReleased}
	for _, excludedState := range excludedStates {
		rowSequence := []rowBundle{
			{RegularRows: [][]string{
				exampleRow(keadata.LeaseStateDefault, 72),
				exampleRowPreserved(exampleTime),
			}},
			{LFCRows: [][]string{
				exampleRow(keadata.LeaseStateDefault, 72),
				exampleRowPreserved(exampleTime),
			}},
			{LFCRows: [][]string{
				exampleRow(excludedState, 72),
				exampleRowPreserved(exampleTime + 72),
			}},
			{RegularRows: [][]string{exampleRow(excludedState, 0)}},
			{LFCRows: [][]string{exampleRowPreserved(exampleTime + 3600)}},
		}
		for limit := 1; limit <= len(rowSequence); limit++ {
			synctest.Test(t, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()
				rowSource := makeMockRowSourceWithArbitraryLFCSequence(ctrl, rowSequence[:limit])

				memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv4, rowSource)
				require.NoError(t, err)

				// Act
				err = memfileSnooper.Start()
				require.NoError(t, err)

				// Require that all of the goroutines in this bubble become blocked on
				// channel reads, ensuring that the postLFCChan message is handled prior to
				// taking the snapshot.
				synctest.Wait()

				finalSnapshot := memfileSnooper.GetSnapshot()
				memfileSnooper.Stop()

				// Assert
				switch {
				case limit <= 2:
					require.Len(t, finalSnapshot, 2, "Incorrect results after limit %d", limit)
				default:
					require.Len(t, finalSnapshot, 1, "Incorrect results after limit %d", limit)
				}
			})
		}
	}
}

// Verify that [processLFCSnapshot] adds any leases that aren't already in the
// list of updates.
func TestMemfileSnooperProcessLFCSnapshotAddsLeasesFromLFC(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		rowSequence := []rowBundle{
			{LFCRows: [][]string{{
				"192.168.50.210",
				"00:00:5E:00:53:D2",
				"A7:5D:28:76:32:49:17",
				"72",
				"1795643019",
				"4",
				"0",
				"0",
				"",
				"0",
				"",
				"0",
			}}},
		}
		rowSource := makeMockRowSourceWithArbitraryLFCSequence(ctrl, rowSequence)

		memfileSnooper, err := NewMemfileSnooper(10, daemonname.DHCPv4, rowSource)
		require.NoError(t, err)

		// Act
		err = memfileSnooper.Start()
		require.NoError(t, err)

		// Require that all of the goroutines in this bubble become blocked on
		// channel reads, ensuring that the postLFCChan message is handled prior to
		// taking the snapshot.
		synctest.Wait()

		finalSnapshot := memfileSnooper.GetSnapshot()
		memfileSnooper.Stop()

		// Assert
		require.Len(t, finalSnapshot, 1)
		require.Equal(t, "192.168.50.210", finalSnapshot[0].IPAddress)
	})
}
