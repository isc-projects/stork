package dbmodel

import (
	"math"
	"testing"

	"github.com/go-pg/pg/v10"
	log "github.com/sirupsen/logrus"
	require "github.com/stretchr/testify/require"
	agentapi "isc.org/stork/api"
	keaconfig "isc.org/stork/daemoncfg/kea"
	keadata "isc.org/stork/daemondata/kea"
	"isc.org/stork/datamodel/daemonname"
	dbops "isc.org/stork/server/database"
	dbtest "isc.org/stork/server/database/test"

	storkutil "isc.org/stork/util"
)

// Adds daemons to be used with subnet tests.
// This function creates two machines with two daemons each, one DHCPv4 and one DHCPv6.
// Each daemon has one subnet. The DHCPv4 daemon leases from 192.0.2.0/24. The DHCPv6
// daemon leases from 2001:db8:1::0/64. The local subnet ID for each v4 daemon is 7.
// The local subnet ID for each v6 daemon is 6.
func addTestLeaseDaemons(t *testing.T, db *dbops.PgDB) (daemons []*Daemon, subnets []*Subnet) {
	// Add two machines with two daemons each.
	for i := range 2 {
		m := &Machine{
			ID:        int64(9 + i),
			Address:   "localhost",
			AgentPort: int64(8080 + i),
		}
		err := AddMachine(db, m)
		require.NoError(t, err)

		accessPointV4 := AccessPoint{
			Type:    AccessPointControl,
			Address: "cool.example.org",
			Port:    int64(1234 + i),
			Key:     "",
		}
		accessPointV6 := accessPointV4

		// Create DHCPv4 daemon
		daemon4 := NewDaemon(m, daemonname.DHCPv4, true, []*AccessPoint{&accessPointV4})
		daemon4.KeaDaemon.Config = getTestConfigWithIPv4Subnets(t)
		daemon4.KeaDaemon.Config.DHCPv4Config.LeaseDatabase = &keaconfig.Database{
			Type: "memfile",
		}
		err = AddDaemon(db, daemon4)
		require.NoError(t, err)
		daemons = append(daemons, daemon4)

		// Create one subnet for the DHCPv4 daemon
		subnet4 := &Subnet{
			Prefix: "192.0.2.0/24",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID:      daemon4.ID,
					LocalSubnetID: 7,
					AddressPools: []AddressPool{
						{
							LowerBound: "192.0.2.1",
							UpperBound: "192.0.2.254",
						},
					},
				},
			},
		}
		err = AddSubnet(db, subnet4)
		require.NoError(t, err)
		subnets = append(subnets, subnet4)

		// Create DHCPv6 daemon
		daemon6 := NewDaemon(m, daemonname.DHCPv6, true, []*AccessPoint{&accessPointV6})
		daemon6.KeaDaemon.Config = getTestConfigWithIPv6Subnets(t)
		daemon6.KeaDaemon.Config.DHCPv6Config.LeaseDatabase = &keaconfig.Database{
			Type: "memfile",
		}
		err = AddDaemon(db, daemon6)
		require.NoError(t, err)
		daemons = append(daemons, daemon6)

		// Create one subnet for the DHCPv6 daemon
		subnet6 := &Subnet{
			Prefix: "2001:db8:1::/64",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID:      daemon6.ID,
					LocalSubnetID: 6,
					AddressPools: []AddressPool{
						{
							LowerBound: "2001:db8:1::1",
							UpperBound: "2001:db8:1::ffff",
						},
					},
				},
			},
		}
		err = AddSubnet(db, subnet6)
		require.NoError(t, err)
		subnets = append(subnets, subnet6)
	}
	return daemons, subnets
}

