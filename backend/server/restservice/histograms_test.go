package restservice

import (
	"encoding/binary"
	"fmt"
	"net"
	"testing"

	log "github.com/sirupsen/logrus"
	require "github.com/stretchr/testify/require"

	keaconfig "isc.org/stork/daemoncfg/kea"
	keadata "isc.org/stork/daemondata/kea"
	"isc.org/stork/datamodel/daemonname"
	dbops "isc.org/stork/server/database"
	dbmodel "isc.org/stork/server/database/model"
	dbtest "isc.org/stork/server/database/test"
	dhcp "isc.org/stork/server/gen/restapi/operations/d_h_c_p"
	storktest "isc.org/stork/server/test/dbmodel"
)

// Validate that [convertHistogramBucketsToAPI] does its job properly and
// preserves all of the important data.
func TestConvertHistogramBucketsToAPI(t *testing.T) {
	// Arrange
	input := []dbmodel.LeaseHistogramBucket{
		{Bucket: 1, BucketBottom: "192.168.1.0", BucketTop: "192.168.1.127", Count: 1},
		{Bucket: 2, BucketBottom: "192.168.1.128", BucketTop: "192.168.1.255", Count: 0},
	}

	// Act
	result := convertHistogramBucketsToAPI(input)

	// Assert
	require.NotNil(t, result)
	require.Len(t, result, len(input))
	for idx, resultBucket := range result {
		require.EqualValues(t, input[idx].Bucket, resultBucket.Bucket)
		require.EqualValues(t, input[idx].BucketBottom, resultBucket.BucketBottom)
		require.EqualValues(t, input[idx].BucketTop, resultBucket.BucketTop)
		require.EqualValues(t, input[idx].Count, resultBucket.Count)
	}
}

// Test the happy path for [findBucketSizeIPv4]: valid IPv4 addresses differing
// by 0 through 32 bits.
func TestFindBucketSizeIPv4HappyPath(t *testing.T) {
	for bucketSizeExponent := range uint32(32) {
		bucketSize := uint32(1) << bucketSizeExponent
		t.Run(fmt.Sprintf("bucketSize=%d", bucketSize), func(t *testing.T) {
			// Arrange
			bucketBottomIP := net.IPv4(0, 0, 0, 0)
			bucketTopIP := make(net.IP, 4)
			binary.BigEndian.PutUint32(bucketTopIP, bucketSize-1)
			bucketBottom := bucketBottomIP.String()
			bucketTop := bucketTopIP.String()
			// Verify preconditions: these can't be empty.
			log.WithField("bucketBottom", bucketBottom).WithField("bucketTop", bucketTop).Warn("test IPs")
			require.NotEmpty(t, bucketBottom)
			require.NotEmpty(t, bucketTop)
			require.Greater(t, bucketSize, uint32(0))

			// Act
			calculatedSize := findBucketSizeIPv4(bucketBottom, bucketTop)

			// Assert
			require.Equal(t, int64(bucketSize), calculatedSize)
		})
	}
}

// Test whether [findBucketSize] handles empty strings gracefully (rather than
// panicing).
func TestFindBucketSizeEmptyString(t *testing.T) {
	// Act
	calculatedSize := findBucketSizeIPv4("", "")

	// Assert
	//
	// 1 is not a correct answer, but it's the smallest reasonable bucket size and
	// won't cause division-by-zero errors anywhere downstream.
	require.EqualValues(t, calculatedSize, 1)
}

// Collection of stuff necessary for tests of the histogram functionality.
type testData struct {
	V4Leases  []*dbmodel.Lease
	V6Leases  []*dbmodel.Lease
	V4Subnets []*dbmodel.Subnet
	V6Subnets []*dbmodel.Subnet
	Machine   *dbmodel.Machine
}

