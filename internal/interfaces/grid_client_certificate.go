package interfaces

import (
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netapp/terraform-provider-netapp-storagegrid/internal/restclient"
	"github.com/netapp/terraform-provider-netapp-storagegrid/internal/utils"
)

// gridClientCertificatesAPI is the Grid Management API of the client certificates, relative to the version of the API.
const gridClientCertificatesAPI = "grid/client-certificates"

var clientCertificateIDRegexp = regexp.MustCompile(`^[0-9a-zA-Z-]+$`)

// IsClientCertificateID returns true if id looks like the id that StorageGRID assigns to a client certificate.
// The id is a part of the path of the requests, so anything else is not sent: a path like ../users/1 would
// address another object.
func IsClientCertificateID(id string) bool {
	return clientCertificateIDRegexp.MatchString(id)
}

// clientCertificatePath returns the path of a client certificate, and reports an error if id is not a valid id.
func clientCertificatePath(errorHandler *utils.ErrorHandler, id string) (string, error) {
	if !IsClientCertificateID(id) {
		return "", errorHandler.MakeAndReportError("invalid grid_client_certificate id", fmt.Sprintf("%q is not a valid grid_client_certificate id", id))
	}
	return gridClientCertificatesAPI + "/" + id, nil
}

// ClientCertificateGetDataModel describes a client certificate returned by StorageGRID.
// StorageGRID leaves out the fields that are not set, or sets them to null: they are nil.
type ClientCertificateGetDataModel struct {
	ID              string  `mapstructure:"id"`
	DisplayName     string  `mapstructure:"displayName"`
	PublicKey       *string `mapstructure:"publicKey"`
	AllowPrometheus *bool   `mapstructure:"allowPrometheus"`
}

// ClientCertificateDataSourceFilterModel describes the filter for listing client certificates.
// StorageGRID has no generic query filter: the filter is applied on the list returned by the API.
type ClientCertificateDataSourceFilterModel struct {
	DisplayName string `mapstructure:"displayName"`
}

// GetClientCertificateByID gets grid_client_certificate info by ID. It returns nil, with no error, if it does not exist.
func GetClientCertificateByID(errorHandler *utils.ErrorHandler, r *restclient.RestClient, id string) (*ClientCertificateGetDataModel, error) {
	api, err := clientCertificatePath(errorHandler, id)
	if err != nil {
		return nil, err
	}
	statusCode, response, err := r.GetNilOrObject(api, nil)
	if err != nil {
		return nil, errorHandler.MakeAndReportError("error reading grid_client_certificate info", fmt.Sprintf("error on GET %s: %s, statusCode %d", api, err, statusCode))
	}
	if response == nil {
		return nil, nil
	}

	var data ClientCertificateGetDataModel
	if err := decode(response, &data); err != nil {
		return nil, errorHandler.MakeAndReportError(fmt.Sprintf("failed to decode response from GET %s", api),
			fmt.Sprintf("error: %s, statusCode %d, response %#v", err, statusCode, response))
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read grid_client_certificate: %#v", data))
	return &data, nil
}

// GetClientCertificateByDisplayName gets grid_client_certificate info by display name.
// An error is reported unless exactly one client certificate has this display name.
func GetClientCertificateByDisplayName(errorHandler *utils.ErrorHandler, r *restclient.RestClient, displayName string) (*ClientCertificateGetDataModel, error) {
	found, err := GetAllClientCertificates(errorHandler, r, &ClientCertificateDataSourceFilterModel{DisplayName: displayName})
	if err != nil {
		return nil, err
	}
	switch len(found) {
	case 0:
		return nil, errorHandler.MakeAndReportError("grid_client_certificate not found", fmt.Sprintf("no grid_client_certificate with display_name %q", displayName))
	case 1:
		return &found[0], nil
	}
	return nil, errorHandler.MakeAndReportError("grid_client_certificate is not unique", fmt.Sprintf("%d grid_client_certificates have the display_name %q", len(found), displayName))
}

// GetAllClientCertificates gets grid_client_certificate info for all client certificates matching a filter.
func GetAllClientCertificates(errorHandler *utils.ErrorHandler, r *restclient.RestClient, filter *ClientCertificateDataSourceFilterModel) ([]ClientCertificateGetDataModel, error) {
	api := gridClientCertificatesAPI
	// GetAllObjects follows the pagination of the API (limit and marker)
	statusCode, response, err := r.GetAllObjects(api, nil)
	if err != nil {
		return nil, errorHandler.MakeAndReportError("error reading grid_client_certificates info", fmt.Sprintf("error on GET %s: %s, statusCode %d", api, err, statusCode))
	}

	var data []ClientCertificateGetDataModel
	for _, info := range response {
		var record ClientCertificateGetDataModel
		if err := decode(info, &record); err != nil {
			return nil, errorHandler.MakeAndReportError(fmt.Sprintf("failed to decode response from GET %s", api),
				fmt.Sprintf("error: %s, statusCode %d, info %#v", err, statusCode, info))
		}
		if filter != nil && filter.DisplayName != "" && record.DisplayName != filter.DisplayName {
			continue
		}
		data = append(data, record)
	}
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("Read grid_client_certificates: %#v", data))
	return data, nil
}
