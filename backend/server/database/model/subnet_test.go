package dbmodel

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"sort"
	"testing"
	"time"

	"github.com/go-pg/pg/v10"
	"github.com/stretchr/testify/require"
	keaconfig "isc.org/stork/daemoncfg/kea"
	"isc.org/stork/datamodel/daemonname"
	dhcpmodel "isc.org/stork/datamodel/dhcp"
	dbops "isc.org/stork/server/database"
	dbtest "isc.org/stork/server/database/test"
	storkutil "isc.org/stork/util"
)

// Simple mock for utilizationStatistics for testing purposes.
type utilizationStatsMock struct {
	addressUtilization                  float64
	outOfPoolAddressUtilization         float64
	delegatedPrefixUtilization          float64
	outOfPoolDelegatedPrefixUtilization float64
	statistics                          Stats
}

func newUtilizationStatsMock(address, pd, oopAddress, oopPD float64, stats Stats) utilizationStats {
	return &utilizationStatsMock{
		addressUtilization:                  address,
		outOfPoolAddressUtilization:         oopAddress,
		delegatedPrefixUtilization:          pd,
		outOfPoolDelegatedPrefixUtilization: oopPD,
		statistics:                          stats,
	}
}

func (m *utilizationStatsMock) GetAddressUtilization() float64 {
	return m.addressUtilization
}

func (m *utilizationStatsMock) GetOutOfPoolAddressUtilization() float64 {
	return m.outOfPoolAddressUtilization
}

func (m *utilizationStatsMock) GetDelegatedPrefixUtilization() float64 {
	return m.delegatedPrefixUtilization
}

func (m *utilizationStatsMock) GetOutOfPoolDelegatedPrefixUtilization() float64 {
	return m.outOfPoolDelegatedPrefixUtilization
}

func (m *utilizationStatsMock) GetStatistics() Stats {
	return m.statistics
}

// Test that subnet with address pools is inserted into the database.
func TestAddSubnetWithAddressPools(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	daemons := addTestSubnetDaemons(t, db)

	subnet := &Subnet{
		Prefix: "192.0.2.0/24",
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: daemons[0].ID,
				AddressPools: []AddressPool{
					{
						LowerBound: "192.0.2.1",
						UpperBound: "192.0.2.10",
					},
					{
						LowerBound: "192.0.2.11",
						UpperBound: "192.0.2.20",
					},
					{
						LowerBound: "192.0.2.21",
						UpperBound: "192.0.2.30",
					},
				},
			},
		},
	}
	err := AddSubnet(db, subnet)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	err = SetLocalSubnets(db, subnet)
	require.NoError(t, err)

	// Get the subnet from the database.
	returned, err := GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.NotNil(t, returned)

	// Make sure that the pools are returned too.
	require.Equal(t, subnet.Prefix, returned.Prefix)
	require.Len(t, returned.LocalSubnets, 1)
	require.Len(t, returned.LocalSubnets[0].AddressPools, 3)
	require.Empty(t, returned.LocalSubnets[0].PrefixPools)
}

// Test that subnet with address and prefix pools is inserted into the database.
func TestAddSubnetWithPrefixPools(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	daemons := addTestSubnetDaemons(t, db)

	subnet := &Subnet{
		Prefix: "2001:db8:1::/64",
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: daemons[0].ID,
				AddressPools: []AddressPool{
					{
						LowerBound: "2001:db8:1::1",
						UpperBound: "2001:db8:1::10",
					},
					{
						LowerBound: "2001:db8:1::11",
						UpperBound: "2001:db8:1::20",
					},
					{
						LowerBound: "2001:db8:1::21",
						UpperBound: "2001:db8:1::30",
					},
				},
				PrefixPools: []PrefixPool{
					{
						Prefix:       "3001::/64",
						DelegatedLen: 80,
					},
					{
						Prefix:       "3000::/32",
						DelegatedLen: 120,
					},
					{
						Prefix:       "2001:db8:2::/64",
						DelegatedLen: 96,
					},
				},
			},
		},
	}
	err := AddSubnet(db, subnet)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	err = SetLocalSubnets(db, subnet)
	require.NoError(t, err)

	// Get the subnet from the database/
	returned, err := GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.NotNil(t, returned)
	require.NotZero(t, returned.CreatedAt)
	require.Equal(t, subnet.Prefix, returned.Prefix)
	require.Zero(t, returned.SharedNetworkID)
	require.Nil(t, returned.SharedNetwork)

	// Make sure that the address pools and prefix pools are returned.
	require.Len(t, returned.LocalSubnets, 1)
	require.Len(t, returned.LocalSubnets[0].AddressPools, 3)
	require.Len(t, returned.LocalSubnets[0].PrefixPools, 3)

	// Validate returned address pools.
	for i, p := range returned.LocalSubnets[0].AddressPools {
		require.NotZero(t, p.CreatedAt)
		require.Equal(t, subnet.LocalSubnets[0].AddressPools[i].LowerBound, p.LowerBound)
		require.Equal(t, subnet.LocalSubnets[0].AddressPools[i].UpperBound, p.UpperBound)
	}

	// Validate returned prefix pools.
	for i, p := range returned.LocalSubnets[0].PrefixPools {
		require.NotZero(t, p.CreatedAt)
		require.Equal(t, subnet.LocalSubnets[0].PrefixPools[i].Prefix, p.Prefix)
		require.Equal(t, subnet.LocalSubnets[0].PrefixPools[i].DelegatedLen, p.DelegatedLen)
	}
}

// Test getting a subnet with its shared network and daemon associations.
func TestGetSubnet(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	daemons := addTestSubnetDaemons(t, db)

	// Add a shared network.
	sharedNetwork := &SharedNetwork{
		Name:   "test",
		Family: 6,
		LocalSharedNetworks: []*LocalSharedNetwork{
			{
				DaemonID: daemons[1].ID,
			},
		},
	}
	err := AddSharedNetwork(db, sharedNetwork)
	require.NoError(t, err)
	require.NotZero(t, sharedNetwork.ID)

	err = AddLocalSharedNetworks(db, sharedNetwork)
	require.NoError(t, err)

	// Add a subnet associated with the shared network.
	subnet := &Subnet{
		Prefix:          "2001:db8:1::/64",
		SharedNetworkID: sharedNetwork.ID,
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: daemons[1].ID,
				AddressPools: []AddressPool{
					{
						LowerBound: "2001:db8:1::1",
						UpperBound: "2001:db8:1::10",
					},
				},
				PrefixPools: []PrefixPool{
					{
						Prefix:       "3001::/64",
						DelegatedLen: 80,
					},
				},
			},
		},
	}
	err = AddSubnet(db, subnet)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	err = SetLocalSubnets(db, subnet)
	require.NoError(t, err)

	returned, err := GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.NotNil(t, returned)

	// Make sure that the local subnet and the daemon have been fetched.
	require.Equal(t, subnet.Prefix, returned.Prefix)
	require.Len(t, returned.LocalSubnets, 1)
	require.NotNil(t, returned.LocalSubnets[0].Daemon)
	require.NotNil(t, returned.LocalSubnets[0].Daemon.KeaDaemon)

	// Make sure that the shared network has been fetched.
	require.NotNil(t, returned.SharedNetwork)
	require.Len(t, returned.SharedNetwork.LocalSharedNetworks, 1)
}

// Test that all subnets, all IPv4 subnets or all IPv6 subnets can be fetched.
func TestGetAllSubnets(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Add two IPv4 and two IPv6 subnets.
	subnets := []Subnet{
		{
			Prefix: "192.0.2.0/24",
		},
		{
			Prefix: "2001:db8:1::/64",
		},
		{
			Prefix: "192.0.3.0/24",
		},
		{
			Prefix: "2001:db8:2::/64",
		},
	}
	for _, s := range subnets {
		subnet := s
		err := AddSubnet(db, &subnet)
		require.NoError(t, err)
	}

	// Get all subnets regardless of the family.
	returnedSubnets, err := GetAllSubnets(db, 0)
	require.NoError(t, err)
	require.Len(t, returnedSubnets, 4)

	// They should be ordered the same as they were inserted.
	for i, s := range returnedSubnets {
		require.Equal(t, subnets[i].Prefix, s.Prefix)
	}

	// Get IPv4 subnets only. The order is preserved.
	returnedSubnets, err = GetAllSubnets(db, 4)
	require.NoError(t, err)
	require.Len(t, returnedSubnets, 2)
	require.Equal(t, subnets[0].Prefix, returnedSubnets[0].Prefix)
	require.Equal(t, subnets[2].Prefix, returnedSubnets[1].Prefix)

	// Get IPv6 subnets only. The order is preserved.
	returnedSubnets, err = GetAllSubnets(db, 6)
	require.NoError(t, err)
	require.Len(t, returnedSubnets, 2)
	require.Equal(t, subnets[1].Prefix, returnedSubnets[0].Prefix)
	require.Equal(t, subnets[3].Prefix, returnedSubnets[1].Prefix)
}

// Test that global subnets are fetched.
func TestGlobalSubnets(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Add a shared network with two subnets.
	sharedNetwork := SharedNetwork{
		Name:   "foo",
		Family: 4,
	}
	sharedNetwork.Subnets = []Subnet{
		{
			Prefix: "192.0.2.0/24",
		},
		{
			Prefix: "192.0.3.0/24",
		},
	}
	err := AddSharedNetwork(db, &sharedNetwork)
	require.NoError(t, err)

	// Add two top-level subnets.
	subnets := []Subnet{
		{
			Prefix: "192.0.4.0/24",
		},
		{
			Prefix: "192.0.5.0/24",
		},
	}
	for _, s := range subnets {
		subnet := s
		err := AddSubnet(db, &subnet)
		require.NoError(t, err)
	}

	// Get global subnets only. It should return two subnets.
	subnets, err = GetGlobalSubnets(db, 4)
	require.NoError(t, err)
	require.Len(t, subnets, 2)

	// Ensure that both subnets were returned.
	subnetMap := make(map[string]Subnet)
	for i := range subnets {
		subnetMap[subnets[i].Prefix] = subnets[i]
	}
	require.Len(t, subnetMap, 2)
	require.Contains(t, subnetMap, "192.0.4.0/24")
	require.Contains(t, subnetMap, "192.0.5.0/24")

	subnets, err = GetGlobalSubnets(db, 6)
	require.NoError(t, err)
	require.Empty(t, subnets)
}

