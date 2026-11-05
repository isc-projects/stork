package dbmodel

import (
	"context"
	"encoding/json"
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
func GetCurrentSeenAt(tx *pg.Tx, daemonID int64) (uint64, error) {
	var currentSeenAt uint64
	err := tx.Model((*Lease)(nil)).
		ColumnExpr("COALESCE(MAX(?) + 1, 0)", pg.Ident("last_seen_at")).
		Where("daemon_id = ?", daemonID).
		Select(&currentSeenAt)
	return currentSeenAt, err
}

// Delete leases from the lease table which are for a specific daemon and which
// were not seen in the most recent pull.
func DeleteLeasesUnseenSince(tx *pg.Tx, daemonID int64, currentSeenAt uint64) error {
	_, err := tx.Model((*Lease)(nil)).
		Where("daemon_id = ?", daemonID).
		Where("last_seen_at < ?", currentSeenAt).
		Delete()
	return err
}