// testHelperAddMockLeases is a testing helper function which adds a few example
// leases to the database.  The example leases are in the subnets "192.0.2.0/24" and
// "2001:db8:1::0/64", and this function expects the first subnet provided in
// subnets to also have one of those prefixes.
func testHelperAddMockLeases(t *testing.T, db *dbops.PgDB, daemons []*Daemon, subnets []*Subnet) []*Lease {
	// The tests rely on the indexes of these leases remaining the same. Please only add
	// new leases at the end of the list.
	duid01 := "01:01:01:01:01:01:01:01"
	duid0102 := "01:01:01:01:01:01:01:02"
	duid0103 := "01:01:01:01:01:01:01:03"
	duid0104 := "01:01:01:01:01:01:01:04"
	leases := []*Lease{
		// 0. Valid IPv4 lease.
		{
			DaemonID: daemons[0].ID,
			SubnetID: subnets[0].ID,
			Lease: keadata.Lease{
				Family:        4,
				HWAddress:     "00:00:00:00:00:01",
				IPAddress:     "192.0.2.9",
				CLTT:          9999,
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 7,
				LastSeenAt:    6,
			},
		},
		// 1. Expired IPv4 lease.
		{
			DaemonID: daemons[0].ID,
			SubnetID: subnets[0].ID,
			Lease: keadata.Lease{
				Family:        4,
				HWAddress:     "00:00:00:00:00:02",
				IPAddress:     "192.0.2.11",
				CLTT:          10000,
				State:         keadata.LeaseStateExpiredReclaimed,
				ValidLifetime: 3600,
				LocalSubnetID: 7,
				LastSeenAt:    5,
			},
		},
		// 2. Valid IPv6 lease.
		{
			DaemonID: daemons[1].ID,
			SubnetID: subnets[1].ID,
			Lease: keadata.Lease{
				Family:        6,
				DUID:          keadata.NewColonSepHexStr(&duid01),
				IPAddress:     "2001:db8:1::4",
				CLTT:          10001,
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 6,
				LastSeenAt:    6,
			},
		},
		// 3. Registered IPv6 lease.
		{
			DaemonID: daemons[1].ID,
			SubnetID: subnets[1].ID,
			Lease: keadata.Lease{
				Family:        6,
				DUID:          keadata.NewColonSepHexStr(&duid0102),
				IPAddress:     "2001:db8:1::402",
				CLTT:          10002,
				State:         keadata.LeaseStateRegistered,
				ValidLifetime: 3600,
				LocalSubnetID: 6,
				LastSeenAt:    6,
			},
		},
		// 4. Valid IPv6 lease with Client ID.
		{
			DaemonID: daemons[1].ID,
			SubnetID: subnets[1].ID,
			Lease: keadata.Lease{
				Family:        6,
				ClientID:      keadata.NewColonSepHexStr(&duid0103),
				IPAddress:     "2001:db8:1::404",
				CLTT:          10002,
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 6,
				LastSeenAt:    6,
			},
		},
		// 5. Valid IPv6 lease with hostname.
		{
			DaemonID: daemons[1].ID,
			SubnetID: subnets[1].ID,
			Lease: keadata.Lease{
				Family:        6,
				DUID:          keadata.NewColonSepHexStr(&duid0104),
				IPAddress:     "2001:db8:1::408",
				CLTT:          10002,
				Hostname:      "client.example",
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 6,
				LastSeenAt:    6,
			},
		},
	}
	for _, lease := range leases {
		err := AddLease(db, lease)
		require.NoError(t, err)
		require.NotZero(t, lease.ID)
	}
	var leaseCheck []struct {
		HexDUID     string
		HexClientID string
	}
	err := db.Model((*Lease)(nil)).
		ColumnExpr("encode(duid, 'hex') as hex_DUID").
		ColumnExpr("encode(client_id, 'hex') as hex_client_ID").
		Select(&leaseCheck)
	require.NoError(t, err)
	log.WithField("leaseCheck", leaseCheck).Info("leases from DB, as hex")
	return leases
}

// Verify that AddLease adds a lease to the database with correct values (and
// can come back out of the database unmodified).
func TestAddLease(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)

	// Add a lease in subnet 1 (192.0.2.0/24).
	lease := &Lease{
		DaemonID: daemons[0].ID,
		SubnetID: subnets[0].ID,
		Lease: keadata.Lease{
			Family:        4,
			HWAddress:     "00:00:00:00:00:01",
			IPAddress:     "192.0.2.9",
			CLTT:          9999,
			State:         keadata.LeaseStateDefault,
			ValidLifetime: 3600,
			LocalSubnetID: 7,
		},
	}
	err := AddLease(db, lease)
	require.NoError(t, err)
	require.NotZero(t, lease.ID)

	// Get the host from the database.
	returned, err := GetLeaseByID(db, lease.ID)
	require.NoError(t, err)
	require.NotNil(t, returned)

	require.Equal(t, lease.ID, returned.ID)
	require.Equal(t, lease.IPAddress, returned.IPAddress)
	require.Equal(t, lease.HWAddress, returned.HWAddress)
	require.Equal(t, lease.CLTT, returned.CLTT)
	require.Equal(t, lease.State, returned.State)
	require.Equal(t, lease.ValidLifetime, returned.ValidLifetime)
	require.Equal(t, lease.LocalSubnetID, returned.LocalSubnetID)

	// Make sure the linked relations worked too
	require.Equal(t, lease.SubnetID, returned.SubnetID)
	require.Equal(t, lease.DaemonID, returned.DaemonID)
	require.NotNil(t, returned.Daemon)
	require.NotNil(t, returned.Subnet)
}

