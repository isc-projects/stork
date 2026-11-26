package dbmodel

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/go-pg/pg/v10"
	"github.com/go-pg/pg/v10/orm"
	pkgerrors "github.com/pkg/errors"

	agentapi "isc.org/stork/api"
	keadata "isc.org/stork/daemondata/kea"
	dbops "isc.org/stork/server/database"
	storkutil "isc.org/stork/util"
)

// Error indicating that the called function only supports IPv4 subnets, but was
// called with a subnet of some other address family.
type ErrIPv4Only struct {
	// The ID of the subnet which was requested.
	SubnetID int64
	// The address family of that subnet.
	Family int
}

// Create a new [ErrIPv4Only] indicating that a request for subnetID could not
// be fulfilled because it's a family subnet rather than IPv4.
func NewErrIPv4Only(subnetID int64, family int) *ErrIPv4Only {
	return &ErrIPv4Only{SubnetID: subnetID, Family: family}
}

// Implement the [error] interface for [ErrIPv4Only] with an error message that
// describes the problem succinctly.
func (e *ErrIPv4Only) Error() string {
	return fmt.Sprintf("Subnet ID %d is an IPv%d subnet, not IPv4", e.SubnetID, e.Family)
}

// Extends basic Lease information with database specific information.
type Lease struct {
	ID int64

	keadata.Lease

	DaemonID int64
	Daemon   *Daemon `pg:"rel:has-one"`
	// Stork's subnet ID.
	SubnetID int64
	Subnet   *Subnet `pg:"rel:has-one"`
}

// Adds a new lease into the database within a transaction, or updates an
// existing lease to the same IP address by the same daemon.
func addLease(tx *pg.Tx, lease *Lease) (err error) {
	// Add the subnet first.
	_, err = tx.Model(lease).
		OnConflict("(ip_address, daemon_id) DO UPDATE").
		Insert()
	if err != nil {
		// go-pg already handles nil pointers appropriately. This error handler is unlike
		// the ones for other `addX()` functions because the error message dereferences
		// fields of the referenced structure in order to produce more useful output.
		// It is easy to make a mistake matching unlabeled structure fields from `%v`
		// to their proper labels, particularly when three of them are colon-separated
		// hexadecimal strings. Explicitly labeling them removes an error-prone step when
		// troubleshooting.
		if lease == nil {
			err = pkgerrors.Wrapf(err, "cannot insert nil lease into database")
		} else {
			err = pkgerrors.Wrapf(
				err,
				"problem inserting lease (%v) for %s to (mac:%s/duid:%s/clientid:%s)",
				lease,
				lease.IPAddress,
				lease.HWAddress,
				lease.DUID,
				lease.ClientID,
			)
		}
		return err
	}
	return nil
}

// Adds a lease into the database. If `dbi` is a transaction, this function uses
// it as-is. If `dbi` is a DB, it makes a new transaction before adding the
// lease. If a lease to the same IP address by the same daemon already exists,
// the existing lease will be updated instead.
func AddLease(dbi dbops.DBI, lease *Lease) error {
	if db, ok := dbi.(*pg.DB); ok {
		return db.RunInTransaction(context.Background(), func(tx *pg.Tx) error {
			return addLease(tx, lease)
		})
	}
	return addLease(dbi.(*pg.Tx), lease)
}

// Get a lease by its ID.
func GetLeaseByID(dbi dbops.DBI, leaseID int64) (*Lease, error) {
	lease := &Lease{}
	err := dbi.Model(lease).
		Relation("Daemon").
		Relation("Subnet").
		Where("lease.id = ?", leaseID).
		Select()
	if err != nil {
		if pkgerrors.Is(err, pg.ErrNoRows) {
			return nil, nil
		}
		err = pkgerrors.Wrapf(err, "problem getting lease with ID %d", leaseID)
		return nil, err
	}
	return lease, err
}

