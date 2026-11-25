package restservice

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/bits"
	"net"
	"net/http"

	"github.com/go-openapi/runtime/middleware"
	"github.com/go-pg/pg/v10"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	dbmodel "isc.org/stork/server/database/model"
	"isc.org/stork/server/gen/models"
	dhcp "isc.org/stork/server/gen/restapi/operations/d_h_c_p"
)

// Compute the power-of-two bucket size which matches the number of IPv4
// addresses between bottomStr and topStr (inclusive). Histogram bucket sizes
// are always a power of two for the heat maps.
//
// If given 192.168.2.2 and 192.168.2.2, the number of IPs is 1. If either input
// is not a valid IP address, the number of IPs is also 1 (as a reasonable
// fallback). This implementation uses binary math that only works for IPv4.
func findBucketSizeIPv4(bottomStr, topStr string) int64 {
	bottomIP := net.ParseIP(bottomStr).To4()
	topIP := net.ParseIP(topStr).To4()
	if bottomIP == nil || topIP == nil {
		return 1
	}

	bottomBinary := binary.BigEndian.Uint32(bottomIP)
	topBinary := binary.BigEndian.Uint32(topIP)

	mask := bottomBinary ^ topBinary
	leadingZeroes := bits.LeadingZeros32(mask)

	// Shift the high bit in a uint32 to the right by the number of leading
	// zeroes, which calculates the same thing as shifting the the low bit to the
	// left by (32 - the index of the first set bit), without risk of negative
	// shifts.
	bucketSize := 0x100000000 >> leadingZeroes
	return int64(bucketSize)
}

// Convert the histogram buckets returned by the database into the structures
// required by the API.
func convertHistogramBucketsToAPI(fromModel []dbmodel.LeaseHistogramBucket) []*models.LeaseHistogramBucket {
	result := make([]*models.LeaseHistogramBucket, 0, len(fromModel))
	for _, modelBucket := range fromModel {
		apiBucket := models.LeaseHistogramBucket{
			Bucket:       int64(modelBucket.Bucket),
			BucketBottom: modelBucket.BucketBottom,
			BucketTop:    modelBucket.BucketTop,
			Count:        modelBucket.Count,
		}
		result = append(result, &apiBucket)
	}
	return result
}

// Get an IP address allocation histogram for all subnets of a particular
// address family.
func (r *RestAPI) GetAllSubnetsAllocationHistogram(ctx context.Context, params dhcp.GetAllSubnetsAllocationHistogramParams) middleware.Responder {
	if params.Family == 6 {
		msg := "IPv6 is not supported yet."
		log.WithField("msg", msg).Info("Rejecting request for all subnet allocation histogram")
		return dhcp.NewGetAllSubnetsAllocationHistogramUnprocessableEntity().WithPayload(&models.APIError{
			Message: &msg,
		})
	}
	if params.Family != 4 {
		msg := fmt.Sprintf("Unknown address family: %d", params.Family)
		log.WithField("msg", msg).Info("Rejecting request for all subnet allocation histogram")
		return dhcp.NewGetAllSubnetsAllocationHistogramUnprocessableEntity().WithPayload(&models.APIError{
			Message: &msg,
		})
	}
	histogramData, err := dbmodel.GetLeaseAllocationHistogramForAllIPv4Subnets(r.DB)
	if err != nil {
		msg := "Problem fetching histogram data for IPv4 subnets from the database."
		log.WithError(err).Warn(msg)
		return dhcp.NewGetAllSubnetsAllocationHistogramDefault(
			http.StatusInternalServerError,
		).
			WithPayload(&models.APIError{
				Message: &msg,
			})
	}
	buckets := convertHistogramBucketsToAPI(histogramData)
	legendMax := int64(1)
	if len(buckets) > 0 {
		// The chart layout requires that all the buckets be the same size, so any
		// bucket is suitable to determine how big the bucket size is.
		firstBucket := buckets[0]
		legendMax = findBucketSizeIPv4(firstBucket.BucketBottom, firstBucket.BucketTop)
	}
	histogram := models.LeaseHistogram{
		Buckets:   buckets,
		LegendMin: 0,
		LegendMax: legendMax,
	}
	rsp := dhcp.NewGetAllSubnetsAllocationHistogramOK().
		WithPayload(&histogram)
	return rsp
}

// Get an IP address allocation histogram for one particular subnet.
func (r *RestAPI) GetSubnetAllocationHistogram(ctx context.Context, params dhcp.GetSubnetAllocationHistogramParams) middleware.Responder {
	histogramData, err := dbmodel.GetLeaseAllocationHistogramForIPv4Subnet(r.DB, params.SubnetID)
	if err != nil {
		v4OnlyError := &dbmodel.ErrIPv4Only{}
		if errors.As(err, &v4OnlyError) {
			msg := fmt.Sprintf("Subnet ID %d is an IPv%d subnet, not an IPv4 subnet. This API only supports IPv4 subnets.", v4OnlyError.SubnetID, v4OnlyError.Family)
			log.WithFields(log.Fields{
				"msg":      msg,
				"subnetID": params.SubnetID,
			}).Info("Rejecting request for single subnet allocation histogram")
			return dhcp.NewGetSubnetAllocationHistogramDefault(http.StatusUnprocessableEntity).WithPayload(&models.APIError{
				Message: &msg,
			})
		}
		if errors.Is(err, pg.ErrNoRows) {
			msg := fmt.Sprintf("Subnet ID %d is not known to Stork.", params.SubnetID)
			log.WithFields(log.Fields{
				"msg":      msg,
				"subnetID": params.SubnetID,
			}).Info("Rejecting request for single subnet allocation histogram")
			return dhcp.NewGetSubnetAllocationHistogramNotFound().WithPayload(&models.APIError{
				Message: &msg,
			})
		}
		msg := fmt.Sprintf("Problem fetching histogram data for subnet with ID %d from DB", params.SubnetID)
		log.WithError(err).Warn(msg)
		return dhcp.NewGetSubnetAllocationHistogramDefault(http.StatusInternalServerError).WithPayload(&models.APIError{
			Message: &msg,
		})
	}
	buckets := convertHistogramBucketsToAPI(histogramData)
	legendMax := int64(1)
	if len(buckets) > 0 {
		// The chart layout requires that all the buckets be the same size, so any
		// bucket is suitable to determine how big the bucket size is.
		firstBucket := buckets[0]
		legendMax = findBucketSizeIPv4(firstBucket.BucketBottom, firstBucket.BucketTop)
	}
	histogram := models.LeaseHistogram{
		Buckets:   buckets,
		LegendMin: 0,
		LegendMax: legendMax,
	}
	rsp := dhcp.NewGetSubnetAllocationHistogramOK().
		WithPayload(&histogram)
	return rsp
}