// Verify that AddLease also works if you give it a transaction struct, rather
// than a db struct.
func TestAddLeaseWorksInTransaction(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)

	// Add a lease in subnet 2 (2001:db8:1::0).
	duid := "0000000000112233445566ff"
	lease := &Lease{
		DaemonID: daemons[1].ID,
		SubnetID: subnets[1].ID,
		Lease: keadata.Lease{
			Family:        6,
			DUID:          keadata.NewColonSepHexStr(&duid),
			IPAddress:     "2001:db8:1::67",
			CLTT:          9999,
			State:         keadata.LeaseStateExpiredReclaimed,
			ValidLifetime: 3600,
			LocalSubnetID: 4,
			PrefixLength:  128,
		},
	}
	err := db.RunInTransaction(t.Context(), func(tx *pg.Tx) error {
		return AddLease(tx, lease)
	})
	require.NoError(t, err)
	require.NotZero(t, lease.ID)

	// Get the host from the database.
	returned, err := GetLeaseByID(db, lease.ID)
	require.NoError(t, err)
	require.NotNil(t, returned)

	require.Equal(t, lease.ID, returned.ID)
	require.Equal(t, lease.IPAddress, returned.IPAddress)
	require.Equal(t, lease.HWAddress, returned.HWAddress)
	require.Equal(t, lease.CLTT, returned.CLTT)
	require.Equal(t, lease.State, returned.State)
	require.Equal(t, lease.ValidLifetime, returned.ValidLifetime)
	require.Equal(t, lease.LocalSubnetID, returned.LocalSubnetID)

	// Make sure the linked relations worked too
	require.Equal(t, lease.SubnetID, returned.SubnetID)
	require.Equal(t, lease.DaemonID, returned.DaemonID)
	require.NotNil(t, returned.Daemon)
	require.NotNil(t, returned.Subnet)
}

// Confirm that [AddLease] correctly rejects any requests to insert a `nil` lease.
func TestAddLeaseRejectsNilLease(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	err := AddLease(db, nil)
	require.ErrorContains(t, err, "nil lease")
}

// Confirm that the return values from GetLeaseByID are as expected when there
// is no lease matching the provided ID.
func TestGetLeaseReturnsNoErrorForNonexistentLease(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	_, _ = addTestLeaseDaemons(t, db)

	lease, err := GetLeaseByID(db, 67)
	require.Nil(t, lease)
	require.Nil(t, err)
}

// Confirm that AddLease returns an error if you try to insert a structure which
// links to a nonexistent Daemon.
func TestAddLeaseReturnsErrorWhenForeignKeyConstraintFails(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	_, subnets := addTestLeaseDaemons(t, db)

	// Add a lease in subnet 1 (192.0.2.0/24).
	lease := &Lease{
		DaemonID: 9001,
		SubnetID: subnets[0].ID,
		Lease: keadata.Lease{
			Family:        4,
			HWAddress:     "00:00:00:00:00:01",
			IPAddress:     "192.0.2.11",
			CLTT:          9999,
			State:         keadata.LeaseStateDefault,
			ValidLifetime: 3600,
			LocalSubnetID: 7,
		},
	}
	err := AddLease(db, lease)
	require.ErrorContains(t, err, "problem inserting lease")
}

// Confirm that AddLease correctly updates a lease when the lease already exists
// in the table.
func TestAddLeaseUpdatesExistingLease(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	originalLeases := testHelperAddMockLeases(t, db, daemons, subnets)

	t.Run("matching hardware address", func(t *testing.T) {
		// Copy the lease so I can change bits of it and insert it again.
		newLease := *originalLeases[0]
		newLease.CLTT = 99999
		newLease.State = keadata.LeaseStateExpiredReclaimed

		err := AddLease(db, &newLease)
		updatedLease, err2 := GetLeaseByID(db, newLease.ID)

		require.NoError(t, err)
		require.NoError(t, err2)

		require.EqualValues(t, newLease.CLTT, updatedLease.CLTT)
		require.EqualValues(t, newLease.State, updatedLease.State)
	})
	t.Run("matching duid", func(t *testing.T) {
		newLease := *originalLeases[2]
		newLease.CLTT = 99999
		newLease.State = keadata.LeaseStateDefault

		err := AddLease(db, &newLease)
		updatedLease, err2 := GetLeaseByID(db, newLease.ID)

		require.NoError(t, err)
		require.NoError(t, err2)

		require.EqualValues(t, newLease.CLTT, updatedLease.CLTT)
		require.EqualValues(t, newLease.State, updatedLease.State)
	})
	t.Run("matching client id", func(t *testing.T) {
		newLease := *originalLeases[4]
		newLease.CLTT = 99999
		newLease.State = keadata.LeaseStateExpiredReclaimed

		err := AddLease(db, &newLease)
		updatedLease, err2 := GetLeaseByID(db, newLease.ID)

		require.NoError(t, err)
		require.NoError(t, err2)

		require.EqualValues(t, newLease.CLTT, updatedLease.CLTT)
		require.EqualValues(t, newLease.State, updatedLease.State)
	})
}

// Verify that [AddLease] correctly inserts a lease with valid lifetime = 0.
func TestAddLeaseWithZeroValidLifetime(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	originalLeases := testHelperAddMockLeases(t, db, daemons, subnets)

	// Copy the lease so I can change bits of it and insert it.
	newLease := *originalLeases[0]
	newLease.CLTT = 0
	newLease.ValidLifetime = 0

	err := AddLease(db, &newLease)
	addedLease, err2 := GetLeaseByID(db, newLease.ID)

	require.NoError(t, err)
	require.NoError(t, err2)

	require.EqualValues(t, newLease.CLTT, addedLease.CLTT)
	require.EqualValues(t, newLease.ValidLifetime, addedLease.ValidLifetime)
}