// Helper function to set up leases for the histogram tests.
func helperSetUpLeasesForHistogram(t *testing.T, db *dbops.PgDB) testData {
	machine := &dbmodel.Machine{
		Address:   "localhost",
		AgentPort: 8080,
	}
	err := dbmodel.AddMachine(db, machine)
	require.NoError(t, err)

	accessPoint4 := []*dbmodel.AccessPoint{
		{
			Type:    dbmodel.AccessPointControl,
			Address: "cool.example.org",
			Port:    int64(1234),
			Key:     "",
		},
	}
	accessPoint6 := []*dbmodel.AccessPoint{
		{
			Type:    dbmodel.AccessPointControl,
			Address: "cool.example.org",
			Port:    int64(1235),
			Key:     "",
		},
	}

	daemon4 := dbmodel.NewDaemon(machine, daemonname.DHCPv4, true, accessPoint4)
	configStr4 := `{
		"Dhcp4": {
			"subnet4": [
				{ "id": 123, "subnet": "192.168.2.0/24" },
        { "id": 124, "subnet": "192.168.3.0/24" }
			]
		}
	}`
	config, err := keaconfig.NewConfig([]byte(configStr4))
	require.NoError(t, err)
	daemon4.KeaDaemon.Config = &dbmodel.KeaConfig{
		Config: config,
	}
	daemon4.KeaDaemon.Config.DHCPv4Config.LeaseDatabase = &keaconfig.Database{
		Type: "memfile",
	}
	err = dbmodel.AddDaemon(db, daemon4)
	require.NoError(t, err)

	daemon6 := dbmodel.NewDaemon(machine, daemonname.DHCPv6, true, accessPoint6)
	configStr6 := `{
		"Dhcp6": {
			"subnet6": [
				{ "id": 121, "subnet": "2001:db8:0:1/64" },
        { "id": 122, "subnet": "2001:db8:0:2/64" }
			]
		}
	}`
	config6, err := keaconfig.NewConfig([]byte(configStr6))
	require.NoError(t, err)
	daemon4.KeaDaemon.Config = &dbmodel.KeaConfig{
		Config: config6,
	}
	daemon4.KeaDaemon.Config.DHCPv6Config.LeaseDatabase = &keaconfig.Database{
		Type: "memfile",
	}
	err = dbmodel.AddDaemon(db, daemon6)
	require.NoError(t, err)

	subnet4a := &dbmodel.Subnet{
		Prefix: "192.168.2.0/24",
		LocalSubnets: []*dbmodel.LocalSubnet{
			{
				DaemonID:      daemon4.ID,
				LocalSubnetID: 123,
				AddressPools: []dbmodel.AddressPool{
					{
						LowerBound: "192.168.2.8",
						UpperBound: "192.168.2.254",
					},
				},
			},
		},
	}
	err = dbmodel.AddSubnet(db, subnet4a)
	require.NoError(t, err)
	subnet4b := &dbmodel.Subnet{
		Prefix: "192.168.3.0/24",
		LocalSubnets: []*dbmodel.LocalSubnet{
			{
				DaemonID:      daemon4.ID,
				LocalSubnetID: 124,
				AddressPools: []dbmodel.AddressPool{
					{
						LowerBound: "192.168.3.8",
						UpperBound: "192.168.3.254",
					},
				},
			},
		},
	}
	err = dbmodel.AddSubnet(db, subnet4b)
	require.NoError(t, err)

	subnet6a := &dbmodel.Subnet{
		Prefix: "2001:db8:0:1::/64",
		LocalSubnets: []*dbmodel.LocalSubnet{
			{
				DaemonID:      daemon6.ID,
				LocalSubnetID: 121,
				AddressPools: []dbmodel.AddressPool{
					{
						LowerBound: "2001:db8:0:1::0",
						UpperBound: "2001:db8:0:1:ffff:ffff:ffff:ffff",
					},
				},
			},
		},
	}
	err = dbmodel.AddSubnet(db, subnet6a)
	require.NoError(t, err)
	subnet6b := &dbmodel.Subnet{
		Prefix: "2001:db8:0:2::/64",
		LocalSubnets: []*dbmodel.LocalSubnet{
			{
				DaemonID:      daemon6.ID,
				LocalSubnetID: 122,
				AddressPools: []dbmodel.AddressPool{
					{
						LowerBound: "2001:db8:0:2::0",
						UpperBound: "2001:db8:0:2:ffff:ffff:ffff:ffff",
					},
				},
			},
		},
	}
	err = dbmodel.AddSubnet(db, subnet6b)
	require.NoError(t, err)

	mac1 := "00:01:02:03:04:05"
	mac2 := "01:02:03:04:05:06"
	mac3 := "02:03:04:05:06:07"
	mac4 := "03:04:05:06:07:08"
	leases4 := []*dbmodel.Lease{
		// Subnet 4a (192.168.2.0)
		{
			DaemonID: daemon4.ID,
			SubnetID: subnet4a.ID,
			Lease: keadata.Lease{
				Family:        4,
				HWAddress:     mac1,
				IPAddress:     "192.168.2.8",
				CLTT:          10002,
				Hostname:      "client1.example",
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 123,
			},
		},
		{
			DaemonID: daemon4.ID,
			SubnetID: subnet4a.ID,
			Lease: keadata.Lease{
				Family:        4,
				HWAddress:     mac2,
				IPAddress:     "192.168.2.129",
				CLTT:          10002,
				Hostname:      "client2.example",
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 123,
			},
		},
		{
			DaemonID: daemon4.ID,
			SubnetID: subnet4a.ID,
			Lease: keadata.Lease{
				Family:        4,
				HWAddress:     mac3,
				IPAddress:     "192.168.2.250",
				CLTT:          10002,
				Hostname:      "client3.example",
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 123,
			},
		},
		// Subnet 4b (192.168.3.0)
		{
			DaemonID: daemon4.ID,
			SubnetID: subnet4b.ID,
			Lease: keadata.Lease{
				Family:        4,
				HWAddress:     mac4,
				IPAddress:     "192.168.3.27",
				CLTT:          10002,
				Hostname:      "client4.example",
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 124,
			},
		},
	}

	duid1 := "00:01:02:03:04:05:06:07"
	duid2 := "01:02:03:04:05:06:07:08"
	duid3 := "02:03:04:05:06:07:08:09"
	duid4 := "03:04:05:06:07:08:09:0a"
	leases6 := []*dbmodel.Lease{
		// Subnet 6a (2001:db8:0:1::)
		{
			DaemonID: daemon6.ID,
			SubnetID: subnet6a.ID,
			Lease: keadata.Lease{
				Family:        6,
				DUID:          keadata.NewColonSepHexStr(&duid1),
				IPAddress:     "2001:db8:0:1::5",
				CLTT:          10002,
				Hostname:      "client1.example",
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 121,
			},
		},
		{
			DaemonID: daemon6.ID,
			SubnetID: subnet6a.ID,
			Lease: keadata.Lease{
				Family:        6,
				DUID:          keadata.NewColonSepHexStr(&duid2),
				IPAddress:     "2001:db8:0:1::20",
				CLTT:          10002,
				Hostname:      "client2.example",
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 121,
			},
		},
		{
			DaemonID: daemon6.ID,
			SubnetID: subnet6a.ID,
			Lease: keadata.Lease{
				Family:        6,
				DUID:          keadata.NewColonSepHexStr(&duid3),
				IPAddress:     "2001:db8:0:1::b",
				CLTT:          10002,
				Hostname:      "client3.example",
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 121,
			},
		},
		// Subnet 6b (2001:db8:0:2::)
		{
			DaemonID: daemon6.ID,
			SubnetID: subnet6b.ID,
			Lease: keadata.Lease{
				Family:        6,
				DUID:          keadata.NewColonSepHexStr(&duid4),
				IPAddress:     "2001:db8:0:2::7",
				CLTT:          10002,
				Hostname:      "client4.example",
				State:         keadata.LeaseStateDefault,
				ValidLifetime: 3600,
				LocalSubnetID: 121,
			},
		},
	}

	for _, lease := range leases4 {
		err := dbmodel.AddLease(db, lease)
		require.NoError(t, err)
		require.NotZero(t, lease.ID)
	}

	for _, lease := range leases6 {
		err := dbmodel.AddLease(db, lease)
		require.NoError(t, err)
		require.NotZero(t, lease.ID)
	}

	return testData{
		V4Leases:  leases4,
		V6Leases:  leases6,
		V4Subnets: []*dbmodel.Subnet{subnet4a, subnet4b},
		V6Subnets: []*dbmodel.Subnet{subnet6a, subnet6b},
		Machine:   machine,
	}
}