// Container for values filtering leases fetched by page.
//
// FilterText searches by IP, DUID, Client ID, hardware address, hostname, etc.
type LeasesByPageFilters struct {
	MachineID     *int64
	SubnetID      *int64
	DaemonID      *int64
	LocalSubnetID *int64
	State         *int64
	FilterText    *string
}

// GetLeasesByPageSortColumnName provides type checking guarantees to ensure
// that only valid database columns are used as sorting keys in
// [GetLeasesByPage].
type GetLeasesByPageSortColumnName = string

const (
	// The column name for the hardware address (MAC address).
	GetLeasesByPageSortColumnNameHwAddress = "hw_address"
	// The column name for the IP address.
	GetLeasesByPageSortColumnNameIPAddress = "ip_address"
	// The column name for the hostname.
	GetLeasesByPageSortColumnNameHostname = "hostname"
	// The column name for the Client ID.
	GetLeasesByPageSortColumnNameClientID = "client_id"
	// The column name for the DUID (Device Unique IDentifier).
	GetLeasesByPageSortColumnNameDuid = "duid"
	// The column name for the Client Last Transaction Time (CLTT).
	GetLeasesByPageSortColumnNameCltt = "cltt"
	// The column name for the valid lifetime.
	GetLeasesByPageSortColumnNameValidLifetime = "valid_lifetime"
	// The column name for the IPv6 delegated prefix length.
	GetLeasesByPageSortColumnNamePrefixLength = "prefix_length"
	// The column name for the lease state.
	GetLeasesByPageSortColumnNameState = "state"
	// The "none" column name, which indicates that the default sort
	// column should be used (lease ID).
	GetLeasesByPageSortColumnNameNone = ""
)

// Fetches a collection of leases from the database.
// Returns an ordered subset of leases and the total number of leases, or an
// error.
//
// The offset and limit specify the beginning of the page and the maximum number
// of leases to show per page.
//
// sortField indicates the database column to use for sorting the data. When
// sortField is the zero value, the lease ID is used for sorting.
//
// sortDir specifies the direction for the sort. If SortDirAny is provided,
// results will be sorted in ascending order.
func GetLeasesByPage(dbi dbops.DBI, offset, limit int64, filters LeasesByPageFilters, sortCol GetLeasesByPageSortColumnName, sortDir SortDirEnum) ([]Lease, int64, error) {
	leases := []Lease{}
	q := dbi.Model(&leases)

	orderExpr, distinctOnFields := prepareOrderAndDistinctExpr("lease", sortCol, sortDir, nil)
	q = q.DistinctOn(distinctOnFields)

	if filters.MachineID != nil && *filters.MachineID != 0 {
		// q = q.Join("JOIN daemon").JoinOn("lease.daemon_id = daemon.id")
		q = q.Where("daemon.machine_id = ?", *filters.MachineID)
	}

	if filters.DaemonID != nil && *filters.DaemonID != 0 {
		q = q.Where("lease.daemon_id = ?", *filters.DaemonID)
	}

	if filters.SubnetID != nil && *filters.SubnetID != 0 {
		q = q.Where("lease.subnet_id = ?", *filters.SubnetID)
	}

	if filters.State != nil {
		q = q.Where("lease.state = ?", *filters.State)
	}

	if filters.LocalSubnetID != nil && *filters.LocalSubnetID != 0 {
		q = q.Where("lease.local_subnet_id = ?", *filters.LocalSubnetID)
	}

	if filters.FilterText != nil && len(*filters.FilterText) > 0 {
		colonlessFilterExpr := "%" + strings.ReplaceAll(*filters.FilterText, ":", "") + "%"
		regFilterExpr := "%" + *filters.FilterText + "%"
		q = q.WhereGroup(func(q *orm.Query) (*orm.Query, error) {
			q = q.WhereOr("text(ip_address) ILIKE ?", regFilterExpr).
				WhereOr("encode(duid, 'hex') ILIKE ?", colonlessFilterExpr).
				WhereOr("REPLACE(CAST(hw_address AS TEXT),':','') ILIKE ?", colonlessFilterExpr).
				WhereOr("encode(client_id, 'hex') ILIKE ?", colonlessFilterExpr).
				WhereOr("hostname ILIKE ?", regFilterExpr)
			return q, nil
		})
	}

	q = q.
		Relation("Daemon").
		Relation("Subnet")

	q = q.OrderExpr(orderExpr)
	q = q.
		Offset(int(offset)).
		Limit(int(limit))

	total, err := q.SelectAndCount()
	if err != nil {
		if pkgerrors.Is(err, pg.ErrNoRows) {
			return nil, 0, nil
		}
		err = pkgerrors.Wrapf(err, "problem getting leases by page")
		return nil, 0, err
	}
	return leases, int64(total), err
}