// Test that the inserted subnet can be associated with a shared network.
func TestAddSubnetWithExistingSharedNetwork(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// First, add the shared network.
	sharedNetwork := &SharedNetwork{
		Name:   "test",
		Family: 6,
	}
	err := AddSharedNetwork(db, sharedNetwork)
	require.NoError(t, err)
	require.NotZero(t, sharedNetwork.ID)

	// Add a subnet associated with this shared network.
	subnet := &Subnet{
		Prefix:          "2001:db8:1::/64",
		SharedNetworkID: sharedNetwork.ID,
	}
	err = AddSubnet(db, subnet)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	// Get the subnet from the database and make sure that the shared
	// network is also returned.
	returnedSubnet, err := GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.NotNil(t, returnedSubnet)
	require.NotNil(t, returnedSubnet.SharedNetwork)
	require.Equal(t, returnedSubnet.SharedNetwork.ID, returnedSubnet.SharedNetworkID)
}

// Test that a daemon can be associated with the existing subnet and then
// such association can be removed.
func TestAddDeleteDaemonToSubnet(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Add daemons to the database. They must exist to make any association between
	// them and the subnet.
	daemons := addTestSubnetDaemons(t, db)
	require.Len(t, daemons, 4)

	// Same story for subnet. It must exist.
	subnet := &Subnet{
		Prefix: "192.0.2.0/24",
	}
	err := AddSubnet(db, subnet)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	// Add association of the daemon to the subnet.
	err = AddDaemonToSubnet(db, subnet, daemons[0])
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	// Make sure that this association is returned when fetching the subnet.
	returnedSubnet, err := GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.NotNil(t, returnedSubnet)
	require.Len(t, returnedSubnet.LocalSubnets, 1)
	require.EqualValues(t, 123, returnedSubnet.LocalSubnets[0].LocalSubnetID)
	require.NotNil(t, returnedSubnet.LocalSubnets[0].Daemon)

	// Also make sure that the daemon can be retrieved using the machine ID.
	require.NotZero(t, returnedSubnet.LocalSubnets[0].Daemon.MachineID)

	// Add another daemon to the same subnet.
	err = AddDaemonToSubnet(db, subnet, daemons[2])
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	// Get the subnet again and expect two daemons to be returned.
	returnedSubnet, err = GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.NotNil(t, returnedSubnet)
	require.Len(t, returnedSubnet.LocalSubnets, 2)
	require.EqualValues(t, 123, returnedSubnet.LocalSubnets[0].LocalSubnetID)
	require.NotNil(t, returnedSubnet.LocalSubnets[0].Daemon)
	require.EqualValues(t, 123, returnedSubnet.LocalSubnets[1].LocalSubnetID)
	require.NotNil(t, returnedSubnet.LocalSubnets[1].Daemon)

	// Remove the association of the first daemon with the subnet.
	ok, err := DeleteDaemonFromSubnet(db, subnet.ID, returnedSubnet.LocalSubnets[0].DaemonID)
	require.NoError(t, err)
	require.True(t, ok)

	// Check again that only one daemon is returned.
	returnedSubnet, err = GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.NotNil(t, returnedSubnet)
	require.Len(t, returnedSubnet.LocalSubnets, 1)
}

// Test that daemon's associations with multiple subnets can be removed.
func TestDeleteDaemonFromSubnets(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Add daemons to the database. They must exist to make any association between
	// them and the subnet.
	daemons := addTestSubnetDaemons(t, db)
	require.Len(t, daemons, 4)

	subnets := []Subnet{
		{
			Prefix: "192.0.2.0/24",
		},
		{
			Prefix: "192.0.3.0/24",
		},
		{
			Prefix: "192.0.4.0/24",
		},
	}
	for i := range subnets {
		err := AddSubnet(db, &subnets[i])
		require.NoError(t, err)
		require.NotZero(t, subnets[i].ID)
	}

	// Associate the first daemon with two subnets.
	err := AddDaemonToSubnet(db, &subnets[0], daemons[0])
	require.NoError(t, err)

	err = AddDaemonToSubnet(db, &subnets[1], daemons[0])
	require.NoError(t, err)

	// Associate the second daemon with another subnet.
	err = AddDaemonToSubnet(db, &subnets[2], daemons[1])
	require.NoError(t, err)

	// Remove associations of the first daemon.
	count, err := DeleteDaemonFromSubnets(db, daemons[0].ID)
	require.NoError(t, err)
	require.EqualValues(t, 2, count)

	// Ensure that the associations were removed for the first daemon.
	returned, err := GetSubnetsByDaemonID(db, daemons[0].ID)
	require.NoError(t, err)
	require.Empty(t, returned)

	// The association should still exist for the second daemon.
	returned, err = GetSubnetsByDaemonID(db, daemons[1].ID)
	require.NoError(t, err)
	require.Len(t, returned, 1)
}

// Test that subnets can be fetched by daemon ID.
func TestGetSubnetsByDaemonID(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Add daemons to the database. They must exist to make any association between
	// them and the subnet.
	daemons := addTestSubnetDaemons(t, db)
	require.Len(t, daemons, 4)

	// Add several subnets matching configuration of the daemons we have added.
	subnets := []Subnet{
		{
			Prefix: "192.0.2.0/24",
		},
		{
			Prefix: "192.0.3.0/24",
		},
		{
			Prefix: "10.0.0.0/8",
		},
	}
	for i := range subnets {
		err := AddSubnet(db, &subnets[i])
		require.NoError(t, err)
		require.NotZero(t, subnets[i].ID)

		// Add association of the daemons to the subnets.
		if i < 2 {
			// First two subnets associated with the first daemon.
			err = AddDaemonToSubnet(db, &subnets[i], daemons[0])
		} else {
			// Last subnet is only associated with the second daemon.
			err = AddDaemonToSubnet(db, &subnets[i], daemons[2])
		}
		require.NoError(t, err)
		require.NotZero(t, subnets[i].ID)
	}

	// Get all IPv4 subnets for the first daemon.
	returnedSubnets, err := GetSubnetsByDaemonID(db, daemons[0].ID)
	require.NoError(t, err)
	require.Len(t, returnedSubnets, 2)

	require.Len(t, returnedSubnets[0].LocalSubnets, 1)
	require.EqualValues(t, 123, returnedSubnets[0].LocalSubnets[0].LocalSubnetID)
	require.EqualValues(t, daemons[0].ID, returnedSubnets[0].LocalSubnets[0].DaemonID)

	require.Len(t, returnedSubnets[1].LocalSubnets, 1)
	require.EqualValues(t, 234, returnedSubnets[1].LocalSubnets[0].LocalSubnetID)
	require.EqualValues(t, daemons[0].ID, returnedSubnets[1].LocalSubnets[0].DaemonID)

	// Get all IPv4 subnets for the second daemon.
	returnedSubnets, err = GetSubnetsByDaemonID(db, daemons[2].ID)
	require.NoError(t, err)
	require.Len(t, returnedSubnets, 1)

	require.Len(t, returnedSubnets[0].LocalSubnets, 1)
	require.EqualValues(t, 345, returnedSubnets[0].LocalSubnets[0].LocalSubnetID)
	require.EqualValues(t, daemons[2].ID, returnedSubnets[0].LocalSubnets[0].DaemonID)
}

// Add a subnet to the database and link it to a daemon. Assert that both of
// those steps worked.
func testHelperLinkSubnetAndDaemon(t *testing.T, db dbops.DBI, subnet *Subnet, daemon *Daemon) {
	err := AddSubnet(db, subnet)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)
	err = AddDaemonToSubnet(db, subnet, daemon)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)
}

// Verify that GetSubnetIDByDaemonIDAndKeaLocalID gets the Stork subnet ID for
// a local subnet ID that exists in the DB, and returns nil and no error when
// the local subnet ID doesn't exist in the DB.
func TestGetSubnetIDByDaemonIDAndKeaLocalID(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Add daemons to the database. They must exist to make any association between
	// them and the subnet.
	daemons := addTestSubnetDaemons(t, db)
	require.Len(t, daemons, 4)

	// Add two subnets matching configuration of the daemons we have added.
	subnets := []Subnet{
		{Prefix: "192.0.2.0/24"},
		{Prefix: "10.0.0.0/8"},
	}
	testHelperLinkSubnetAndDaemon(t, db, &subnets[0], daemons[0])
	testHelperLinkSubnetAndDaemon(t, db, &subnets[1], daemons[2])

	// Look up the first subnet (which has a local ID).
	workingSubnet, err := GetSubnetIDByDaemonIDAndLocalID(db, daemons[0].ID, 123)
	// Look up a subnet by local ID which doesn't correspond to anything.
	missingSubnet, err2 := GetSubnetIDByDaemonIDAndLocalID(db, daemons[1].ID, 67)

	// Assert
	require.NoError(t, err)
	require.NoError(t, err2)

	require.NotNil(t, workingSubnet)
	require.EqualValues(t, subnets[0].ID, *workingSubnet)

	require.Nil(t, missingSubnet)
}

