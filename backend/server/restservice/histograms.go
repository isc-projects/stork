package restservice

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-openapi/runtime/middleware"
	log "github.com/sirupsen/logrus"

	dbmodel "isc.org/stork/server/database/model"
	"isc.org/stork/server/gen/models"
	dhcp "isc.org/stork/server/gen/restapi/operations/d_h_c_p"
)

func convertHistogramToAPI(fromModel []dbmodel.LeaseHistogramBucket) []*models.LeaseHistogramBucket {
	result := make([]*models.LeaseHistogramBucket, 0, len(fromModel))
	for _, modelBucket := range fromModel {
		apiBucket := models.LeaseHistogramBucket{
			Bucket:           int64(modelBucket.Bucket),
			BucketBottom:     modelBucket.BucketBottom,
			BucketTop:        modelBucket.BucketTop,
			Frequency:        int64(modelBucket.Frequency),
			FrequencyPercent: modelBucket.FrequencyPercent,
		}
		result = append(result, &apiBucket)
	}
	return result
}

func (r *RestAPI) GetAllSubnetsAllocationHistogram(ctx context.Context, params dhcp.GetAllSubnetsAllocationHistogramParams) middleware.Responder {
	if params.Family == 6 {
		msg := "IPv6 is not supported yet."
		return dhcp.NewGetAllSubnetsAllocationHistogramUnprocessableEntity().WithPayload(&models.APIError{
			Message: &msg,
		})
	}
	if params.Family != 4 {
		msg := fmt.Sprintf("Unknown address family: %d", params.Family)
		return dhcp.NewGetAllSubnetsAllocationHistogramUnprocessableEntity().WithPayload(&models.APIError{
			Message: &msg,
		})
	}
	histogram, err := dbmodel.GetLeaseAllocationHistogramForAllIPv4Subnets(r.DB)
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
	rsp := dhcp.NewGetAllSubnetsAllocationHistogramOK().
		WithPayload(convertHistogramToAPI(histogram))
	return rsp
}

func (r *RestAPI) GetSubnetAllocationHistogram(ctx context.Context, params dhcp.GetSubnetAllocationHistogramParams) middleware.Responder {
	family, err := dbmodel.GetSubnetAddressFamily(r.DB, params.SubnetID)
	if err != nil {
		msg := fmt.Sprintf("Problem fetching address family for subnet with ID %d from DB", params.SubnetID)
		log.WithError(err).Warn(msg)
		return dhcp.NewGetSubnetAllocationHistogramDefault(http.StatusInternalServerError).WithPayload(&models.APIError{
			Message: &msg,
		})
	}
	if family != 4 {
		msg := fmt.Sprintf("Subnet ID %d is an IPv%d subnet. This API only supports IPv4 subnets.", params.SubnetID, family)
		return dhcp.NewGetSubnetAllocationHistogramDefault(http.StatusUnprocessableEntity).WithPayload(&models.APIError{
			Message: &msg,
		})
	}
	histogram, err := dbmodel.GetLeaseAllocationHistogramForIPv4Subnet(r.DB, params.SubnetID)
	if err != nil {
		msg := fmt.Sprintf("Problem fetching histogram data for subnet with ID %d from DB", params.SubnetID)
		log.WithError(err).Warn(msg)
		return dhcp.NewGetSubnetAllocationHistogramDefault(http.StatusInternalServerError).WithPayload(&models.APIError{
			Message: &msg,
		})
	}
	rsp := dhcp.NewGetSubnetAllocationHistogramOK().
		WithPayload(convertHistogramToAPI(histogram))
	return rsp
}