// Create a model.Lease from the gRPC Lease structure.
func NewLeaseFromGRPC(grpc *agentapi.Lease, daemonID, subnetID int64) (*Lease, error) {
	if grpc == nil {
		return nil, pkgerrors.New("gRPC lease was nil")
	}
	if grpc.ValidLifetime > math.MaxUint32 {
		return nil, pkgerrors.New("Valid lifetime larger than uint32, cannot convert without data loss")
	}
	if grpc.PrefixLen > math.MaxUint8 {
		return nil, pkgerrors.New("Prefix length larger than uint8, which is wildly invalid")
	}
	if grpc.Family != 4 && grpc.Family != 6 {
		return nil, pkgerrors.New("IP address family not 4 or 6")
	}
	ipv := storkutil.IPv4
	if grpc.Family == 6 {
		ipv = storkutil.IPv6
	}
	var userContext map[string]any
	if grpc.UserContext != "" {
		err := json.Unmarshal([]byte(grpc.UserContext), &userContext)
		if err != nil {
			return nil, pkgerrors.Wrap(err, "Unable to parse JSON user context data")
		}
	}
	return &Lease{
		0,
		keadata.Lease{
			Family:            ipv,
			IPAddress:         grpc.IpAddress,
			HWAddress:         grpc.HwAddress,
			DUID:              keadata.NewColonSepHexStr(&grpc.Duid),
			ClientID:          keadata.NewColonSepHexStr(&grpc.ClientID),
			CLTT:              grpc.Cltt,
			ValidLifetime:     uint32(grpc.ValidLifetime),
			LocalSubnetID:     grpc.SubnetID,
			State:             grpc.State,
			PrefixLength:      uint8(grpc.PrefixLen),
			HWAddressSource:   grpc.HwAddressSource,
			Type:              grpc.Type,
			IAID:              grpc.Iaid,
			PreferredLifetime: grpc.PreferredLifetime,
			FqdnFwd:           grpc.FqdnFwd,
			FqdnRev:           grpc.FqdnRev,
			HWType:            grpc.HwType,
			Hostname:          grpc.Hostname,
			UserContext:       userContext,
		},
		daemonID,
		nil,
		subnetID,
		nil,
	}, nil
}

// Find the largest "last_seen_at" value in the Lease table and add one to it,
// returning this value for use in the current lease pull. If there are no rows,
// return 0.
func GetCurrentSeenAt(tx *pg.Tx, daemonID int64) (int64, error) {
	var currentSeenAt int64
	err := tx.Model((*Lease)(nil)).
		ColumnExpr("COALESCE(MAX(?) + 1, 0)", pg.Ident("last_seen_at")).
		Where("daemon_id = ?", daemonID).
		Select(&currentSeenAt)
	return currentSeenAt, err
}

// Delete leases from the lease table which are for a specific daemon and which
// were not seen in the most recent pull.
func DeleteLeasesUnseenSince(tx *pg.Tx, daemonID int64, currentSeenAt int64) error {
	_, err := tx.Model((*Lease)(nil)).
		Where("daemon_id = ?", daemonID).
		Where("last_seen_at < ?", currentSeenAt).
		Delete()
	return err
}