// This test verifies that subnets can be filtered by search text.
// In particular, it verifies that matching with address pools works
// as expected and that duplicates are eliminated from the result
// set when the text matches multiple pools in the same subnet.
func TestGetSubnetsByPage(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	daemons := addTestSubnetDaemons(t, db)

	// Add a shared network.
	sharedNetwork := &SharedNetwork{
		Name:   "test",
		Family: 4,
		LocalSharedNetworks: []*LocalSharedNetwork{
			{
				DaemonID: daemons[0].ID,
			},
		},
	}
	err := AddSharedNetwork(db, sharedNetwork)
	require.NoError(t, err)
	require.NotZero(t, sharedNetwork.ID)

	err = AddLocalSharedNetworks(db, sharedNetwork)
	require.NoError(t, err)

	// Add two subnets with multiple address pools.
	subnets := []Subnet{
		{
			Prefix:          "192.0.2.0/24",
			SharedNetworkID: sharedNetwork.ID,
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID: daemons[0].ID,
					AddressPools: []AddressPool{
						{
							LowerBound: "192.0.2.1",
							UpperBound: "192.0.2.10",
						},
						{
							LowerBound: "192.0.2.11",
							UpperBound: "192.0.2.20",
						},
						{
							LowerBound: "192.0.2.21",
							UpperBound: "192.0.2.30",
						},
					},
					UserContext: map[string]interface{}{
						"subnet-name": "subnet-name",
					},
				},
			},
		},
		{
			Prefix: "192.0.3.0/24",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID: daemons[0].ID,
					AddressPools: []AddressPool{
						{
							LowerBound: "192.0.3.1",
							UpperBound: "192.0.3.10",
						},
						{
							LowerBound: "192.0.3.11",
							UpperBound: "192.0.3.20",
						},
					},
					UserContext: map[string]interface{}{
						"subnet-name": "foo",
					},
				},
				{
					DaemonID: daemons[1].ID,
					UserContext: map[string]interface{}{
						"subnet-name": "bar",
					},
				},
			},
		},
		{
			Prefix: "192.0.4.0/24",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID: daemons[0].ID,
				},
			},
		},
	}
	for i := range subnets {
		err := AddSubnet(db, &subnets[i])
		require.NoError(t, err)
		require.NotZero(t, subnets[i].ID)

		err = SetLocalSubnets(db, &subnets[i])
		require.NoError(t, err)
	}

	// This should match two subnets.
	filters := &SubnetsByPageFilters{
		Text:   newPtr("192.0"),
		Family: newPtr(int64(4)),
	}

	returned, count, err := GetSubnetsByPage(db, 0, 10, filters, "prefix", SortDirAsc)
	require.NoError(t, err)
	require.EqualValues(t, 3, count)
	require.Len(t, returned, 3)
	// The subnets are returned in ascending prefix order.
	require.Equal(t, "192.0.2.0/24", returned[0].Prefix)
	require.Equal(t, "192.0.3.0/24", returned[1].Prefix)
	require.Equal(t, "192.0.4.0/24", returned[2].Prefix)

	for _, s := range returned {
		for _, ls := range s.LocalSubnets {
			require.NotNil(t, ls.Daemon)
			require.NotNil(t, ls.Daemon.Machine)
			// It must be nil to limit memory usage.
			require.Nil(t, ls.Daemon.KeaDaemon)
		}
	}

	require.Nil(t, returned[1].SharedNetwork)
	require.NotNil(t, returned[0].SharedNetwork)
	// The related shared networks are not presented on the subnet list.
	require.Empty(t, returned[0].SharedNetwork.LocalSharedNetworks)

	// This should match multiple pools in the first subnet. However,
	// only one record should be returned.
	filters.Text = newPtr("192.0.2.1")
	returned, count, err = GetSubnetsByPage(db, 0, 10, filters, "prefix", SortDirDesc)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	require.Len(t, returned, 1)
	require.Equal(t, "192.0.2.0/24", returned[0].Prefix)

	require.NotNil(t, returned[0].SharedNetwork)
	// The related shared networks are not presented on the subnet list.
	require.Empty(t, returned[0].SharedNetwork.LocalSharedNetworks)

	require.Len(t, returned[0].LocalSubnets, 1)
	require.NotNil(t, returned[0].LocalSubnets[0].Daemon)
	// It must be nil to limit memory usage.
	require.Nil(t, returned[0].LocalSubnets[0].Daemon.KeaDaemon)

	// This should match one subnet.
	filters.Text = newPtr("net-name")
	returned, count, err = GetSubnetsByPage(db, 0, 10, filters, "", SortDirDesc)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	require.Len(t, returned, 1)
	require.Equal(t, "192.0.2.0/24", returned[0].Prefix)

	// This should have no match.
	filters.Text = newPtr("192.0.5.0")
	returned, count, err = GetSubnetsByPage(db, 0, 10, filters, "id", SortDirAsc)
	require.NoError(t, err)
	require.Zero(t, count)
	require.Empty(t, returned)

	filters.Text = newPtr("subnet-name-suffix")
	returned, count, err = GetSubnetsByPage(db, 0, 10, filters, "", SortDirAny)
	require.NoError(t, err)
	require.Zero(t, count)
	require.Empty(t, returned)

	// This should match one subnet.
	filters.Text = newPtr("foo")
	returned, count, err = GetSubnetsByPage(db, 0, 10, filters, "", SortDirAny)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	require.Len(t, returned, 1)
	require.Equal(t, "192.0.3.0/24", returned[0].Prefix)

	filters.Text = newPtr("bar")
	returned, count, err = GetSubnetsByPage(db, 0, 10, filters, "", SortDirAny)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	require.Len(t, returned, 1)
	require.Equal(t, "192.0.3.0/24", returned[0].Prefix)
}

// This test verifies that subnets sorting works as expected in GetSubnetsByPage.
func TestGetSubnetsByPageSorting(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	daemons := addTestSubnetDaemons(t, db)

	// Add a shared network.
	sharedNetwork := &SharedNetwork{
		Name:   "test",
		Family: 4,
		LocalSharedNetworks: []*LocalSharedNetwork{
			{
				DaemonID: daemons[0].ID,
			},
		},
	}
	err := AddSharedNetwork(db, sharedNetwork)
	require.NoError(t, err)
	require.NotZero(t, sharedNetwork.ID)

	err = AddLocalSharedNetworks(db, sharedNetwork)
	require.NoError(t, err)

	// Add two subnets with multiple address pools.
	subnets := []Subnet{
		{
			Prefix:          "192.0.2.0/24",
			SharedNetworkID: sharedNetwork.ID,
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID: daemons[0].ID,
					AddressPools: []AddressPool{
						{
							LowerBound: "192.0.2.1",
							UpperBound: "192.0.2.10",
						},
						{
							LowerBound: "192.0.2.11",
							UpperBound: "192.0.2.20",
						},
						{
							LowerBound: "192.0.2.21",
							UpperBound: "192.0.2.30",
						},
					},
					UserContext: map[string]interface{}{
						"subnet-name": "subnet-name",
					},
					LocalSubnetID: 9,
				},
			},
			Stats: Stats{
				StatNameTotalAddresses:    20,
				StatNameAssignedAddresses: 5,
			},
			AddrUtilization: Utilization(0.25),
		},
		{
			Prefix: "192.0.3.0/24",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID: daemons[0].ID,
					AddressPools: []AddressPool{
						{
							LowerBound: "192.0.3.1",
							UpperBound: "192.0.3.10",
						},
						{
							LowerBound: "192.0.3.11",
							UpperBound: "192.0.3.20",
						},
					},
					UserContext: map[string]interface{}{
						"subnet-name": "foo",
					},
					LocalSubnetID: 10,
				},
				{
					DaemonID: daemons[1].ID,
					UserContext: map[string]interface{}{
						"subnet-name": "bar",
					},
				},
			},
			Stats: Stats{
				StatNameTotalAddresses:    8,
				StatNameAssignedAddresses: 4,
			},
			AddrUtilization: Utilization(0.5),
		},
		{
			Prefix: "192.0.4.0/24",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID: daemons[0].ID,
				},
			},
		},
		{
			Prefix: "2001:db8::/32",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID: daemons[1].ID,
					AddressPools: []AddressPool{{
						LowerBound: "2001:db8::1",
						UpperBound: "2001:db8::16",
					}},
					PrefixPools: []PrefixPool{{
						Prefix:       "2001:db8:1::/64",
						DelegatedLen: 80,
					}},
				},
			},
			Stats: Stats{
				StatNameTotalAddresses:    16,
				StatNameAssignedAddresses: 2,
				StatNameTotalPDs:          65536,
				StatNameAssignedPDs:       6553,
			},
			AddrUtilization: Utilization(0.125),
			PdUtilization:   Utilization(0.1),
		},
		{
			Prefix: "2002:db8::/32",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID: daemons[1].ID,
					AddressPools: []AddressPool{{
						LowerBound: "2002:db8::1",
						UpperBound: "2002:db8::32",
					}},
					PrefixPools: []PrefixPool{{
						Prefix:       "2002:db8:1::/80",
						DelegatedLen: 80,
					}},
				},
			},
			Stats: Stats{
				StatNameTotalAddresses:    32,
				StatNameAssignedAddresses: 24,
				StatNameTotalPDs:          1,
				StatNameAssignedPDs:       1,
			},
			AddrUtilization: Utilization(0.75),
			PdUtilization:   Utilization(1.0),
		},
	}
	for i := range subnets {
		err := AddSubnet(db, &subnets[i])
		require.NoError(t, err)
		require.NotZero(t, subnets[i].ID)

		err = SetLocalSubnets(db, &subnets[i])
		require.NoError(t, err)
	}

	t.Run("sort by prefix", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "prefix", SortDirAsc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Greater(t, returnedSubnets[1].Prefix, returnedSubnets[0].Prefix)
		require.Contains(t, returnedSubnets[4].Prefix, ":")
	})

	t.Run("sort by prefix descending", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "prefix", SortDirDesc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Greater(t, returnedSubnets[0].Prefix, returnedSubnets[1].Prefix)
		require.Contains(t, returnedSubnets[0].Prefix, ":")
	})

	t.Run("sort by shared network name", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "shared_network", SortDirAsc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Nil(t, returnedSubnets[2].SharedNetwork)
		require.EqualValues(t, "test", returnedSubnets[4].SharedNetwork.Name)
		require.Nil(t, returnedSubnets[1].SharedNetwork)
	})

	t.Run("sort by shared network name descending", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "shared_network", SortDirDesc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.EqualValues(t, "test", returnedSubnets[0].SharedNetwork.Name)
		require.Nil(t, returnedSubnets[1].SharedNetwork)
	})

	t.Run("sort by addr utilization", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "addr_utilization", SortDirAsc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Greater(t, returnedSubnets[1].AddrUtilization, returnedSubnets[0].AddrUtilization)
	})

	t.Run("sort by addr utilization descending", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "addr_utilization", SortDirDesc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Less(t, returnedSubnets[1].AddrUtilization, returnedSubnets[0].AddrUtilization)
	})

	t.Run("sort by total addresses", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "total_addresses", SortDirAsc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Greater(t, returnedSubnets[2].Stats[StatNameTotalAddresses], returnedSubnets[1].Stats[StatNameTotalAddresses])
	})

	t.Run("sort by total addresses descending", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "total_addresses", SortDirDesc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Greater(t, returnedSubnets[0].Stats[StatNameTotalAddresses], returnedSubnets[1].Stats[StatNameTotalAddresses])
	})

	t.Run("sort by assigned addresses", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "assigned_addresses", SortDirAsc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Greater(t, returnedSubnets[2].Stats[StatNameAssignedAddresses], returnedSubnets[1].Stats[StatNameAssignedAddresses])
	})

	t.Run("sort by assigned addresses descending", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "assigned_addresses", SortDirDesc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Greater(t, returnedSubnets[0].Stats[StatNameAssignedAddresses], returnedSubnets[1].Stats[StatNameAssignedAddresses])
	})

	t.Run("sort by total PDs", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "total_pds", SortDirAsc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Nil(t, returnedSubnets[0].Stats[StatNameTotalPDs])
		require.Nil(t, returnedSubnets[2].Stats[StatNameTotalPDs])
	})

	t.Run("sort by assigned PDs", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "assigned_pds", SortDirAsc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Nil(t, returnedSubnets[0].Stats[StatNameAssignedPDs])
		require.Nil(t, returnedSubnets[2].Stats[StatNameAssignedPDs])
		require.Less(t, returnedSubnets[3].Stats[StatNameAssignedPDs], returnedSubnets[4].Stats[StatNameAssignedPDs])
	})

	t.Run("sort by assigned PDs descending", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "assigned_pds", SortDirDesc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Nil(t, returnedSubnets[4].Stats[StatNameAssignedPDs])
		require.Nil(t, returnedSubnets[3].Stats[StatNameAssignedPDs])
		require.Greater(t, returnedSubnets[0].Stats[StatNameAssignedPDs], returnedSubnets[1].Stats[StatNameAssignedPDs])
	})

	t.Run("sort by PD utilization", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "pd_utilization", SortDirAsc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Zero(t, returnedSubnets[0].PdUtilization)
		require.Zero(t, returnedSubnets[1].PdUtilization)
		require.Less(t, returnedSubnets[3].PdUtilization, returnedSubnets[4].PdUtilization)
	})

	t.Run("sort by PD utilization descending", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "pd_utilization", SortDirDesc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Greater(t, returnedSubnets[0].PdUtilization, returnedSubnets[1].PdUtilization)
		require.Zero(t, returnedSubnets[4].PdUtilization)
	})

	t.Run("sort by subnet name", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "name", SortDirAsc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Nil(t, returnedSubnets[1].LocalSubnets[0].UserContext["subnet-name"])
		require.Nil(t, returnedSubnets[2].LocalSubnets[0].UserContext["subnet-name"])
		require.Less(t, returnedSubnets[3].LocalSubnets[0].UserContext["subnet-name"], returnedSubnets[4].LocalSubnets[0].UserContext["subnet-name"])
	})

	t.Run("sort by subnet name descending", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "name", SortDirDesc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Greater(t, returnedSubnets[0].LocalSubnets[0].UserContext["subnet-name"], returnedSubnets[1].LocalSubnets[0].UserContext["subnet-name"])
		require.Nil(t, returnedSubnets[4].LocalSubnets[0].UserContext["subnet-name"])
	})

	t.Run("sort by kea subnet id", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "kea_subnet_id", SortDirAsc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Less(t, returnedSubnets[3].LocalSubnets[0].LocalSubnetID, returnedSubnets[4].LocalSubnets[0].LocalSubnetID)
	})

	t.Run("sort by kea subnet id descending", func(t *testing.T) {
		returnedSubnets, total, err := GetSubnetsByPage(db, 0, 10, nil, "kea_subnet_id", SortDirDesc)
		require.NoError(t, err)
		require.EqualValues(t, 5, total)
		require.Len(t, returnedSubnets, 5)
		require.Greater(t, returnedSubnets[0].LocalSubnets[0].LocalSubnetID, returnedSubnets[1].LocalSubnets[0].LocalSubnetID)
	})
}