// Verify that [AddLease] correctly inserts a lease with various fields set to
// values above 2^31, which were rejected before fixing #2810.
func TestAddLeaseWithUint32ValuesThatDontFitInInt32(t *testing.T) {
	// This was previously INTEGER (int32), is now BIGINT (int64).
	t.Run("valid_lifetime", func(t *testing.T) {
		db, _, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()
		daemons, subnets := addTestLeaseDaemons(t, db)
		originalLeases := testHelperAddMockLeases(t, db, daemons, subnets)

		// Copy the lease so I can change bits of it and insert it.
		newLease := *originalLeases[0]
		newLease.ValidLifetime = (1 << 31) + 1

		err := AddLease(db, &newLease)
		addedLease, err2 := GetLeaseByID(db, newLease.ID)

		require.NoError(t, err)
		require.NoError(t, err2)

		require.EqualValues(t, newLease.ValidLifetime, addedLease.ValidLifetime)
	})
	// This was previously INTEGER (int32), is now BIGINT (int64).
	t.Run("iaid", func(t *testing.T) {
		db, _, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()
		daemons, subnets := addTestLeaseDaemons(t, db)
		originalLeases := testHelperAddMockLeases(t, db, daemons, subnets)

		// Copy the lease so I can change bits of it and insert it.
		newLease := *originalLeases[0]
		newLease.IAID = (1 << 31) + 1

		err := AddLease(db, &newLease)
		addedLease, err2 := GetLeaseByID(db, newLease.ID)

		require.NoError(t, err)
		require.NoError(t, err2)

		require.EqualValues(t, newLease.IAID, addedLease.IAID)
	})
	// This was previously INTEGER (int32), is now BIGINT (int64).
	t.Run("preferred_lifetime", func(t *testing.T) {
		db, _, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()
		daemons, subnets := addTestLeaseDaemons(t, db)
		originalLeases := testHelperAddMockLeases(t, db, daemons, subnets)

		// Copy the lease so I can change bits of it and insert it.
		newLease := *originalLeases[0]
		newLease.PreferredLifetime = (1 << 31) + 1

		err := AddLease(db, &newLease)
		addedLease, err2 := GetLeaseByID(db, newLease.ID)

		require.NoError(t, err)
		require.NoError(t, err2)

		require.EqualValues(t, newLease.PreferredLifetime, addedLease.PreferredLifetime)
	})
	// This was previously INTEGER (int32), is now BIGINT (int64). The Go
	// structure uses uint64, so half of all uint64 values cannot be represented.
	// However, CLTT represents a time in seconds since the Unix epoch, and (2 ^
	// 63) seconds after 1 January 1970 (UTC) is so far into the future that
	// date(1) on my system refuses to even calculate what date it would be.
	// Back-of-a-napkin math indicates that it's hundreds of billions of years in
	// the future, or tens of times longer than the universe has existed.
	t.Run("cltt", func(t *testing.T) {
		db, _, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()
		daemons, subnets := addTestLeaseDaemons(t, db)
		originalLeases := testHelperAddMockLeases(t, db, daemons, subnets)

		// Copy the lease so I can change bits of it and insert it.
		newLease := *originalLeases[0]
		newLease.CLTT = (1 << 31) + 1

		err := AddLease(db, &newLease)
		addedLease, err2 := GetLeaseByID(db, newLease.ID)

		require.NoError(t, err)
		require.NoError(t, err2)

		require.EqualValues(t, newLease.CLTT, addedLease.CLTT)
	})
	// This was previously INTEGER (int32), is now BIGINT (int64).
	t.Run("hw_type", func(t *testing.T) {
		db, _, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()
		daemons, subnets := addTestLeaseDaemons(t, db)
		originalLeases := testHelperAddMockLeases(t, db, daemons, subnets)

		// Copy the lease so I can change bits of it and insert it.
		newLease := *originalLeases[0]
		newVal := uint32((1 << 31) + 1)
		newLease.HWType = &newVal

		err := AddLease(db, &newLease)
		addedLease, err2 := GetLeaseByID(db, newLease.ID)

		require.NoError(t, err)
		require.NoError(t, err2)

		require.EqualValues(t, newLease.HWType, addedLease.HWType)
	})
	// This was previously INTEGER (int32), is now BIGINT (int64).
	t.Run("last_seen_at", func(t *testing.T) {
		db, _, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()
		daemons, subnets := addTestLeaseDaemons(t, db)
		originalLeases := testHelperAddMockLeases(t, db, daemons, subnets)

		// Copy the lease so I can change bits of it and insert it.
		newLease := *originalLeases[0]
		newLease.LastSeenAt = int64((1 << 31) + 1)

		err := AddLease(db, &newLease)
		addedLease, err2 := GetLeaseByID(db, newLease.ID)

		require.NoError(t, err)
		require.NoError(t, err2)

		require.EqualValues(t, newLease.LastSeenAt, addedLease.LastSeenAt)
	})
}

// Confirm that [GetLeaseByID] returns an error when there is a database issue *other*
// than "there is no lease with that ID".
func TestGetLeaseByIDDatabaseError(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	err := db.Close()
	require.NoError(t, err)

	lease, err := GetLeaseByID(db, 1)
	require.Nil(t, lease)
	require.ErrorContains(t, err, "database is closed")
}