// The data for one bucket in a histogram showing information about leases.
type LeaseHistogramBucket struct {
	// The number of the bucket (1-indexed).
	Bucket int
	// The smallest IP address inside this bucket.
	BucketBottom string
	// The largest IP address inside this bucket.
	BucketTop string
	// The count of some lease-related event affecting IP addresses in the range
	// from BucketBottom to BucketTop. This could be:
	// - the number of active leases to IPs in the range right now
	// In the future, it might be:
	// - the number of lease allocations to IPs the range in the past 24h
	Count int64 `pg:"count_value"`
}

// Get a histogram of lease allocations in a particular IPv4 subnet at this
// moment.
//
// The histogram data will be returned as an ordered list of buckets, each one
// including the bucket number (1-indexed), the lowest and highest IP addresses
// included in that bucket, a count of the number of active leases in the
// bucket, and the percentage of IPs in the bucket with an active lease (range
// 0-1). The histogram will always have 256 equally-sized buckets. The histogram
// will always show at least a /24, even if the subnet referred to by subnetID
// has fewer addresses than a /24. Calling this function on an IPv6 subnet
// returns an error.
func GetLeaseAllocationHistogramForIPv4Subnet(db *pg.DB, subnetID int64) ([]LeaseHistogramBucket, error) {
	family, err := GetSubnetAddressFamily(db, subnetID)
	if err != nil {
		return nil, err
	}
	if family != 4 {
		return nil, pkgerrors.Wrapf(NewErrIPv4Only(subnetID, family), "This function only supports IPv4 addresses")
	}
	dataCTE := getLeaseIPsForSubnet(db, subnetID)
	bucketSettingsCTE := getBucketSettingsForOneSubnet(db, subnetID)
	return getLeaseAllocationHistogram(db, dataCTE, bucketSettingsCTE)
}

// Get a histogram of lease allocations in all known IPv4 subnets at this moment.
//
// The histogram data will be returned as an ordered list of buckets, each one
// including the bucket number (1-indexed), the lowest and highest IP addresses
// included in that bucket, a count of the number of active leases in the
// bucket, and the percentage of IPs in the bucket with an active lease (range
// 0-1). The histogram will always have 256 equally-sized buckets. The histogram
// will always show at least a /24, even if the IPv4 subnets known to Stork all
// occupy an area smaller than a /24.
func GetLeaseAllocationHistogramForAllIPv4Subnets(db *pg.DB) ([]LeaseHistogramBucket, error) {
	dataCTE := getLeaseIPsForAllSubnets(db, 4)
	bucketSettingsCTE := getBucketSettingsForAllIPv4Subnets(db)
	return getLeaseAllocationHistogram(db, dataCTE, bucketSettingsCTE)
}