// Validate the behavior of [GetAllSubnetsAllocationHistogram] (described
// within).
func TestGetAllSubnetsAllocationHistogram(t *testing.T) {
	// It should reject requests for IPv6 family addresses.
	t.Run("rejects IPv6", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()

		_ = helperSetUpLeasesForHistogram(t, db)
		ctx := t.Context()
		fec := &storktest.FakeEventCenter{}
		rapi, err := NewRestAPI(dbSettings, db, fec)
		require.NoError(t, err)

		params := dhcp.GetAllSubnetsAllocationHistogramParams{
			Family: 6,
		}

		// Act
		rsp := rapi.GetAllSubnetsAllocationHistogram(ctx, params)

		// Assert
		require.IsType(t, &dhcp.GetAllSubnetsAllocationHistogramUnprocessableEntity{}, rsp)
		require.NotNil(t, rsp)
		rsp422 := rsp.(*dhcp.GetAllSubnetsAllocationHistogramUnprocessableEntity)
		require.NotNil(t, rsp422.Payload)
		require.NotNil(t, rsp422.Payload.Message)
		require.Contains(t, *rsp422.Payload.Message, "IPv6")
	})
	// It should reject nonsense IP versions (not 4 or 6).
	t.Run("rejects wonky IP version", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()

		_ = helperSetUpLeasesForHistogram(t, db)
		ctx := t.Context()
		fec := &storktest.FakeEventCenter{}
		rapi, err := NewRestAPI(dbSettings, db, fec)
		require.NoError(t, err)

		params := dhcp.GetAllSubnetsAllocationHistogramParams{
			Family: 5,
		}

		// Act
		rsp := rapi.GetAllSubnetsAllocationHistogram(ctx, params)

		// Assert
		require.IsType(t, &dhcp.GetAllSubnetsAllocationHistogramUnprocessableEntity{}, rsp)
		require.NotNil(t, rsp)
		rsp422 := rsp.(*dhcp.GetAllSubnetsAllocationHistogramUnprocessableEntity)
		require.NotNil(t, rsp422.Payload)
		require.NotNil(t, rsp422.Payload.Message)
		require.Contains(t, *rsp422.Payload.Message, "Unknown address family")
	})
	// It should respond with a 500 error when there's a database error.
	t.Run("relays DB error", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)

		_ = helperSetUpLeasesForHistogram(t, db)
		ctx := t.Context()
		fec := &storktest.FakeEventCenter{}
		rapi, err := NewRestAPI(dbSettings, db, fec)
		require.NoError(t, err)

		params := dhcp.GetAllSubnetsAllocationHistogramParams{
			Family: 4,
		}

		// Act
		teardown()
		rsp := rapi.GetAllSubnetsAllocationHistogram(ctx, params)

		// Assert
		require.IsType(t, &dhcp.GetAllSubnetsAllocationHistogramDefault{}, rsp)
		require.NotNil(t, rsp)
		rsp500 := rsp.(*dhcp.GetAllSubnetsAllocationHistogramDefault)
		require.NotNil(t, rsp500.Payload)
		require.NotNil(t, rsp500.Payload.Message)
		require.Contains(t, *rsp500.Payload.Message, "Problem fetching histogram data")
	})
	// It should still do something reasonable when there is no data.
	t.Run("handles empty data gracefully", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()

		ctx := t.Context()
		fec := &storktest.FakeEventCenter{}
		rapi, err := NewRestAPI(dbSettings, db, fec)
		require.NoError(t, err)

		params := dhcp.GetAllSubnetsAllocationHistogramParams{
			Family: 4,
		}

		// Act
		rsp := rapi.GetAllSubnetsAllocationHistogram(ctx, params)

		// Assert
		require.IsType(t, &dhcp.GetAllSubnetsAllocationHistogramOK{}, rsp)
		require.NotNil(t, rsp)
		rspOK := rsp.(*dhcp.GetAllSubnetsAllocationHistogramOK)
		require.NotNil(t, rspOK.Payload)
		payload := rspOK.Payload
		require.Len(t, payload.Buckets, 256)
		require.EqualValues(t, payload.LegendMin, 0)
		require.EqualValues(t, payload.LegendMax, 1)
	})
	// It should obtain a valid histogram when there is data to support one.
	t.Run("obtains IPv4 histogram", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()

		_ = helperSetUpLeasesForHistogram(t, db)
		ctx := t.Context()
		fec := &storktest.FakeEventCenter{}
		rapi, err := NewRestAPI(dbSettings, db, fec)
		require.NoError(t, err)

		params := dhcp.GetAllSubnetsAllocationHistogramParams{
			Family: 4,
		}

		// Act
		rsp := rapi.GetAllSubnetsAllocationHistogram(ctx, params)

		// Assert
		require.IsType(t, &dhcp.GetAllSubnetsAllocationHistogramOK{}, rsp)
		require.NotNil(t, rsp)
		rspOK := rsp.(*dhcp.GetAllSubnetsAllocationHistogramOK)
		require.NotNil(t, rspOK.Payload)
		payload := rspOK.Payload
		require.Len(t, payload.Buckets, 256)
		require.EqualValues(t, 0, payload.LegendMin)
		require.EqualValues(t, 2, payload.LegendMax)
		for idx, bucket := range payload.Buckets {
			if idx == 0 {
				require.Equal(t, "192.168.2.0", bucket.BucketBottom)
				require.Equal(t, "192.168.2.1", bucket.BucketTop)
			}
			if idx == 4 || idx == 64 || idx == 125 || idx == 141 {
				require.EqualValues(t, 1, bucket.Count, "problem in bucket %d", idx)
			} else {
				require.EqualValues(t, 0, bucket.Count, "problem in bucket %d", idx)
			}
			if idx == 255 {
				require.Equal(t, "192.168.3.254", bucket.BucketBottom)
				require.Equal(t, "192.168.3.255", bucket.BucketTop)
			}
		}
	})
}