// Test that the subnet can be fetched by local ID and daemon ID.
func TestGetDaemonLocalSubnets(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// prepare daemons
	daemons := addTestSubnetDaemons(t, db)
	require.Len(t, daemons, 4)

	// prepare a subnet
	subnet := &Subnet{
		Prefix: "192.0.2.0/24",
	}
	err := AddSubnet(db, subnet)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	// add association of the daemon to the subnet - this will create LocalSubnet
	err = AddDaemonToSubnet(db, subnet, daemons[0])
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	// check fetching LocalSubnets for given daemon
	subnets, err := GetDaemonLocalSubnets(db, daemons[0].ID)
	require.NoError(t, err)
	require.Len(t, subnets, 1)
	require.EqualValues(t, 123, subnets[0].LocalSubnetID)
	require.NotNil(t, subnets[0].Subnet)
	require.Equal(t, subnet.ID, subnets[0].Subnet.ID)
}

// Test that subnet prefixes are fetched correctly.
func TestGetSubnetPrefixes(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Add daemons to the database. They must exist to make any association between
	// them and the subnet.
	daemons := addTestSubnetDaemons(t, db)
	require.Len(t, daemons, 4)

	// Add several subnets matching configuration of the daemons we have added.
	subnets := []Subnet{
		{
			Prefix: "192.0.2.0/24",
		},
		{
			Prefix: "192.0.3.0/24",
		},
		{
			Prefix: "10.0.0.0/8",
		},
	}
	for i := range subnets {
		err := AddSubnet(db, &subnets[i])
		require.NoError(t, err)
		require.NotZero(t, subnets[i].ID)
	}

	// Get the subnet prefixes.
	prefixes, err := GetSubnetPrefixes(db)
	require.NoError(t, err)
	require.Len(t, prefixes, 3)
	require.Contains(t, prefixes, "192.0.2.0/24")
	require.Contains(t, prefixes, "192.0.3.0/24")
	require.Contains(t, prefixes, "10.0.0.0/8")
}

// Test that no error is returned when fetching subnet prefixes and
// when there are no subnets.
func TestGetSubnetPrefixesForNoSubnets(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	prefixes, err := GetSubnetPrefixes(db)
	require.NoError(t, err)
	require.Empty(t, prefixes)
}

// Check updating stats in LocalSubnet.
func TestUpdateStats(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// prepare daemons
	daemons := addTestSubnetDaemons(t, db)
	require.Len(t, daemons, 4)

	// prepare a subnet
	subnet := &Subnet{
		Prefix: "192.0.2.0/24",
	}
	err := AddSubnet(db, subnet)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	// add association of the daemon to the subnet - this will create LocalSubnet
	err = AddDaemonToSubnet(db, subnet, daemons[0])
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	// check updating stats
	returnedSubnet, err := GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.Len(t, returnedSubnet.LocalSubnets, 1)

	lsn := returnedSubnet.LocalSubnets[0]
	stats := Stats{}
	stats.SetBigCounter("hakuna-matata", storkutil.NewBigCounterFromInt64(123))
	err = lsn.UpdateStats(db, stats)
	require.NoError(t, err)

	// check stored stats
	localSubnets := []*LocalSubnet{}
	err = db.Model(&localSubnets).Select()
	require.NoError(t, err)
	require.Len(t, localSubnets, 1)
	lsn = localSubnets[0]
	require.NotZero(t, lsn.StatsCollectedAt)
	require.NotNil(t, lsn.Stats)
	require.Contains(t, lsn.Stats, "hakuna-matata")
	require.EqualValues(t, 123, lsn.Stats["hakuna-matata"])
}

// Test that global shared networks and subnet instances are committed
// to the database and associated with the given daemon. This test is very
// simple. More exhaustive tests are implemented in backend/daemons.
func TestCommitNetworksIntoDB(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Add the machine.
	m := &Machine{
		ID:        0,
		Address:   "localhost",
		AgentPort: 8080,
	}
	err := AddMachine(db, m)
	require.NoError(t, err)

	// Creates new daemon. Its configuration doesn't matter in this test.
	daemon1 := NewDaemon(m, daemonname.DHCPv4, true, []*AccessPoint{{
		Type:    AccessPointControl,
		Address: "localhost",
		Port:    8000,
	}})
	daemon2 := NewDaemon(m, daemonname.DHCPv4, true, []*AccessPoint{{
		Type:    AccessPointControl,
		Address: "localhost",
		Port:    8000,
	}})
	// Add the daemons to the database.
	err = AddDaemon(db, daemon1)
	require.NoError(t, err)
	err = AddDaemon(db, daemon2)
	require.NoError(t, err)

	// Create a shared network and subnet.
	networks := []SharedNetwork{
		{
			Name:   "foo",
			Family: 4,
			Subnets: []Subnet{
				{
					Prefix: "192.0.2.0/24",
					Hosts: []Host{
						{
							HostIdentifiers: []HostIdentifier{
								{
									Type:  "hw-address",
									Value: []byte{1, 2, 3, 4, 5, 6},
								},
							},
							LocalHosts: []LocalHost{
								{
									DaemonID:   daemon1.ID,
									DataSource: HostDataSourceConfig,
									IPReservations: []IPReservation{
										{
											Address: "192.0.2.123/32",
										},
									},
								},
							},
						},
					},
					LocalSubnets: []*LocalSubnet{
						{
							DaemonID:      daemon1.ID,
							LocalSubnetID: 13,
							UserContext: map[string]any{
								"subnet-name": "foo",
							},
						},
					},
				},
			},
			LocalSharedNetworks: []*LocalSharedNetwork{
				{
					DaemonID: daemon1.ID,
					DHCPOptionSet: DHCPOptionSet{
						Hash: "xyz",
					},
				},
			},
		},
	}
	subnets := []Subnet{
		{
			Prefix: "192.0.3.0/24",
			Hosts: []Host{
				{
					HostIdentifiers: []HostIdentifier{
						{
							Type:  "hw-address",
							Value: []byte{1, 2, 3, 4, 5, 6},
						},
					},
					LocalHosts: []LocalHost{
						{
							DaemonID:   daemon1.ID,
							DataSource: HostDataSourceConfig,
							IPReservations: []IPReservation{
								{
									Address: "192.0.3.123/32",
								},
							},
						},
					},
				},
			},
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID: daemon1.ID,
					SubnetID: 14,
				},
				{
					DaemonID: daemon2.ID,
					SubnetID: 14,
				},
			},
		},
	}
	// Attempt to create the global shared network and subnet.
	addedSubnets, err := CommitNetworksIntoDB(db, networks, subnets)
	require.NoError(t, err)
	require.Len(t, addedSubnets, 1)

	// There should be two subnets in the database now.
	returnedSubnets, err := GetAllSubnets(db, 0)
	require.NoError(t, err)
	require.Len(t, returnedSubnets, 2)

	require.Len(t, returnedSubnets[0].LocalSubnets, 1)
	require.Equal(t, "192.0.2.0/24", returnedSubnets[0].Prefix)
	require.NotNil(t, returnedSubnets[0].LocalSubnets[0].UserContext)

	require.Len(t, returnedSubnets[1].LocalSubnets, 2)
	require.Equal(t, "192.0.3.0/24", returnedSubnets[1].Prefix)
	require.Nil(t, returnedSubnets[1].LocalSubnets[0].UserContext)

	// There should be one shared network.
	returnedNetworks, err := GetAllSharedNetworks(db, 4)
	require.NoError(t, err)
	require.Len(t, returnedNetworks, 1)
	require.Len(t, returnedNetworks[0].LocalSharedNetworks, 1)

	returnedHosts, err := GetHostsBySubnetID(db, returnedSubnets[0].ID)
	require.NoError(t, err)
	require.Len(t, returnedHosts, 1)
	require.Len(t, returnedHosts[0].LocalHosts, 1)
	require.EqualValues(t, daemon1.ID, returnedHosts[0].LocalHosts[0].DaemonID)

	returnedHosts, err = GetHostsBySubnetID(db, returnedSubnets[1].ID)
	require.NoError(t, err)
	require.Len(t, returnedHosts, 1)
	require.Len(t, returnedHosts[0].LocalHosts, 1)
	require.EqualValues(t, daemon1.ID, returnedHosts[0].LocalHosts[0].DaemonID)

	// Make sure we can commit the networks again without an error.
	addedSubnets, err = CommitNetworksIntoDB(db, networks, subnets)
	require.NoError(t, err)
	require.Len(t, addedSubnets, 0)
}