// Verify that [GetLeasesByPage] operates correctly and returns no errors when
// no filters are specified.
func TestGetLeasesByPageNoFilter(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)

	lease := &Lease{
		DaemonID: daemons[0].ID,
		SubnetID: subnets[0].ID,
		Lease: keadata.Lease{
			Family:        4,
			HWAddress:     "00:00:00:00:00:01",
			IPAddress:     "192.0.2.9",
			CLTT:          9999,
			State:         keadata.LeaseStateDefault,
			ValidLifetime: 3600,
			LocalSubnetID: 7,
		},
	}
	err := AddLease(db, lease)
	require.NoError(t, err)
	require.NotZero(t, lease.ID)

	filters := LeasesByPageFilters{}
	returned, total, err := GetLeasesByPage(db, 0, 10, filters, "", SortDirAny)

	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, returned, 1)
	require.EqualValues(t, 9999, returned[0].CLTT)
}

// Verify that [GetLeasesByPage] correctly filters the list of leases by subnet.
func TestGetLeasesByPageFilteredBySubnet(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	leases := testHelperAddMockLeases(t, db, daemons, subnets)

	filters := LeasesByPageFilters{
		SubnetID: &subnets[1].ID,
	}
	returned, total, err := GetLeasesByPage(db, 0, 10, filters, "", SortDirAsc)

	require.NoError(t, err)
	require.EqualValues(t, 4, total)
	require.Len(t, returned, 4)
	require.NotNil(t, returned[0])
	require.Equal(t, leases[2].ID, returned[0].ID)
	require.NotNil(t, returned[1])
	require.Equal(t, leases[3].ID, returned[1].ID)
}

// Verify that [GetLeasesByPage] correctly filters the leases by Kea subnet ID.
func TestGetLeasesByPageFilteredByLocalSubnetID(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	leases := testHelperAddMockLeases(t, db, daemons, subnets)

	filters := LeasesByPageFilters{
		LocalSubnetID: &subnets[1].LocalSubnets[0].LocalSubnetID,
	}
	returned, total, err := GetLeasesByPage(db, 0, 10, filters, "", SortDirAsc)

	require.NoError(t, err)
	require.EqualValues(t, 4, total)
	require.Len(t, returned, 4)
	require.NotNil(t, returned[0])
	require.Equal(t, leases[2].ID, returned[0].ID)
	require.NotNil(t, returned[1])
	require.Equal(t, leases[3].ID, returned[1].ID)
}

// Verify that [GetLeasesByPage] correctly filters the list of leases by daemon.
func TestGetLeasesByPageFilteredByDaemon(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	leases := testHelperAddMockLeases(t, db, daemons, subnets)

	filters := LeasesByPageFilters{
		DaemonID: &daemons[1].ID,
	}
	returned, total, err := GetLeasesByPage(db, 0, 10, filters, "", SortDirAsc)

	require.NoError(t, err)
	require.EqualValues(t, 4, total)
	require.Len(t, returned, 4)
	require.NotNil(t, returned[0])
	require.Equal(t, leases[2].ID, returned[0].ID)
	require.NotNil(t, returned[1])
	require.Equal(t, leases[3].ID, returned[1].ID)
}

// Verify that [GetLeasesByPage] correctly filters the list of leases by machine.
func TestGetLeasesByPageFilteredByMachine(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	leases := testHelperAddMockLeases(t, db, daemons, subnets)

	filters := LeasesByPageFilters{
		MachineID: &daemons[0].Machine.ID,
	}
	returned, total, err := GetLeasesByPage(db, 0, 10, filters, "", SortDirAsc)

	require.NoError(t, err)
	require.EqualValues(t, 6, total)
	require.Len(t, returned, 6)
	require.NotNil(t, returned[0])
	require.Equal(t, leases[0].ID, returned[0].ID)
	require.NotNil(t, returned[1])
	require.Equal(t, leases[1].ID, returned[1].ID)
	require.NotNil(t, returned[1])
	require.Equal(t, leases[2].ID, returned[2].ID)
	require.NotNil(t, returned[1])
	require.Equal(t, leases[3].ID, returned[3].ID)
}

// Verify that [GetLeasesByPage] correctly filters the list of leases by lease state.
func TestGetLeasesByPageFilteredByState(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	leases := testHelperAddMockLeases(t, db, daemons, subnets)

	stateExpired := int64(keadata.LeaseStateExpiredReclaimed)
	filtersExpired := LeasesByPageFilters{
		State: &stateExpired,
	}
	stateValid := int64(keadata.LeaseStateDefault)
	filtersValid := LeasesByPageFilters{
		State: &stateValid,
	}

	// Act
	returnedExpired, totalExpired, errExpired := GetLeasesByPage(db, 0, 10, filtersExpired, "", SortDirAsc)
	returnedValid, totalValid, errValid := GetLeasesByPage(db, 0, 10, filtersValid, "", SortDirAsc)

	// Assert
	require.NoError(t, errExpired)
	require.EqualValues(t, 1, totalExpired)
	require.Len(t, returnedExpired, 1)
	require.NotNil(t, returnedExpired[0])
	require.Equal(t, leases[1].ID, returnedExpired[0].ID)
	require.EqualValues(t, stateExpired, returnedExpired[0].State)

	require.NoError(t, errValid)
	require.EqualValues(t, 4, totalValid)
	require.Len(t, returnedValid, 4)
	for _, lease := range returnedValid {
		require.NotNil(t, lease)
		require.EqualValues(t, stateValid, lease.State)
	}
}