// Validate that [GetSubnetAllocationHistogram] works properly (described
// within).
func TestGetSubnetAllocationHistogram(t *testing.T) {
	// It should respond with a 500 error when there's a database error.
	t.Run("relays DB error", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)

		dbData := helperSetUpLeasesForHistogram(t, db)
		ctx := t.Context()
		fec := &storktest.FakeEventCenter{}
		rapi, err := NewRestAPI(dbSettings, db, fec)
		require.NoError(t, err)

		params := dhcp.GetSubnetAllocationHistogramParams{
			SubnetID: dbData.V4Subnets[0].ID,
		}

		// Act
		teardown()
		rsp := rapi.GetSubnetAllocationHistogram(ctx, params)

		// Assert
		require.IsType(t, &dhcp.GetSubnetAllocationHistogramDefault{}, rsp)
		require.NotNil(t, rsp)
		rsp500 := rsp.(*dhcp.GetSubnetAllocationHistogramDefault)
		require.NotNil(t, rsp500.Payload)
		require.NotNil(t, rsp500.Payload.Message)
		require.Contains(t, *rsp500.Payload.Message, "Problem fetching histogram data")
	})
	// It should respond with 404 when the requested subnet does not exist.
	t.Run("nonexistent subnet", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()

		dbData := helperSetUpLeasesForHistogram(t, db)
		ctx := t.Context()
		fec := &storktest.FakeEventCenter{}
		rapi, err := NewRestAPI(dbSettings, db, fec)
		require.NoError(t, err)

		// Invent a subnet ID that is unlikely to be included in the test data in
		// the future.
		params := dhcp.GetSubnetAllocationHistogramParams{
			SubnetID: dbData.V6Subnets[1].ID + 1000,
		}

		// Act
		rsp := rapi.GetSubnetAllocationHistogram(ctx, params)

		// Assert
		require.IsType(t, &dhcp.GetSubnetAllocationHistogramNotFound{}, rsp)
		require.NotNil(t, rsp)
		rsp404 := rsp.(*dhcp.GetSubnetAllocationHistogramNotFound)
		require.NotNil(t, rsp404.Payload)
		require.NotNil(t, rsp404.Payload.Message)
		require.Contains(t, *rsp404.Payload.Message, "not known to Stork")		
	})
	// It should respond with an error when the subnet is IPv6.
	t.Run("v6 subnet", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()

		dbData := helperSetUpLeasesForHistogram(t, db)
		ctx := t.Context()
		fec := &storktest.FakeEventCenter{}
		rapi, err := NewRestAPI(dbSettings, db, fec)
		require.NoError(t, err)

		params := dhcp.GetSubnetAllocationHistogramParams{
			SubnetID: dbData.V6Subnets[0].ID,
		}

		// Act
		rsp := rapi.GetSubnetAllocationHistogram(ctx, params)

		// Assert
		require.IsType(t, &dhcp.GetSubnetAllocationHistogramDefault{}, rsp)
		require.NotNil(t, rsp)
		rsp500 := rsp.(*dhcp.GetSubnetAllocationHistogramDefault)
		require.NotNil(t, rsp500.Payload)
		require.NotNil(t, rsp500.Payload.Message)
		require.Contains(t, *rsp500.Payload.Message, "not an IPv4 subnet")
	})
	// It should obtain a valid histogram when requested for an IPv4 subnet.
	t.Run("v4 subnet", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()

		dbData := helperSetUpLeasesForHistogram(t, db)
		ctx := t.Context()
		fec := &storktest.FakeEventCenter{}
		rapi, err := NewRestAPI(dbSettings, db, fec)
		require.NoError(t, err)

		params := dhcp.GetSubnetAllocationHistogramParams{
			SubnetID: dbData.V4Subnets[0].ID,
		}

		// Act
		rsp := rapi.GetSubnetAllocationHistogram(ctx, params)

		// Assert
		require.IsType(t, &dhcp.GetSubnetAllocationHistogramOK{}, rsp)
		require.NotNil(t, rsp)
		rspOK := rsp.(*dhcp.GetSubnetAllocationHistogramOK)
		require.NotNil(t, rspOK.Payload)
		payload := rspOK.Payload
		require.Len(t, payload.Buckets, 256)
		require.EqualValues(t, 0, payload.LegendMin)
		require.EqualValues(t, 1, payload.LegendMax)
		for idx, bucket := range payload.Buckets {
			if idx == 0 {
				require.Equal(t, "192.168.2.0", bucket.BucketBottom)
				require.Equal(t, "192.168.2.0", bucket.BucketTop)
			}
			if idx == 8 || idx == 129 || idx == 250 {
				require.EqualValues(t, 1, bucket.Count, "problem in bucket %d", idx)
			} else {
				require.EqualValues(t, 0, bucket.Count, "problem in bucket %d", idx)
			}
			if idx == 255 {
				require.Equal(t, "192.168.2.255", bucket.BucketBottom)
				require.Equal(t, "192.168.2.255", bucket.BucketTop)
			}
		}
	})
}

// TODO: write test which verifies that the serialized output from this API includes the fields even when they have a zero value. I had to fix that in the swagger spec and want to prevent a regression.