// Check if getting subnet family works.
func TestGetSubnetFamily(t *testing.T) {
	// create v4 subnet and check its family
	s4 := &Subnet{Prefix: "192.168.0.0/24"}
	require.EqualValues(t, 4, s4.GetFamily())

	// create v6 subnet and check its family
	s6 := &Subnet{Prefix: "2001:db8:1::0/24"}
	require.EqualValues(t, 6, s6.GetFamily())
}

// Check that [GetSubnetAddressFamily] can get just the address family for a
// subnet by ID.
func TestGetSubnetAddressFamily(t *testing.T) {
	testCases := []struct {
		Description string
		Prefix      string
		Expected    int
	}{
		{
			Description: "IPv4",
			Prefix:      "192.0.2.0/24",
			Expected:    4,
		},
		{
			Description: "IPv6",
			Prefix:      "2001:db8:0:67::0/64",
			Expected:    6,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.Description, func(t *testing.T) {
			// Arrange
			db, _, teardown := dbtest.SetupDatabaseTestCase(t)
			defer teardown()

			daemons := addTestSubnetDaemons(t, db)
			require.Len(t, daemons, 4)

			subnet := &Subnet{
				Prefix: tc.Prefix,
			}
			err := AddSubnet(db, subnet)
			require.NoError(t, err)
			require.NotZero(t, subnet.ID)

			// Act
			family, err := GetSubnetAddressFamily(db, subnet.ID)

			// Assert
			require.NoError(t, err)
			require.Equal(t, tc.Expected, family)
		})
	}
}

// Check getting subnets with local subnets.
func TestGetSubnetsWithLocalSubnets(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// prepare daemons
	daemons := addTestSubnetDaemons(t, db)
	require.Len(t, daemons, 4)

	// prepare a subnet
	subnet := &Subnet{
		Prefix: "192.0.2.0/24",
	}
	err := AddSubnet(db, subnet)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	// add association of the daemon to the subnet - this will create LocalSubnet
	err = AddDaemonToSubnet(db, subnet, daemons[0])
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	// get subnet with its local subnet
	subnets, err := GetSubnetsWithLocalSubnets(db)
	require.NoError(t, err)
	require.Len(t, subnets, 1)
	require.EqualValues(t, "192.0.2.0/24", subnets[0].Prefix)
	require.Len(t, subnets[0].LocalSubnets, 1)
	require.EqualValues(t, 123, subnets[0].LocalSubnets[0].LocalSubnetID)
}

// Check updating utilization in subnet.
func TestUpdateUtilization(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// prepare a subnet
	subnet := &Subnet{
		Prefix: "192.0.2.0/24",
	}
	err := AddSubnet(db, subnet)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	// get subnet and check if utilization is 0
	returnedSubnet, err := GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.NotNil(t, returnedSubnet)
	require.Nil(t, returnedSubnet.Stats)
	require.Zero(t, returnedSubnet.StatsCollectedAt)

	// update utilization in subnet
	returnedSubnet.UpdateStatistics(db, newUtilizationStatsMock(0.01, 0.02, 0.5, 0.25, Stats{
		StatNameAssignedNAs:          uint64(1),
		StatNameAssignedOutOfPoolNAs: uint64(2),
		StatNameTotalNAs:             uint64(100),
		StatNameTotalOutOfPoolNAs:    uint64(4),
		StatNameAssignedPDs:          uint64(4),
		StatNameAssignedOutOfPoolPDs: uint64(3),
		StatNameTotalPDs:             uint64(200),
		StatNameTotalOutOfPoolPDs:    uint64(12),
	}))

	// check if utilization was stored in db
	returnedSubnet2, err := GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.NotNil(t, returnedSubnet2)
	require.EqualValues(t, 0.01, returnedSubnet2.AddrUtilization)
	require.EqualValues(t, 0.02, returnedSubnet2.PdUtilization)
	require.Equal(t, Utilization(0.5), returnedSubnet2.OutOfPoolAddrUtilization)
	require.Equal(t, Utilization(0.25), returnedSubnet2.OutOfPoolPdUtilization)
	require.EqualValues(t, 1, returnedSubnet2.Stats[StatNameAssignedNAs])
	require.EqualValues(t, 4, returnedSubnet2.Stats[StatNameAssignedPDs])
	require.InDelta(t, time.Now().UTC().Unix(), returnedSubnet2.StatsCollectedAt.Unix(), 10.0)
}

// Test deleting subnets not assigned to any daemons.
func TestDeleteOrphanedSubnets(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Add daemons used in the test.
	daemons := addTestSubnetDaemons(t, db)
	require.Len(t, daemons, 4)

	// Add three subnets.
	subnets := []Subnet{
		{
			Prefix: "192.0.2.0/24",
		},
		{
			Prefix: "192.0.3.0/24",
		},
		{
			Prefix: "192.0.4.0/24",
		},
	}
	for i := range subnets {
		err := AddSubnet(db, &subnets[i])
		require.NoError(t, err)
		require.NotZero(t, subnets[i].ID)
	}

	// Associate one of the subnets with one of the daemons. The
	// other two subnets are orphaned.
	err := AddDaemonToSubnet(db, &subnets[0], daemons[0])
	require.NoError(t, err)

	// Delete subnets not assigned to any daemons.
	count, err := DeleteOrphanedSubnets(db)
	require.NoError(t, err)
	require.EqualValues(t, 2, count)

	// Ensure that the non-orphaned subnet hasn't been deleted.
	returned, err := GetSubnet(db, subnets[0].ID)
	require.NoError(t, err)
	require.NotNil(t, returned)

	// Ensure that the orphaned subnets have been deleted.
	returned, err = GetSubnet(db, subnets[1].ID)
	require.NoError(t, err)
	require.Nil(t, returned)

	returned, err = GetSubnet(db, subnets[2].ID)
	require.NoError(t, err)
	require.Nil(t, returned)

	// Deleting orphaned subnets again should affect no subnets.
	count, err = DeleteOrphanedSubnets(db)
	require.NoError(t, err)
	require.Zero(t, count)
}

// Test deleting subnets belonging to a shared network not assigned to any daemons.
func TestDeleteOrphanedSharedNetworkSubnets(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Add daemons used in the test.
	daemons := addTestSubnetDaemons(t, db)
	require.Len(t, daemons, 4)

	// Add a shared network with three subnets.
	network := &SharedNetwork{
		Name:   "foo",
		Family: 4,
		Subnets: []Subnet{
			{
				Prefix: "192.0.2.0/24",
			},
			{
				Prefix: "192.0.3.0/24",
			},
			{
				Prefix: "192.0.4.0/24",
			},
		},
	}
	err := AddSharedNetwork(db, network)
	require.NoError(t, err)

	// Associate one of the subnets with one of the daemons. The
	// other two subnets are orphaned.
	err = AddDaemonToSubnet(db, &network.Subnets[0], daemons[0])
	require.NoError(t, err)

	// Delete subnets not assigned to any daemons.
	count, err := DeleteOrphanedSubnets(db)
	require.NoError(t, err)
	require.EqualValues(t, 2, count)

	// Ensure that the non-orphaned subnet hasn't been deleted.
	returned, err := GetSubnet(db, network.Subnets[0].ID)
	require.NoError(t, err)
	require.NotNil(t, returned)

	// Ensure that the orphaned subnets have been deleted.
	returned, err = GetSubnet(db, network.Subnets[1].ID)
	require.NoError(t, err)
	require.Nil(t, returned)

	returned, err = GetSubnet(db, network.Subnets[2].ID)
	require.NoError(t, err)
	require.Nil(t, returned)

	// Delete the sole daemon from the subnet.
	count, err = DeleteDaemonFromSubnets(db, daemons[0].ID)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)

	// Delete orphaned subnet. It should leave our shared network empty.
	count, err = DeleteOrphanedSubnets(db)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)

	// Make sure the shared network still exists.
	network, err = GetSharedNetwork(db, network.ID)
	require.NoError(t, err)
	require.NotNil(t, network)
	require.Empty(t, network.Subnets)

	// Deleting empty shared networks should remove our network.
	count, err = DeleteEmptySharedNetworks(db)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
}

