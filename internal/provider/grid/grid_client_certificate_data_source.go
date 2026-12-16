package grid

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netapp/terraform-provider-netapp-storagegrid/internal/interfaces"
	"github.com/netapp/terraform-provider-netapp-storagegrid/internal/provider/connection"
	"github.com/netapp/terraform-provider-netapp-storagegrid/internal/utils"
)

// clientCertificateIDFormat is the format of the id of a client certificate.
var clientCertificateIDFormat = regexp.MustCompile(`^[0-9a-zA-Z-]+$`)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &ClientCertificateDataSource{}

// NewClientCertificateDataSource is a helper function to simplify the provider implementation.
func NewClientCertificateDataSource() datasource.DataSource {
	return &ClientCertificateDataSource{
		config: connection.ResourceOrDataSourceConfig{
			Name: "grid_client_certificate",
		},
	}
}

// ClientCertificateDataSource defines the data source implementation.
type ClientCertificateDataSource struct {
	config connection.ResourceOrDataSourceConfig
}

// ClientCertificateDataSourceModel describes the data source data model.
type ClientCertificateDataSourceModel struct {
	CxProfileName   types.String `tfsdk:"cx_profile_name"`
	CertificateID   types.String `tfsdk:"certificate_id"`
	DisplayName     types.String `tfsdk:"display_name"`
	PublicKey       types.String `tfsdk:"public_key"`
	AllowPrometheus types.Bool   `tfsdk:"allow_prometheus"`
}

// ClientCertificateDataSourceItemModel describes a client certificate as returned by the data source,
// without the connection profile.
type ClientCertificateDataSourceItemModel struct {
	CertificateID   types.String `tfsdk:"certificate_id"`
	DisplayName     types.String `tfsdk:"display_name"`
	PublicKey       types.String `tfsdk:"public_key"`
	AllowPrometheus types.Bool   `tfsdk:"allow_prometheus"`
}

// newClientCertificateDataSourceItem converts a client certificate returned by StorageGRID.
// What StorageGRID does not return is null.
func newClientCertificateDataSourceItem(cert *interfaces.ClientCertificateGetDataModel) ClientCertificateDataSourceItemModel {
	item := ClientCertificateDataSourceItemModel{
		CertificateID:   types.StringValue(cert.ID),
		DisplayName:     types.StringValue(cert.DisplayName),
		PublicKey:       types.StringPointerValue(cert.PublicKey),
		AllowPrometheus: types.BoolPointerValue(cert.AllowPrometheus),
	}
	if cert.PublicKey != nil && *cert.PublicKey == "" {
		item.PublicKey = types.StringNull()
	}
	return item
}

// clientCertificateDataSourceAttributes returns the computed attributes that describe a client certificate.
func clientCertificateDataSourceAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"public_key": schema.StringAttribute{
			MarkdownDescription: "X.509 client certificate in PEM-encoding.",
			Computed:            true,
		},
		"allow_prometheus": schema.BoolAttribute{
			MarkdownDescription: "Whether the external monitoring tool can access Prometheus metrics.",
			Computed:            true,
		},
	}
}

// Metadata returns the data source type name.
func (d *ClientCertificateDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.config.Name
}

// Schema defines the schema for the data source.
func (d *ClientCertificateDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attributes := clientCertificateDataSourceAttributes()
	attributes["cx_profile_name"] = schema.StringAttribute{
		MarkdownDescription: "Connection profile name. The profile must be a grid profile, without `account_id`.",
		Required:            true,
	}
	attributes["certificate_id"] = schema.StringAttribute{
		MarkdownDescription: "ID of the client certificate assigned by StorageGRID. Set `certificate_id` or `display_name`.",
		Optional:            true,
		Computed:            true,
		Validators: []validator.String{
			stringvalidator.RegexMatches(clientCertificateIDFormat, "must be a valid client certificate id"),
		},
	}
	attributes["display_name"] = schema.StringAttribute{
		MarkdownDescription: "A display name for the client certificate configuration. Set `display_name` or `certificate_id`. The display name does not have to be unique: the data source fails when several client certificates have the same display name; use `certificate_id` then.",
		Optional:            true,
		Computed:            true,
		Validators: []validator.String{
			stringvalidator.LengthAtLeast(1),
			stringvalidator.ExactlyOneOf(path.MatchRoot("certificate_id")),
		},
	}
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "Reads a client certificate of StorageGRID, by its display name or by its certificate ID, with the Grid Management API.",
		Attributes:          attributes,
	}
}

// Configure adds the provider configured client to the data source.
func (d *ClientCertificateDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}
	config, ok := req.ProviderData.(*connection.Config)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *connection.Config, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	d.config.ProviderConfig = config
}

// Read refreshes the Terraform state with the latest data.
func (d *ClientCertificateDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data ClientCertificateDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	errorHandler := utils.NewErrorHandler(ctx, &resp.Diagnostics)
	// we need to defer setting the client until we can read the connection profile name
	client, err := connection.GetRestClient(errorHandler, d.config, data.CxProfileName)
	if err != nil {
		// error reporting done inside GetRestClient
		return
	}

	var cert *interfaces.ClientCertificateGetDataModel
	if !data.CertificateID.IsNull() && !data.CertificateID.IsUnknown() {
		cert, err = interfaces.GetClientCertificateByID(errorHandler, client, data.CertificateID.ValueString())
		if err != nil {
			// error reporting done inside GetClientCertificateByID
			return
		}
		if cert == nil {
			_ = errorHandler.MakeAndReportError("grid_client_certificate not found", fmt.Sprintf("no grid_client_certificate with id %s", data.CertificateID.ValueString()))
			return
		}
	} else {
		cert, err = interfaces.GetClientCertificateByDisplayName(errorHandler, client, data.DisplayName.ValueString())
		if err != nil {
			// error reporting done inside GetClientCertificateByDisplayName
			return
		}
	}

	item := newClientCertificateDataSourceItem(cert)
	data.CertificateID = item.CertificateID
	data.DisplayName = item.DisplayName
	data.PublicKey = item.PublicKey
	data.AllowPrometheus = item.AllowPrometheus

	// Write logs using the tflog package
	// Documentation: https://terraform.io/plugin/log
	tflog.Debug(errorHandler.Ctx, fmt.Sprintf("read a data source: %s", cert.ID))

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