// Get a histogram of lease allocations based on two Common Table Expressions.
// `dataCTE` must return a list of IP addresses with the column name
// `ip_address`. `bucketSettingsCTE` must return a table with one row and
// four columns:
//   - `bucket_count` with the number of buckets to compute
//   - `min_value` with the lower boundary of the first bucket
//   - `max_value` with the upper boundary of the last bucket
//   - `bucket_size` with the size (in number of contained IP addresses) of each
//     bucket (all buckets must be the same size).
func getLeaseAllocationHistogram(db *pg.DB, dataCTE *pg.Query, bucketSettingsCTE *pg.Query) ([]LeaseHistogramBucket, error) {
	// To all ye who venture here:
	//
	// I am sorry that this is incomprehensible. GoPG claims that its design goal
	// is "to help you write SQL, not to hide or replace it with custom dialect."
	// As you can see below, they have not met this goal, particularly when you do
	// anything that strays from the beaten path. The original, un-mangled,
	// queries as they were first conceived are written here:
	//
	// https://gitlab.isc.org/isc-projects/stork/-/wikis/Lease-Tracking-Histogram-Queries
	//
	// Also I tried to use CREATE FUNCTION to make some of this easier to
	// understand, but defining leakproof functions requires superuser privileges
	// in PostgreSQL, and many administrators do not deploy Stork with those
	// privileges enabled for the Stork user (sensibly). Without leakproof, the
	// query planner can't correctly evaluate the performance implications of the
	// functions, so it's not a good idea to use them.
	histogramCTE := db.Model().
		// This is how you get GoPG to let you specify a "FROM" clause for "tables"
		// that are defined as Common Table Expressions.
		TableExpr("formatted_data, bucket_settings").
		// Do the histogram bucket size computation based on the IP, the chart area,
		// and the static bucket count.
		ColumnExpr("WIDTH_BUCKET(ip_address - '0.0.0.0'::inet, bucket_settings.min_value, bucket_settings.max_value, (SELECT bucket_count FROM bucket_settings)) AS bucket").
		// Aggregate the results by counting unique IPs per bucket.
		ColumnExpr("COUNT(ip_address) AS count_value").
		Group("bucket").
		Order("bucket")

	// Compute the boundaries of each histogram bucket so that consumers of this
	// data can easily determine which range of IPs is included in each bucket.
	allBucketsCTE := db.Model().
		TableExpr("bucket_settings, GENERATE_SERIES(1, bucket_settings.bucket_count) AS fill_buckets (bucket)").
		ColumnExpr("fill_buckets.bucket AS bucket").
		ColumnExpr(`FLOOR(
bucket_settings.min_value + (fill_buckets.bucket - 1) * (
bucket_settings.max_value - bucket_settings.min_value + 1
) / (SELECT bucket_count FROM bucket_settings)
)::bigint AS min_value`).
		ColumnExpr(`FLOOR(
bucket_settings.min_value + fill_buckets.bucket * (
bucket_settings.max_value - bucket_settings.min_value
) / (SELECT bucket_count FROM bucket_settings)
)::bigint AS max_value`)

	buckets := make([]LeaseHistogramBucket, 0, 256)

	err := db.Model().
		// Assemble all of the common table expressions.
		With("formatted_data", dataCTE).
		With("bucket_settings", bucketSettingsCTE).
		// These two reference the prior two by name, so they must come later.
		With("histogram", histogramCTE).
		With("all_buckets", allBucketsCTE).
		// Final query which assembles all the pieces from above into a useful result.
		ColumnExpr("all_buckets.bucket AS bucket").
		// Convert the bucket IPs from BIGINT back to INET by adding them to
		// 0.0.0.0, undoing the conversion made in the dataCTE. Imagine that there
		// is a function BIGINT_TO_INET4(mangled_ip) which expands to
		//
		//    mangled_ip + '0.0.0.0'::inet
		//
		// in use here.
		ColumnExpr("(all_buckets.min_value + '0.0.0.0'::inet) AS bucket_bottom").
		ColumnExpr("(all_buckets.max_value + '0.0.0.0'::inet) AS bucket_top").
		ColumnExpr("SUM(COALESCE(histogram.count_value, 0)) AS count_value").
		// Simpler variation of the table trick above, for when there's just one
		// table name rather than a full expression.
		Table("all_buckets").
		Join("FULL OUTER JOIN histogram ON all_buckets.bucket = histogram.bucket").
		// The bucket_bottom and bucket_top look redundant, but they must appear in
		// the "group by" clause or PostgreSQL will not allow all_buckets.min_value
		// or all_buckets.max_value to appear in the "select" clause.
		Group("all_buckets.bucket", "bucket_bottom", "bucket_top").
		Order("all_buckets.bucket").
		Select(&buckets)

	return buckets, err
}

// Common Table Expression which retrieves all of the unique IPs which are
// currently leased out for a particular subnet.
func getLeaseIPsForSubnet(db *pg.DB, subnetID int64) *pg.Query {
	return db.Model((*Lease)(nil)).
		Where("subnet_id = ?", subnetID).
		Column("ip_address").
		// Distinct is required to ensure each lease is only counted once across all
		// HA relationships.
		Distinct()
}

// Common Table Expression which retrieves all of the unique IPs which are
// currently leased out for all subnets of a particular address family.
func getLeaseIPsForAllSubnets(db *pg.DB, family int) *pg.Query {
	return db.Model((*Lease)(nil)).
		Where("FAMILY(ip_address) = ?", family).
		Column("ip_address").
		// Distinct is required to ensure each lease is only counted once across all
		// HA relationships.
		Distinct()
}