// Test that big numbers are serialized as string to avoid losing the precision.
func TestSerializeLocalSubnetWithLargeNumbersInStatisticsToJSON(t *testing.T) {
	// Arrange
	localSubnet := &LocalSubnet{
		Stats: Stats{
			"maxInt64":             int64(math.MaxInt64),
			"minInt64":             int64(math.MinInt64),
			"maxUint64":            uint64(math.MaxUint64),
			"minUint64":            uint64(0),
			"untyped":              42,
			"int16":                int16(16),
			"int32":                int32(32),
			"bigIntInUint64Bounds": big.NewInt(42),
			"bigIntInInt64Bounds":  big.NewInt(-42),
			"bigIntAboveUint64Bounds": big.NewInt(0).Add(
				big.NewInt(0).SetUint64(math.MaxUint64),
				big.NewInt(0).SetUint64(math.MaxUint64),
			),
			"bigIntBelowInt64Bounds": big.NewInt(0).Add(
				big.NewInt(math.MinInt64), big.NewInt(math.MinInt64),
			),
		},
	}

	var deserialized LocalSubnet

	// Act
	serialized, toJSONErr := json.Marshal(localSubnet)
	fromJSONErr := json.Unmarshal(serialized, &deserialized)

	// Assert
	require.NoError(t, toJSONErr)
	require.NoError(t, fromJSONErr)

	// Deserializer loses the original types (!)
	require.Equal(t, uint64(math.MaxInt64), deserialized.Stats["maxInt64"])
	require.Equal(t, int64(math.MinInt64), deserialized.Stats["minInt64"])
	require.Equal(t, uint64(math.MaxUint64), deserialized.Stats["maxUint64"])
	require.Equal(t, uint64(0), deserialized.Stats["minUint64"])

	require.Equal(t, float64(42), deserialized.Stats["untyped"])
	require.Equal(t, float64(16), deserialized.Stats["int16"])
	require.Equal(t, float64(32), deserialized.Stats["int32"])

	require.Equal(t, uint64(42), deserialized.Stats["bigIntInUint64Bounds"])
	require.Equal(t, int64(-42), deserialized.Stats["bigIntInInt64Bounds"])
	require.Equal(t, big.NewInt(0).Add(
		big.NewInt(0).SetUint64(math.MaxUint64),
		big.NewInt(0).SetUint64(math.MaxUint64),
	), deserialized.Stats["bigIntAboveUint64Bounds"])
	require.Equal(t, big.NewInt(0).Add(
		big.NewInt(math.MinInt64), big.NewInt(math.MinInt64),
	), deserialized.Stats["bigIntBelowInt64Bounds"])
}

// Test that the none stats are serialized as nil.
func TestSerializeLocalSubnetWithNoneStatsToJSON(t *testing.T) {
	// Arrange
	localSubnet := &LocalSubnet{
		Stats: nil,
	}

	var deserialized LocalSubnet

	// Act
	serialized, toJSONErr := json.Marshal(localSubnet)
	fromJSONErr := json.Unmarshal(serialized, &deserialized)

	// Assert
	require.NoError(t, toJSONErr)
	require.NoError(t, fromJSONErr)

	require.Nil(t, deserialized.Stats)
}

// Test that the subnet and its pools are updated properly.
func TestUpdateSubnet(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	daemons := addTestSubnetDaemons(t, db)

	sharedNetworkFoo := &SharedNetwork{Name: "foo"}
	sharedNetworkBar := &SharedNetwork{Name: "bar"}
	_ = AddSharedNetwork(db, sharedNetworkFoo)
	_ = AddSharedNetwork(db, sharedNetworkBar)

	subnet := &Subnet{
		Prefix:      "fe80::/64",
		ClientClass: "foo",
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: daemons[0].ID,
				AddressPools: []AddressPool{
					{LowerBound: "fe80::1", UpperBound: "fe80::10"},
					{LowerBound: "fe80::100", UpperBound: "fe80::110"},
				},
				PrefixPools: []PrefixPool{
					{Prefix: "fe80:1::/80", DelegatedLen: 96},
					{Prefix: "fe80:2::/80", DelegatedLen: 96},
				},
			},
		},
		SharedNetworkID: sharedNetworkFoo.ID,
		Hosts: []Host{
			{
				LocalHosts: []LocalHost{
					{
						DaemonID:   daemons[0].ID,
						DataSource: HostDataSourceConfig,
						Hostname:   "foo",
					},
				},
			},
		},
	}

	err := AddSubnet(db, subnet)
	require.NoError(t, err)

	// Remember the creation time so it can be compared after the update.
	createdAt := subnet.CreatedAt
	require.NotZero(t, createdAt)

	err = SetLocalSubnets(db, subnet)
	require.NoError(t, err)

	// Act
	// Reset creation time to ensure it is not modified during the update.
	subnet.CreatedAt = time.Time{}
	subnet.ClientClass = "bar"
	subnet.LocalSubnets[0].AddressPools = subnet.LocalSubnets[0].AddressPools[1:]
	subnet.LocalSubnets[0].AddressPools = append(subnet.LocalSubnets[0].AddressPools, AddressPool{
		LowerBound: "fe80::1000", UpperBound: "fe80::1010",
	})

	subnet.LocalSubnets[0].PrefixPools = subnet.LocalSubnets[0].PrefixPools[1:]
	subnet.LocalSubnets[0].PrefixPools = append(subnet.LocalSubnets[0].PrefixPools, PrefixPool{
		Prefix: "fe80:2::/80", DelegatedLen: 108,
	})

	subnet.SharedNetworkID = sharedNetworkBar.ID
	subnet.Hosts = []Host{
		{
			LocalHosts: []LocalHost{
				{
					DaemonID:   daemons[0].ID,
					DataSource: HostDataSourceConfig,
					Hostname:   "bar",
				},
			},
		},
	}

	err = updateSubnet(db, subnet)
	require.NoError(t, err)
	err = SetLocalSubnets(db, subnet)
	require.NoError(t, err)

	// Assert
	subnets, _, _ := GetSubnetsByPage(db, 0, 10, nil, "", SortDirAny)
	require.Len(t, subnets, 1)
	subnet = &subnets[0]

	require.EqualValues(t, "bar", subnet.ClientClass)

	require.Len(t, subnet.LocalSubnets[0].AddressPools, 2)
	sort.Slice(subnet.LocalSubnets[0].AddressPools, func(i, j int) bool {
		return subnet.LocalSubnets[0].AddressPools[i].ID < subnet.LocalSubnets[0].AddressPools[j].ID
	})
	require.EqualValues(t, 2, subnet.LocalSubnets[0].AddressPools[0].ID)
	require.EqualValues(t, 3, subnet.LocalSubnets[0].AddressPools[1].ID)
	require.EqualValues(t, "fe80::1000", subnet.LocalSubnets[0].AddressPools[1].LowerBound)

	require.Len(t, subnet.LocalSubnets[0].PrefixPools, 2)
	sort.Slice(subnet.LocalSubnets[0].PrefixPools, func(i, j int) bool {
		return subnet.LocalSubnets[0].PrefixPools[i].ID < subnet.LocalSubnets[0].PrefixPools[j].ID
	})
	require.EqualValues(t, 2, subnet.LocalSubnets[0].PrefixPools[0].ID)
	require.EqualValues(t, 3, subnet.LocalSubnets[0].PrefixPools[1].ID)
	require.EqualValues(t, 108, subnet.LocalSubnets[0].PrefixPools[1].DelegatedLen)
	require.Equal(t, createdAt, subnet.CreatedAt)
}

// Test that a subnet can be deleted by ID.
func TestDeleteSubnet(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	daemons := addTestSubnetDaemons(t, db)

	// Add a subnet.
	subnet := &Subnet{
		Prefix: "2001:db8:1::/64",
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: daemons[0].ID,
			},
		},
	}
	err := AddSubnet(db, subnet)
	require.NoError(t, err)
	require.NotZero(t, subnet.ID)

	err = SetLocalSubnets(db, subnet)
	require.NoError(t, err)

	// Try to delete non-existing subnet. It should fail.
	err = DeleteSubnet(db, subnet.ID+1)
	require.Error(t, err)

	// Deleting the existing one should pass.
	err = DeleteSubnet(db, subnet.ID)
	require.NoError(t, err)

	// The subnet should be gone.
	returnedSubnet, err := GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.Nil(t, returnedSubnet)
}

// Test that the new pools are added and existing ones are untouched. The
// out-of-date entries should be removed.
func TestAddAndClearSubnetPools(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	daemons := addTestSubnetDaemons(t, db)

	subnetFoo := &Subnet{
		Prefix: "3001::/64",
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: daemons[1].ID,
				AddressPools: []AddressPool{
					{LowerBound: "3001:1::1", UpperBound: "3001:1::10"},
					{LowerBound: "3001:2::1", UpperBound: "3001:2::10"},
					{LowerBound: "3001:3::1", UpperBound: "3001:3::10"},
				},
				PrefixPools: []PrefixPool{
					{Prefix: "3001:10::/80", DelegatedLen: 96},
					{Prefix: "3001:20::/80", DelegatedLen: 96},
					{Prefix: "3001:30::/80", DelegatedLen: 96},
				},
			},
		},
	}

	subnetBar := &Subnet{
		Prefix: "3002::/64",
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: daemons[1].ID,
				AddressPools: []AddressPool{
					{LowerBound: "3002:1::1", UpperBound: "3002:1::10"},
					{LowerBound: "3002:2::1", UpperBound: "3002:2::10"},
				},
				PrefixPools: []PrefixPool{
					{Prefix: "3002:10::/80", DelegatedLen: 96},
					{Prefix: "3002:20::/80", DelegatedLen: 96},
				},
			},
		},
	}

	_ = AddSubnet(db, subnetFoo)
	_ = SetLocalSubnets(db, subnetFoo)
	_ = AddSubnet(db, subnetBar)
	_ = SetLocalSubnets(db, subnetBar)

	// Act
	subnetFoo.LocalSubnets[0].AddressPools[2].UpperBound = "3001:3::42"
	subnetFoo.LocalSubnets[0].PrefixPools[2].DelegatedLen = 116
	subnetFoo.LocalSubnets[0].AddressPools = subnetFoo.LocalSubnets[0].AddressPools[1:]
	subnetBar.LocalSubnets[0].PrefixPools = subnetBar.LocalSubnets[0].PrefixPools[1:]
	err := db.RunInTransaction(context.Background(), func(tx *pg.Tx) error {
		if err := addAndClearSubnetPools(tx, subnetFoo.LocalSubnets[0]); err != nil {
			return err
		}
		return addAndClearSubnetPools(tx, subnetBar.LocalSubnets[0])
	})

	// Assert
	require.NoError(t, err)
	subnetFoo, err = GetSubnet(db, subnetFoo.ID)
	require.NoError(t, err)
	subnetBar, err = GetSubnet(db, subnetBar.ID)
	require.NoError(t, err)
	require.Len(t, subnetFoo.LocalSubnets[0].AddressPools, 2)
	require.Len(t, subnetBar.LocalSubnets[0].AddressPools, 2)
	require.Len(t, subnetFoo.LocalSubnets[0].PrefixPools, 3)
	require.Len(t, subnetBar.LocalSubnets[0].PrefixPools, 1)
	// Update is not supported.
	require.EqualValues(t, "3001:3::10", subnetFoo.LocalSubnets[0].AddressPools[1].UpperBound)
	require.EqualValues(t, 96, subnetFoo.LocalSubnets[0].PrefixPools[1].DelegatedLen)
}