// Verify that [GetLeasesByPage] correctly filters the list of leases by text.
func TestGetLeasesByPageFilteredByText(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	leases := testHelperAddMockLeases(t, db, daemons, subnets)

	testCases := []struct {
		desc       string
		filterText string
		expectedID int64
	}{
		{desc: "IP", filterText: "192.0.2.9", expectedID: leases[0].ID},
		{desc: "DUID", filterText: "01:01:01:01:01:01:01:01", expectedID: leases[2].ID},
		{desc: "MAC", filterText: "00:00:00:00:00:01", expectedID: leases[0].ID},
		{desc: "Client ID", filterText: "01:01:01:01:01:01:01:03", expectedID: leases[4].ID},
		{desc: "Hostname", filterText: "client.example", expectedID: leases[5].ID},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			filters := LeasesByPageFilters{
				FilterText: &tc.filterText,
			}
			returned, total, err := GetLeasesByPage(db, 0, 10, filters, "", SortDirAsc)

			require.NoError(t, err)
			require.EqualValues(t, 1, total)
			require.Len(t, returned, 1)
			require.NotNil(t, returned[0])
			require.Equal(t, tc.expectedID, returned[0].ID)
		})
	}
}

// Verify that [GetLeasesByPage] correctly sorts the leases by state when requested to.
func TestGetLeasesByPageSortedByState(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	_ = testHelperAddMockLeases(t, db, daemons, subnets)

	filters := LeasesByPageFilters{}
	returned, total, err := GetLeasesByPage(db, 0, 10, filters, "state", SortDirAsc)

	require.NoError(t, err)
	require.EqualValues(t, total, 6)
	require.Len(t, returned, 6)
	for idx, lease := range returned {
		if idx == 0 {
			continue
		}
		// The previous row's state must be less than or equal to this row's state,
		// otherwise it isn't sorted.
		require.LessOrEqual(t, returned[idx-1].State, lease.State)
	}
}

// Verify that [GetLeasesByPage] returns ([], 0, nil) when there are no rows.
func TestGetLeasesByPageReturns0WhenNoRows(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	filters := LeasesByPageFilters{}

	returned, total, err := GetLeasesByPage(db, 0, 10, filters, "", SortDirAsc)

	require.NoError(t, err)
	require.EqualValues(t, 0, total)
	require.NotNil(t, returned)
	require.Len(t, returned, 0)
}

// Verify that [GetLeasesByPage] propagates an error when the DB has some issue other
// than [pg.ErrNoRows].
func TestGetLeasesByPageWhenDBHasError(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	teardown()

	filters := LeasesByPageFilters{}
	returned, total, err := GetLeasesByPage(db, 0, 10, filters, "", SortDirAsc)

	require.ErrorContains(t, err, "database is closed")
	require.EqualValues(t, 0, total)
	require.Nil(t, returned)
}

