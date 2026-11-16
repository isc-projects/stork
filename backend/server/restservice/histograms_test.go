package restservice

import (
	"encoding/binary"
	"fmt"
	"net"
	"testing"

	require "github.com/stretchr/testify/require"
	log "github.com/sirupsen/logrus"

	dbmodel "isc.org/stork/server/database/model"
	dbtest "isc.org/stork/server/database/test"
	dhcp "isc.org/stork/server/gen/restapi/operations/d_h_c_p"
	storktest "isc.org/stork/server/test/dbmodel"
)

func TestConvertHistogramBucketsToAPI(t *testing.T) {
	// Arrange
	input := []dbmodel.LeaseHistogramBucket{
		{1, "192.168.1.0", "192.168.1.127", 1},
		{2, "192.168.1.128", "192.168.1.255", 0},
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
		require.EqualValues(t, input[idx].Frequency, resultBucket.Frequency)
	}
}

func TestFindBucketSizeHappyPath(t *testing.T) {
	for bucketSizeExponent := range uint32(32) {
		bucketSize := uint32(1) << bucketSizeExponent
		t.Run(fmt.Sprintf("bucketSize=%d", bucketSize), func(t *testing.T) {
			// Arrange
			bucketBottomIP := net.IPv4(0, 0, 0, 0)
			bucketTopIP := make(net.IP, 4)
			binary.BigEndian.PutUint32(bucketTopIP, bucketSize - 1)
			bucketBottom := bucketBottomIP.String()
			bucketTop := bucketTopIP.String()
			// Verify preconditions: these can't be empty.
			log.WithField("bucketBottom", bucketBottom).WithField("bucketTop", bucketTop).Warn("test IPs")
			require.NotEmpty(t, bucketBottom)
			require.NotEmpty(t, bucketTop)
			require.Greater(t, bucketSize, uint32(0))

			// Act
			calculatedSize := findBucketSize(bucketBottom, bucketTop)

			// Assert
			require.Equal(t, int64(bucketSize), calculatedSize)
		})
	}
}

func TestFindBucketSizeEmptyString(t *testing.T) {
	// Act
	calculatedSize := findBucketSize("", "")

	// Assert
	// 
	// 1 is not a correct answer, but it's the smallest reasonable bucket size and
	// won't cause division-by-zero errors anywhere downstream.
	require.EqualValues(t, calculatedSize, 1)
}

func TestGetAllSubnetsAllocationHistogram(t *testing.T) {
	t.Run("rejects IPv6", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()

		_, _ = helperSetUpLeases(t, db)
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
	t.Run("rejects wonky IP version", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()

		_, _ = helperSetUpLeases(t, db)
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
	t.Run("relays DB error", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)

		_, _ = helperSetUpLeases(t, db)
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
	t.Run("obtains IPv4 histogram", func(t *testing.T) {
		// Arrange
		db, dbSettings, teardown := dbtest.SetupDatabaseTestCase(t)
		defer teardown()

		_, _ = helperSetUpLeases(t, db)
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
}

func TestGetSubnetAllocationHistogram(t *testing.T) {
	// TODO: write test which verifies that the serialized output from this API includes the fields even when they have a zero value. I had to fix that in the swagger spec and want to prevent a regression.
	require.FailNow(t, "todo: write these")
}
