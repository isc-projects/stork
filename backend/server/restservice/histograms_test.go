package restservice

import (
	"testing"

	log "github.com/sirupsen/logrus"
	require "github.com/stretchr/testify/require"

	dbmodel "isc.org/stork/server/database/model"
	dbtest "isc.org/stork/server/database/test"
	"isc.org/stork/server/gen/models"
	dhcp "isc.org/stork/server/gen/restapi/operations/d_h_c_p"
	storktest "isc.org/stork/server/test/dbmodel"
	storkutil "isc.org/stork/util"
)

func TestConvertHistogramToAPI(t *testing.T) {
	// Arrange
	input := []dbmodel.LeaseHistogramBucket{
		{1, "192.168.1.0", "192.168.1.127", 1, 1 / 128},
		{2, "192.168.1.128", "192.168.1.255", 0, 0},
	}

	// Act
	result := convertHistogramToAPI(input)

	// Assert
	require.NotNil(t, result)
	require.Len(t, result, len(input))
	for idx, resultBucket := range result {
		require.EqualValues(t, input[idx].Bucket, resultBucket.Bucket)
		require.EqualValues(t, input[idx].BucketBottom, resultBucket.BucketBottom)
		require.EqualValues(t, input[idx].BucketTop, resultBucket.BucketTop)
		require.EqualValues(t, input[idx].Frequency, resultBucket.Frequency)
		require.EqualValues(t, input[idx].FrequencyPercent, resultBucket.FrequencyPercent)
	}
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
		require.Contains(t, rsp422.Payload.Message, "IPv6")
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
		require.Contains(t, rsp422.Payload.Message, "Unknown address family")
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
		require.Contains(t, rsp500.Payload.Message, "Problem fetching histogram data")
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
		require.Len(t, rspOK.Payload, 256)
	})
}

func TestGetSubnetAllocationHistogram(t *testing.T) {
	// TODO: write test which verifies that the serialized output from this API includes the fields even when they have a zero value. I had to fix that in the swagger spec and want to prevent a regression.
	require.FailNow(t, "todo: write these")
}