// Verify that the conversion from the gRPC API structure to this one copies all
// the data it needs to, into the correct places.
func TestFromGRPC(t *testing.T) {
	// Arrange
	hwtype := uint32(7)
	v4 := agentapi.Lease{
		Family:        agentapi.Lease_V4,
		IpAddress:     "192.168.1.32",
		HwAddress:     "00:00:00:00:00:00",
		Expire:        1000,
		Cltt:          100,
		ValidLifetime: 900,
		SubnetID:      10,
		State:         1,
		Hostname:      "hostv4.example",
		UserContext:   "{\"potato\":\"mashed\"}",
		FqdnFwd:       false,
		FqdnRev:       true,
	}
	v6 := agentapi.Lease{
		Type:              "0",
		Family:            agentapi.Lease_V6,
		IpAddress:         "fd75:9fa5:e76b:0:0:0:0:20",
		Duid:              "00:00:00:00:00:00:00:00",
		HwAddress:         "00:00:00:00:00:01",
		Expire:            1002,
		Cltt:              101,
		ValidLifetime:     901,
		SubnetID:          9,
		State:             2,
		PrefixLen:         128,
		Hostname:          "hostv6.example",
		Iaid:              10,
		PreferredLifetime: 2250,
		HwType:            &hwtype,
		HwAddressSource:   "DOCSIS CMTS",
		UserContext:       "{\"potato\":\"fried\"}",
		FqdnFwd:           true,
		FqdnRev:           false,
	}

	expectedv4 := Lease{
		Lease: keadata.Lease{
			Family:        storkutil.IPv4,
			HWAddress:     v4.HwAddress,
			IPAddress:     v4.IpAddress,
			CLTT:          v4.Cltt,
			ValidLifetime: 900,
			LocalSubnetID: v4.SubnetID,
			State:         1,
			ClientID:      keadata.NewColonSepHexStrZero(),
			DUID:          keadata.NewColonSepHexStrZero(),
			UserContext:   map[string]any{"potato": "mashed"},
			Hostname:      "hostv4.example",
			FqdnFwd:       false,
			FqdnRev:       true,
		},
		DaemonID: 99,
		SubnetID: 1,
	}
	expectedv6 := Lease{
		Lease: keadata.Lease{
			Type:              "0",
			Family:            storkutil.IPv6,
			DUID:              keadata.NewColonSepHexStr(&v6.Duid),
			ClientID:          keadata.NewColonSepHexStrZero(),
			IPAddress:         v6.IpAddress,
			HWAddress:         "00:00:00:00:00:01",
			CLTT:              v6.Cltt,
			ValidLifetime:     901,
			LocalSubnetID:     v6.SubnetID,
			State:             2,
			PrefixLength:      128,
			IAID:              10,
			PreferredLifetime: 2250,
			HWType:            &hwtype,
			HWAddressSource:   "DOCSIS CMTS",
			UserContext:       map[string]any{"potato": "fried"},
			Hostname:          "hostv6.example",
			FqdnFwd:           true,
			FqdnRev:           false,
		},
		DaemonID: 100,
		SubnetID: 2,
	}

	// Act
	actualv4, errv4 := NewLeaseFromGRPC(&v4, 99, 1)
	actualv6, errv6 := NewLeaseFromGRPC(&v6, 100, 2)

	// Assert
	require.NoError(t, errv4)
	require.NoError(t, errv6)
	require.Equal(t, &expectedv4, actualv4)
	require.Equal(t, &expectedv6, actualv6)
}

// Check the various error conditions for LeaseFromGRPC (described within).
func TestFromGRPCWithErrors(t *testing.T) {
	t.Parallel()
	t.Run("nil input", func(t *testing.T) {
		t.Parallel()
		lease, err := NewLeaseFromGRPC(nil, 1, 1)
		require.ErrorContains(t, err, "nil")
		require.Nil(t, lease)
	})
	t.Run("valid lifetime too big", func(t *testing.T) {
		t.Parallel()
		badLft := agentapi.Lease{
			Family:        agentapi.Lease_V4,
			IpAddress:     "192.168.1.32",
			HwAddress:     "00:00:00:00:00:00",
			Expire:        1000,
			Cltt:          100,
			ValidLifetime: math.MaxUint32 + 2,
			SubnetID:      10,
			State:         1,
		}
		lease, err := NewLeaseFromGRPC(&badLft, 1, 1)
		require.ErrorContains(t, err, "uint32")
		require.Nil(t, lease)
	})
	t.Run("prefix length too long", func(t *testing.T) {
		t.Parallel()
		badPrefixLen := agentapi.Lease{
			Family:        agentapi.Lease_V6,
			IpAddress:     "fd75:9fa5:e76b:0:0:0:0:20",
			Duid:          "00:00:00:00:00:00:00:00",
			Expire:        1002,
			Cltt:          101,
			ValidLifetime: 901,
			SubnetID:      9,
			State:         2,
			PrefixLen:     9001,
		}
		lease, err := NewLeaseFromGRPC(&badPrefixLen, 1, 1)
		require.ErrorContains(t, err, "uint8")
		require.Nil(t, lease)
	})
	t.Run("no IPv5", func(t *testing.T) {
		t.Parallel()
		badIPVersion := agentapi.Lease{
			Family:        5,
			IpAddress:     "fd75:9fa5:e76b:0:0:0:0:20",
			Duid:          "00:00:00:00:00:00:00:00",
			Expire:        1002,
			Cltt:          101,
			ValidLifetime: 901,
			SubnetID:      9,
			State:         2,
			PrefixLen:     128,
		}
		lease, err := NewLeaseFromGRPC(&badIPVersion, 1, 1)
		require.ErrorContains(t, err, "4 or 6")
		require.Nil(t, lease)
	})
	t.Run("invalid JSON in usercontext", func(t *testing.T) {
		t.Parallel()
		badUserCtx := agentapi.Lease{
			Family:        6,
			IpAddress:     "fd75:9fa5:e76b:0:0:0:0:20",
			Duid:          "00:00:00:00:00:00:00:00",
			Expire:        1002,
			Cltt:          101,
			ValidLifetime: 901,
			SubnetID:      9,
			State:         2,
			PrefixLen:     128,
			UserContext:   "{",
		}
		lease, err := NewLeaseFromGRPC(&badUserCtx, 1, 1)
		require.ErrorContains(t, err, "JSON")
		require.Nil(t, lease)
	})
}

