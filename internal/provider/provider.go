package provider

import (
	"context"
	"os"
	"time"

	"github.com/atlassian/terraform-provider-atlassian-operations/internal/dto"
	"github.com/atlassian/terraform-provider-atlassian-operations/internal/provider/dataModels"
	"github.com/atlassian/terraform-provider-atlassian-operations/internal/provider/schemaAttributes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ provider.Provider = &atlassianOpsProvider{}
)

// New is a helper function to simplify provider server and testing implementation.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &atlassianOpsProvider{
			version: version,
		}
	}
}

// atlassianOpsProvider is the provider implementation.
type atlassianOpsProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and run locally, and "test" when running acceptance
	// testing.
	version string
}

// Metadata returns the provider type name.
func (p *atlassianOpsProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "atlassian-operations"
	resp.Version = p.version
}

// Schema defines the provider-level schema for configuration data.
func (p *atlassianOpsProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Jira Service Management Operations and Compass Operations: teams, schedules, rotations, escalations, " +
			"routing rules, alert and notification policies, integrations, heartbeats and maintenance windows.",
		Attributes: schemaAttributes.ProviderAttributes,
	}
}

// Configure prepares an atlassian-operations API clientConfiguration for data sources and resources.
func (p *atlassianOpsProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring atlassian-operations provider")

	// Retrieve provider data from configuration
	var config dataModels.AtlassianOpsProviderTfModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.ApiRetryCount.IsUnknown() {
		config.ApiRetryCount = types.Int32Value(3)
	}

	if config.ApiRetryWait.IsUnknown() {
		config.ApiRetryWait = types.Int32Value(5)
	}

	if config.ApiRetryWaitMax.IsUnknown() {
		config.ApiRetryWaitMax = types.Int32Value(20)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	isStaging := os.Getenv("ATLASSIAN_OPS_STAGING") == "1"

	productType := os.Getenv("ATLASSIAN_OPS_PRODUCT_TYPE")
	cloudId := os.Getenv("ATLASSIAN_OPS_CLOUD_ID")
	domainName := os.Getenv("ATLASSIAN_OPS_DOMAIN_NAME")
	emailAddress := os.Getenv("ATLASSIAN_OPS_API_EMAIL_ADDRESS")
	if emailAddress == "" {
		emailAddress = os.Getenv("ATLASSIAN_OPS_API_USERNAME")
	}
	orgAdminToken := os.Getenv("ATLASSIAN_OPS_API_ORG_ADMIN_TOKEN")
	token := os.Getenv("ATLASSIAN_OPS_API_TOKEN")
	teamsToken := os.Getenv("ATLASSIAN_OPS_API_TEAMS_TOKEN")

	if productType == "" {
		if config.ProductType.IsNull() {
			productType = "jira-service-desk"
		} else {
			productType = config.ProductType.ValueString()
		}
	}

	if cloudId == "" {
		if config.CloudId.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("cloud_id"),
				"Invalid cloud instance ID",
				"The provider cannot create the atlassian-operations API clientConfiguration as there is a null / an empty configuration value for the cloudId.",
			)
		} else {
			cloudId = config.CloudId.ValueString()
		}
	}

	if domainName == "" {
		if config.DomainName.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("domain_name"),
				"Unknown domain name",
				"The provider cannot create the atlassian-operations API clientConfiguration as there is an unknown configuration value for the domain_name. ",
			)
		} else {
			domainName = config.DomainName.ValueString()
		}
	}

	if emailAddress == "" {
		if config.EmailAddress.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("email_address"),
				"Unknown atlassian-operations API EmailAddress",
				"The provider cannot create the atlassian-operations API clientConfiguration as there is an unknown configuration value for the atlassian-operations API email_address. ",
			)
		} else {
			emailAddress = config.EmailAddress.ValueString()
		}
	}

	if token == "" {
		if config.Token.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("token"),
				"Unknown atlassian-operations API Token",
				"The provider cannot create the atlassian-operations API clientConfiguration as there is an unknown configuration value for the atlassian-operations API token. ",
			)
		} else {
			token = config.Token.ValueString()
		}
	}

	// Optional second token for the Teams APIs; GetTeamsToken falls back to token when it stays empty.
	if teamsToken == "" && !config.TeamsToken.IsNull() {
		teamsToken = config.TeamsToken.ValueString()
	}

	if orgAdminToken == "" {
		if config.OrgAdminToken.IsNull() && productType != "jira-service-desk" {
			resp.Diagnostics.AddAttributeError(
				path.Root("org_admin_token"),
				"Missing atlassian-operations API OrgAdminToken",
				"The provider cannot create the atlassian-operations API clientConfiguration because org_admin_token is not set. "+
					"org_admin_token (or ATLASSIAN_OPS_API_ORG_ADMIN_TOKEN) is required for product_type = \"compass\".",
			)
		} else {
			orgAdminToken = config.OrgAdminToken.ValueString()
		}
	}

	// auth_type: environment variable first (like every setting here), then the configuration value, then the
	// default; see resolveAuthType for the normalisation of the values.
	authType, err := resolveAuthType(os.Getenv("ATLASSIAN_OPS_AUTH_TYPE"), config.AuthType.ValueString(), emailAddress)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("auth_type"), "Invalid auth_type value", err.Error())
		return
	}

	ctx = tflog.SetField(ctx, "atlassian-operations_product_type", productType)
	ctx = tflog.SetField(ctx, "atlassian-operations_cloud_id", cloudId)
	ctx = tflog.SetField(ctx, "atlassian-operations_domain_name", domainName)
	ctx = tflog.SetField(ctx, "atlassian-operations_email_address", emailAddress)
	ctx = tflog.SetField(ctx, "atlassian-operations_org_admin_token", orgAdminToken)
	ctx = tflog.SetField(ctx, "atlassian-operations_token", token)
	ctx = tflog.SetField(ctx, "atlassian-operations_teams_token", teamsToken)
	ctx = tflog.SetField(ctx, "atlassian-operations_auth_type", authType)
	ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "atlassian-operations_token")
	ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "atlassian-operations_teams_token")
	ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "atlassian-operations_org_admin_token")

	tflog.Debug(ctx, "Creating atlassian-operations clientConfiguration")

	// Create a new atlassian-operations clientConfiguration using the configuration values
	client := dto.NewAtlassianOpsProviderModel(
		productType,
		cloudId,
		domainName,
		emailAddress,
		token,
		teamsToken,
		orgAdminToken,
		authType,
		int(config.ApiRetryCount.ValueInt32()),
		time.Duration(config.ApiRetryWait.ValueInt32())*time.Second,
		time.Duration(config.ApiRetryWaitMax.ValueInt32())*time.Second,
		isStaging,
	)

	// Make the atlassian-operations clientConfiguration available during DataSource and Resource
	// type Configure methods.
	resp.DataSourceData = client
	resp.ResourceData = client

	tflog.Info(ctx, "Configured atlassian-operations clientConfiguration", map[string]any{"success": true})
}

// DataSources defines the data sources implemented in the provider.
func (p *atlassianOpsProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewUserDataSource,
		NewTeamDataSource,
		NewScheduleDataSource,
	}
}

// Resources defines the resources implemented in the provider.
func (p *atlassianOpsProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewScheduleRotationResource,
		NewScheduleResource,
		NewTeamResource,
		NewEscalationResource,
		NewEmailIntegrationResource,
		NewApiIntegrationResource,
		NewRoutingRuleResource,
		NewNotificationRuleResource,
		NewUserContactResource,
		NewAlertPolicyResource,
		NewPolicyOrderingResource,
		NewCustomRoleResource,
		NewNotificationPolicyResource,
		NewHeartbeatResource,
		NewIntegrationActionResource,
		NewServiceResource,
		NewMaintenanceResource,
	}
}