// Common Table Expression which calculates the bucket settings necessary to
// produce a histogram of IP address allocations for one subnet.
func getBucketSettingsForOneSubnet(db *pg.DB, subnetID int64) *pg.Query {
	return db.Model((*Subnet)(nil)).
		Where("id = ?", subnetID).
		// Always show 256 buckets.
		ColumnExpr("256 AS bucket_count").
		// Ensure that the smallest possible chart area is a /24 (with 256 addresses
		// in it) by capping the length of the subnet mask at 24 bits. Also convert
		// the IP address into a BIGINT by subtracting 0.0.0.0 from it, because the
		// histogram bucket function in PostgreSQL only works with numeric types and
		// INET is not a numeric type.
		//
		// Imagine that there is a function CLAMP_CIDR(subnet, n) which expands to
		//
		//   SET_MASKLEN(subnet, LEAST(n, MASKLEN(subnet)))
		//
		// and another function INET4_TO_BIGINT(ip_address) which expands to
		//
		//   ip_address - '0.0.0.0'::inet
		//
		// in use here.
		ColumnExpr("(NETWORK(SET_MASKLEN(?0, LEAST(24, MASKLEN(?0)))) - '0.0.0.0'::inet) AS min_value", pg.Ident("prefix")).
		ColumnExpr("(BROADCAST(SET_MASKLEN(?0, LEAST(24, MASKLEN(?0)))) - '0.0.0.0'::inet) AS max_value", pg.Ident("prefix")).
		// Compute the size of each bucket (the number of IP addresses in it), which
		// is easy to do for this case because it's always a power of two, and the
		// exponent is derived from the netmask length!
		// 2^(24 - 24) = 2^0 = 1, so for a /24, there is 1 IP per bucket.
		// 2^(24 - 23) = 2^1 = 2, so for a /23, there are 2 IPs per bucket.
		// etc.
		ColumnExpr("POWER(2, 24 - LEAST(MASKLEN(?), 24)) AS bucket_size", pg.Ident("prefix"))
}

// Common Table Expression which calculates the bucket settings necessary to
// produce a histogram of IP address allocations for all IPv4 subnets known to
// Stork.
func getBucketSettingsForAllIPv4Subnets(db *pg.DB) *pg.Query {
	return db.Model((*Subnet)(nil)).
		Where("family(prefix) = 4").
		// Always show 256 buckets.
		ColumnExpr("256 AS bucket_count").
		// Ensure that the smallest possible chart area is a /24 (with 256 addresses
		// in it) *and* that the chart area covers the smallest subnet (down to /24)
		// that contains every other IPv4 sunbet known to Stork. This uses the same
		// trick as above by capping the subnet mask length at 24 bits and
		// subtracting 0.0.0.0. Referring to the same function definitions from
		// above, this could be rewritten as:
		//
		//   INET4_TO_BIGINT(NETWORK(CLAMP_CIDR(INET_MERGE(MIN(?0), MAX(?0)), 24)))
		//
		ColumnExpr("(NETWORK(SET_MASKLEN(INET_MERGE(MIN(?0), MAX(?0)), LEAST(24, MASKLEN(INET_MERGE(MIN(?0), MAX(?0)))))) - '0.0.0.0'::inet) AS min_value", pg.Ident("prefix")).
		ColumnExpr("(BROADCAST(SET_MASKLEN(INET_MERGE(MIN(?0), MAX(?0)), LEAST(24, MASKLEN(INET_MERGE(MIN(?0), MAX(?0)))))) - '0.0.0.0'::inet) AS max_value", pg.Ident("prefix")).
		// Same bucket size computation as above, but now with the
		// smallest-covering-subnet expression used in the previous two column
		// expressions.
		ColumnExpr("POWER(2, 24 - LEAST(MASKLEN(inet_merge(MIN(?0), MAX(?0))), 24)) AS bucket_size", pg.Ident("prefix"))
}