func TestGetCurrentSeenAt(t *testing.T) {
	t.Run("returns 0 with no leases", func(t *testing.T) {
		// Arrange
		db, _, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()
		daemons, _ := addTestLeaseDaemons(t, db)

		// Act
		var result int64
		err := db.RunInTransaction(t.Context(), func(tx *pg.Tx) error {
			var err error
			result, err = GetCurrentSeenAt(tx, daemons[0].ID)
			return err
		})
		// Assert
		require.NoError(t, err)
		require.EqualValues(t, result, 0)
	})
	t.Run("returns correct value with some leases", func(t *testing.T) {
		// Arrange
		db, _, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()
		daemons, subnets := addTestLeaseDaemons(t, db)
		_ = testHelperAddMockLeases(t, db, daemons, subnets)

		// Act
		var result int64
		err := db.RunInTransaction(t.Context(), func(tx *pg.Tx) error {
			var err error
			result, err = GetCurrentSeenAt(tx, daemons[0].ID)
			return err
		})
		// Assert
		require.NoError(t, err)
		require.EqualValues(t, 7, result)
	})
}

func TestDeleteLeasesUnseenSince(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	_ = testHelperAddMockLeases(t, db, daemons, subnets)

	// Act
	err := db.RunInTransaction(t.Context(), func(tx *pg.Tx) error {
		return DeleteLeasesUnseenSince(tx, daemons[0].ID, 6)
	})
	leases, _, err2 := GetLeasesByPage(db, 0, 30, LeasesByPageFilters{}, "", "")
	// Assert
	require.NoError(t, err)
	require.NoError(t, err2)
	for _, lease := range leases {
		require.GreaterOrEqual(t, lease.LastSeenAt, int64(6))
	}
}

// Verify that [GetLeaseAllocationHistogramForIPv4Subnet] is able to obtain a
// correct histogram for a specific IPv4 subnet.
func TestGetLeaseAllocationHistogramForIPv4Subnet(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	// This adds 192.0.2.9 and 192.0.2.11 in subnet 0
	_ = testHelperAddMockLeases(t, db, daemons, subnets)

	// Act
	buckets, err := GetLeaseAllocationHistogramForIPv4Subnet(db, subnets[0].ID)

	// Assert
	require.NoError(t, err)
	require.Len(t, buckets, 256)
	for idx, bucket := range buckets {
		// Only buckets 9 and 11 should have a count of 1 (one lease); all
		// others should be empty (count of 0, zero leases)
		if idx == 9 || idx == 11 {
			require.EqualValues(t, 1, bucket.Count, "bucket %d (%s to %s) should have count 1", idx, bucket.BucketBottom, bucket.BucketTop)
		} else {
			require.EqualValues(t, 0, bucket.Count, "bucket %d (%s to %s) should have count 0", idx, bucket.BucketBottom, bucket.BucketTop)
		}
	}
}

// Verify that [GetLeaseAllocationHistogramForIPv4Subnet] returns the expected
// error when called with the ID of an IPv6 subnet.
func TestGetLeaseAllocationHistogramForIPv4SubnetFailsWithIPv6Subnet(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	_, subnets := addTestLeaseDaemons(t, db)

	// Act
	buckets, err := GetLeaseAllocationHistogramForIPv4Subnet(db, subnets[1].ID)

	// Assert
	v4Only := &ErrIPv4Only{}
	require.ErrorAs(t, err, &v4Only)
	require.Equal(t, 6, v4Only.Family)
	require.Equal(t, subnets[1].ID, v4Only.SubnetID)
	require.Nil(t, buckets)
}

// Validate that [GetLeaseAllocationHistogramForAllIPv4Subnets] is able to
// obtain a correct histogram for all IPv4 subnets.
func TestGetLeaseAllocationHistogramForAllIPv4Subnets(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()
	daemons, subnets := addTestLeaseDaemons(t, db)
	_ = testHelperAddMockLeases(t, db, daemons, subnets)

	// Act
	buckets, err := GetLeaseAllocationHistogramForAllIPv4Subnets(db)

	// Assert
	require.NoError(t, err)
	require.Len(t, buckets, 256)
	for idx, bucket := range buckets {
		// Only buckets 9 and 11 should have a count of 1 (one lease); all
		// others should be empty (count of 0, zero leases)
		if idx == 9 || idx == 11 {
			require.EqualValues(t, 1, bucket.Count, "bucket %d (%s to %s) should have count 1", idx, bucket.BucketBottom, bucket.BucketTop)
		} else {
			require.EqualValues(t, 0, bucket.Count, "bucket %d (%s to %s) should have count 0", idx, bucket.BucketBottom, bucket.BucketTop)
		}
	}
}

// Validate that [ErrIPv4Only] works properly as an error.
func TestNewErrIPv4OnlyWorks(t *testing.T) {
	// Act
	err := NewErrIPv4Only(67, 8)

	// Assert
	require.ErrorContains(t, err, "IPv8")
	require.ErrorContains(t, err, "Subnet ID 67")
}

// TODO: tests for:
// - subnet smaller than /24 is expanded to /24 for histogram
// - histogram bucket IPs cover the whole subnet with no gaps or overlaps
// - all subnets histogram expands to cover all of the subnets
// - subnet larger than /24 is covered by a histogram with proper bucket size
// -