// Benchmark measuring a time to add a single subnet.
func BenchmarkAddSubnet(b *testing.B) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(b)
	defer teardown()

	tx, _ := db.Begin()
	defer tx.Rollback()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		prefix := fmt.Sprintf("%d.%d.%d.", uint8(i>>16), uint8(i>>8), uint8(i))
		subnet := &Subnet{
			Prefix: prefix + "0/24",
		}
		AddSubnet(tx, subnet)
	}
	tx.Commit()
}

// Benchmark measuring a time to associate a subnet with a daemon. This requires
// finding local subnet ID within the daemon configuration by subnet prefix.
// In order to find a subnet in the daemon configuration it is possible to use
// indexed and unindexed subnets. Thus, this benchmark contains two test cases,
// one checking performance of the function with indexing and without indexing.
// The function execution time should be significantly longer without indexing.
func BenchmarkAddDaemonToSubnet(b *testing.B) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(b)
	defer teardown()

	tx, _ := db.Begin()

	// Add many subnets to the database.
	subnets := []Subnet{}
	keaSubnets := []interface{}{}
	for i := 0; i < 10000; i++ {
		prefix := fmt.Sprintf("%d.%d.%d.", uint8(i>>16), uint8(i>>8), uint8(i))
		subnet := Subnet{
			Prefix: prefix + "0/24",
		}
		keaSubnet := map[string]interface{}{
			"id":     i + 1,
			"subnet": prefix + "0/24",
		}
		AddSubnet(tx, &subnet)
		subnets = append(subnets, subnet)
		keaSubnets = append(keaSubnets, keaSubnet)
	}
	tx.Commit()

	// Also create the configuration including these subnets for the daemon.
	rawConfig := map[string]interface{}{
		"Dhcp4": map[string]interface{}{
			"subnet4": keaSubnets,
		},
	}
	rawConfigBytes, _ := json.Marshal(rawConfig)

	// Add machine/daemon.
	machine := &Machine{
		ID:        0,
		Address:   "localhost",
		AgentPort: 8080,
	}
	err := AddMachine(db, machine)
	require.NoError(b, err)
	daemon := NewDaemon(machine, daemonname.DHCPv4, true, []*AccessPoint{
		{
			Type:    AccessPointControl,
			Address: "localhost",
			Port:    8000,
		},
	})
	daemon.SetKeaConfigFromJSON(rawConfigBytes)
	err = AddDaemon(db, daemon)
	require.NoError(b, err)

	// Run the actual benchmark.
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		subnetIndex := rand.Intn(len(subnets))
		AddDaemonToSubnet(db, &subnets[subnetIndex], daemon)
	}
}

// Test that the shorthand for setting IPv4 family works properly.
func TestSubnetsByPageFiltersSetIPv4Family(t *testing.T) {
	// Arrange
	filters := &SubnetsByPageFilters{}

	// Act
	filters.SetIPv4Family()

	// Assert
	require.EqualValues(t, 4, *filters.Family)
}

// Test that the shorthand for setting IPv6 family works properly.
func TestSubnetsByPageFiltersSetIPv6Family(t *testing.T) {
	// Arrange
	filters := &SubnetsByPageFilters{}

	// Act
	filters.SetIPv6Family()

	// Assert
	require.EqualValues(t, 6, *filters.Family)
}

// Test implementation of the keaconfig.Subnet interface (GetID() function).
func TestSubnetGetID(t *testing.T) {
	subnet := Subnet{
		LocalSubnets: []*LocalSubnet{
			{
				SubnetID:      10,
				LocalSubnetID: 15,
				DaemonID:      110,
			},
			{
				SubnetID:      11,
				LocalSubnetID: 16,
				DaemonID:      111,
			},
		},
	}
	require.EqualValues(t, 15, subnet.GetID(110))
	require.EqualValues(t, 16, subnet.GetID(111))
	require.Zero(t, subnet.GetID(1000))
}

// Test implementation of the keaconfig.Subnet interface (GetKeaParameters()
// function).
func TestSubnetGetKeaParameters(t *testing.T) {
	subnet := Subnet{
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: 110,
				KeaParameters: keaconfig.SubnetParameters{
					Allocator: storkutil.Ptr("random"),
				},
			},
			{
				DaemonID: 111,
				KeaParameters: keaconfig.SubnetParameters{
					Allocator: storkutil.Ptr("iterative"),
				},
			},
		},
	}
	params0 := subnet.GetKeaParameters(110)
	require.Equal(t, "random", *params0.Allocator)
	params1 := subnet.GetKeaParameters(111)
	require.Equal(t, "iterative", *params1.Allocator)
	require.Zero(t, subnet.GetKeaParameters(1000))
}

// Test implementation of the dhcpmodel.SubnetAccessor interface (GetPrefix() function).
func TestSubnetGetPrefix(t *testing.T) {
	subnet := Subnet{
		Prefix: "3001::/64",
	}
	require.Equal(t, "3001::/64", subnet.GetPrefix())
}

// Test implementation of the dhcpmodel.SubnetAccessor interface (GetAddressPools() function).
func TestSubnetGetAddressPools(t *testing.T) {
	subnet := Subnet{
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: 1,
				AddressPools: []AddressPool{
					{
						LowerBound: "192.0.2.1",
						UpperBound: "192.0.2.10",
					},
					{
						LowerBound: "192.0.2.20",
						UpperBound: "192.0.2.30",
					},
				},
			},
		},
	}
	pools := subnet.GetAddressPools(1)
	require.Len(t, pools, 2)
	require.Equal(t, "192.0.2.1", pools[0].GetLowerBound())
	require.Equal(t, "192.0.2.10", pools[0].GetUpperBound())
	require.Equal(t, "192.0.2.20", pools[1].GetLowerBound())
	require.Equal(t, "192.0.2.30", pools[1].GetUpperBound())

	// We should get an empty set of pools for non-matching daemon ID.
	require.Empty(t, subnet.GetAddressPools(2))
}

// Test implementation of the dhcpmodel.SubnetAccessor interface (GetPrefixPools() function).
func TestSubnetGetPrefixPools(t *testing.T) {
	subnet := Subnet{
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: 1,
				PrefixPools: []PrefixPool{
					{
						Prefix:       "2001:db8:1:1::/64",
						DelegatedLen: 80,
					},
					{
						Prefix:       "2001:db8:1:2::/64",
						DelegatedLen: 80,
					},
				},
			},
		},
	}
	pools := subnet.GetPrefixPools(1)
	require.Len(t, pools, 2)
	require.Equal(t, "2001:db8:1:1::/64", pools[0].GetModel().Prefix)
	require.EqualValues(t, 80, pools[0].GetModel().DelegatedLen)
	require.Equal(t, "2001:db8:1:2::/64", pools[1].GetModel().Prefix)
	require.EqualValues(t, 80, pools[1].GetModel().DelegatedLen)

	// We should get an empty set of pools for non-matching daemon ID.
	require.Empty(t, subnet.GetPrefixPools(2))
}

// Test implementation of the dhcpmodel.SubnetAccessor interface (GetDHCPOptions() function).
func TestSubnetGetDHCPOptions(t *testing.T) {
	hasher := keaconfig.NewHasher()
	subnet := Subnet{
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: 110,
				DHCPOptionSet: NewDHCPOptionSet([]DHCPOption{
					{
						Code:  7,
						Space: dhcpmodel.DHCPv4OptionSpace,
					},
				}, hasher),
			},
			{
				DaemonID: 111,
				DHCPOptionSet: NewDHCPOptionSet([]DHCPOption{
					{
						Code:  8,
						Space: dhcpmodel.DHCPv4OptionSpace,
					},
				}, hasher),
			},
		},
	}
	options0 := subnet.GetDHCPOptions(110)
	require.Len(t, options0, 1)
	require.EqualValues(t, 7, options0[0].GetCode())

	options1 := subnet.GetDHCPOptions(111)
	require.Len(t, options1, 1)
	require.EqualValues(t, 8, options1[0].GetCode())

	require.Nil(t, subnet.GetDHCPOptions(1000))
}

// Test that LocalSubnet instance is appended to the Subnet when there is
// no corresponding LocalSubnet, and it is replaced when the corresponding
// LocalSubnet exists.
func TestLocalSubnet(t *testing.T) {
	// Create a subnet with one local subnet.
	subnet := Subnet{
		ID: 123,
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: 1,
				KeaParameters: keaconfig.SubnetParameters{
					Allocator: storkutil.Ptr("random"),
				},
			},
		},
	}
	// Create another local shared network and ensure there are now two.
	subnet.SetLocalSubnet(&LocalSubnet{
		DaemonID: 2,
	})
	require.Len(t, subnet.LocalSubnets, 2)
	require.EqualValues(t, 1, subnet.LocalSubnets[0].DaemonID)
	require.EqualValues(t, 2, subnet.LocalSubnets[1].DaemonID)

	// Replace the first instance with a new one.
	subnet.SetLocalSubnet(&LocalSubnet{
		DaemonID: 1,
		KeaParameters: keaconfig.SubnetParameters{
			Allocator: storkutil.Ptr("iterative"),
		},
	})
	require.Len(t, subnet.LocalSubnets, 2)
	require.EqualValues(t, 1, subnet.LocalSubnets[0].DaemonID)
	require.EqualValues(t, 2, subnet.LocalSubnets[1].DaemonID)
	require.Equal(t, "iterative", *subnet.LocalSubnets[0].KeaParameters.Allocator)
}

// Test that LocalSubnets between two Subnet instances can be combined in a
// single instance.
func TestJoinSubnets(t *testing.T) {
	subnet0 := Subnet{
		ID: 1,
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: 1,
			},
			{
				DaemonID: 2,
			},
		},
	}
	subnet1 := Subnet{
		ID: 1,
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: 2,
			},
			{
				DaemonID: 3,
			},
		},
	}
	subnet0.Join(&subnet1)
	require.Len(t, subnet0.LocalSubnets, 3)
	require.EqualValues(t, 1, subnet0.LocalSubnets[0].DaemonID)
	require.EqualValues(t, 2, subnet0.LocalSubnets[1].DaemonID)
	require.EqualValues(t, 3, subnet0.LocalSubnets[2].DaemonID)
}

// Test that daemon information can be populated to the existing
// subnet instance when LocalSubnet instances merely contain DaemonID
// values.
func TestPopulateSubnetDaemons(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	// Insert daemons to the database.
	daemons := addTestSubnetDaemons(t, db)

	// Create bare subnet that lacks Daemon instances but has valid DaemonID values.
	subnet := &Subnet{
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: daemons[0].ID,
			},
			{
				DaemonID: daemons[1].ID,
			},
		},
	}
	err := subnet.PopulateDaemons(db)
	require.NoError(t, err)

	// Make sure that the daemon information was assigned to the subnet.
	require.Len(t, subnet.LocalSubnets, 2)
	require.NotNil(t, subnet.LocalSubnets[0].Daemon)
	require.EqualValues(t, daemons[0].ID, subnet.LocalSubnets[0].Daemon.ID)
	require.NotNil(t, subnet.LocalSubnets[1].Daemon)
	require.EqualValues(t, daemons[1].ID, subnet.LocalSubnets[1].Daemon.ID)
}

// Test getting max local subnet IDs.
func TestGetMaxLocalSubnetID(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	daemons := addTestSubnetDaemons(t, db)

	// Add several subnets with different local subnet IDs.
	subnets := []Subnet{
		{
			Prefix: "192.0.2.0/24",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID:      daemons[0].ID,
					LocalSubnetID: 50,
				},
			},
		},
		{
			Prefix: "192.0.3.0/24",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID:      daemons[0].ID,
					LocalSubnetID: 70,
				},
			},
		},
		{
			Prefix: "192.0.4.0/24",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID:      daemons[0].ID,
					LocalSubnetID: 63,
				},
			},
		},
	}
	for i := range subnets {
		err := AddSubnet(db, &subnets[i])
		require.NoError(t, err)
		require.NotZero(t, subnets[i].ID)

		err = SetLocalSubnets(db, &subnets[i])
		require.NoError(t, err)
	}

	id, err := GetMaxLocalSubnetID(db)
	require.NoError(t, err)
	require.EqualValues(t, 70, id)
}

// Test getting max local subnet id when it is set to NULL.
func TestGetMaxLocalSubnetIDNullValues(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	daemons := addTestSubnetDaemons(t, db)

	// Add several subnets with different local subnet IDs.
	subnets := []Subnet{
		{
			Prefix: "192.0.2.0/24",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID: daemons[0].ID,
				},
			},
		},
		{
			Prefix: "192.0.3.0/24",
			LocalSubnets: []*LocalSubnet{
				{
					DaemonID: daemons[0].ID,
				},
			},
		},
	}
	for i := range subnets {
		err := AddSubnet(db, &subnets[i])
		require.NoError(t, err)
		require.NotZero(t, subnets[i].ID)

		err = SetLocalSubnets(db, &subnets[i])
		require.NoError(t, err)
	}

	id, err := GetMaxLocalSubnetID(db)
	require.NoError(t, err)
	require.EqualValues(t, 0, id)
}

// Testing getting max local subnet ID when there are no local subnets
// in the database.
func TestGetMaxLocalSubnetIDEmptySet(t *testing.T) {
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	id, err := GetMaxLocalSubnetID(db)
	require.NoError(t, err)
	require.EqualValues(t, 0, id)
}

// Test that the subnet statistics can be accessed though the big counter.
func TestStatsGetBigCounter(t *testing.T) {
	// Arrange
	stats := Stats{
		"uint64":         uint64(42),
		"positive-int64": int64(42),
		"negative-int64": int64(-42),
		"large-bigint": big.NewInt(0).Add(
			big.NewInt(0).SetUint64(math.MaxUint64),
			big.NewInt(1),
		),
		"small-bigint":    big.NewInt(42),
		"negative-bigint": big.NewInt(-42),
		"non-numeric":     "foo",
	}

	t.Run("uint64", func(t *testing.T) {
		// Act
		counter := stats.GetBigCounter("uint64")

		// Assert
		require.NotNil(t, counter)
		value, ok := counter.ToUint64()
		require.True(t, ok)
		require.EqualValues(t, 42, value)
	})

	t.Run("positive-int64", func(t *testing.T) {
		// Act
		counter := stats.GetBigCounter("positive-int64")

		// Assert
		require.NotNil(t, counter)
		value := counter.ToInt64()
		require.EqualValues(t, 42, value)
	})

	t.Run("negative-int64", func(t *testing.T) {
		// Act
		counter := stats.GetBigCounter("negative-int64")

		// Assert
		require.EqualValues(t, -42, counter.ToInt64())
	})

	t.Run("large-bigint", func(t *testing.T) {
		// Act
		counter := stats.GetBigCounter("large-bigint")

		// Assert
		require.NotNil(t, counter)
		value := counter.ToBigInt()
		require.EqualValues(t,
			big.NewInt(0).Add(
				big.NewInt(0).SetUint64(math.MaxUint64),
				big.NewInt(1),
			),
			value,
		)
	})

	t.Run("small-bigint", func(t *testing.T) {
		// Act
		counter := stats.GetBigCounter("small-bigint")

		// Assert
		require.NotNil(t, counter)
		value, ok := counter.ToUint64()
		require.True(t, ok)
		require.EqualValues(t, 42, value)
	})

	t.Run("negative-bigint", func(t *testing.T) {
		// Act
		counter := stats.GetBigCounter("negative-bigint")

		// Assert
		require.EqualValues(t, -42, counter.ToInt64())
	})
}

// Test that the subnet statistics can be set using the big counter.
func TestStatsSetBigCounter(t *testing.T) {
	t.Run("uint64", func(t *testing.T) {
		// Arrange
		stats := Stats{}

		// Act
		stats.SetBigCounter("uint64", storkutil.NewBigCounter(42))

		// Assert
		require.Len(t, stats, 1)
		require.Equal(t, uint64(42), stats["uint64"])
	})

	t.Run("int64", func(t *testing.T) {
		// Arrange
		stats := Stats{}

		// Act
		stats.SetBigCounter("positive-int64", storkutil.NewBigCounter(42))

		// Assert
		require.Len(t, stats, 1)
		require.Equal(t, uint64(42), stats["positive-int64"])
	})

	t.Run("small-bigint", func(t *testing.T) {
		// Arrange
		stats := Stats{}

		// Act
		stats.SetBigCounter("bigint", storkutil.NewBigCounterFromBigInt(
			big.NewInt(42),
		))

		// Assert
		require.Len(t, stats, 1)
		require.Equal(t, uint64(42), stats["bigint"])
	})

	t.Run("large-bigint", func(t *testing.T) {
		// Arrange
		stats := Stats{}

		// Act
		stats.SetBigCounter("bigint", storkutil.NewBigCounterFromBigInt(
			big.NewInt(0).Add(
				big.NewInt(0).SetUint64(math.MaxUint64),
				big.NewInt(1),
			),
		))

		// Assert
		require.Len(t, stats, 1)
		require.Equal(t, big.NewInt(0).Add(
			big.NewInt(0).SetUint64(math.MaxUint64),
			big.NewInt(1),
		), stats["bigint"])
	})
}

// Test that the user context is retrivied properly.
func TestGetUserContext(t *testing.T) {
	// Arrange
	subnet := &Subnet{
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID:    42,
				UserContext: map[string]any{"key": "value"},
			},
		},
	}

	t.Run("existing", func(t *testing.T) {
		// Act
		userContext := subnet.GetUserContext(42)

		// Assert
		require.NotNil(t, userContext)
		require.Equal(t, "value", userContext["key"])
	})

	t.Run("non-existing", func(t *testing.T) {
		// Act
		userContext := subnet.GetUserContext(1)

		// Assert
		require.Nil(t, userContext)
	})
}

// Test that the local subnets are set properly.
func TestSetLocalSubnets(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	daemons := addTestSubnetDaemons(t, db)

	subnet := &Subnet{
		Prefix: "2001:db8::/64",
		LocalSubnets: []*LocalSubnet{
			{
				DaemonID: daemons[0].ID,
				AddressPools: []AddressPool{
					{LowerBound: "2001:db8::1", UpperBound: "2001:db8::10"},
				},
				PrefixPools: []PrefixPool{
					{Prefix: "2001:db8::/80", DelegatedLen: 96},
				},
			},
		},
	}
	err := AddSubnet(db, subnet)
	require.NoError(t, err)

	// Act
	// Remove the first local subnet and add a new one.
	subnet.LocalSubnets = []*LocalSubnet{{DaemonID: daemons[1].ID}}
	err1 := SetLocalSubnets(db, subnet)
	// Update newly added local subnet with address and prefix pools.
	subnet.LocalSubnets[0].AddressPools = []AddressPool{
		{LowerBound: "2001:db8::100", UpperBound: "2001:db8::110"},
	}
	subnet.LocalSubnets[0].PrefixPools = []PrefixPool{
		{Prefix: "2001:db8:1::/80", DelegatedLen: 96},
	}
	err2 := SetLocalSubnets(db, subnet)

	// Assert
	require.NoError(t, err1)
	require.NoError(t, err2)
	subnet, err = GetSubnet(db, subnet.ID)
	require.NoError(t, err)
	require.Len(t, subnet.LocalSubnets, 1)
	require.EqualValues(t, daemons[1].ID, subnet.LocalSubnets[0].DaemonID)
	require.Len(t, subnet.LocalSubnets[0].AddressPools, 1)
	require.EqualValues(t, "2001:db8::100", subnet.LocalSubnets[0].AddressPools[0].LowerBound)
	require.EqualValues(t, "2001:db8::110", subnet.LocalSubnets[0].AddressPools[0].UpperBound)
	require.Len(t, subnet.LocalSubnets[0].PrefixPools, 1)
	require.EqualValues(t, "2001:db8:1::/80", subnet.LocalSubnets[0].PrefixPools[0].Prefix)
	require.EqualValues(t, 96, subnet.LocalSubnets[0].PrefixPools[0].DelegatedLen)
}
