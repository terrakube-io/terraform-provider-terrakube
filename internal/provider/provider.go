// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/providervalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	terrakube "github.com/terrakube-io/terrakube-go"
)

// Ensure TerrakubeProvider satisfies various provider interfaces.
var (
	_ provider.Provider                       = &TerrakubeProvider{}
	_ provider.ProviderWithEphemeralResources = &TerrakubeProvider{}
	_ provider.ProviderWithConfigValidators   = &TerrakubeProvider{}
)

// TerrakubeProvider defines the provider implementation.
type TerrakubeProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// TerrakubeProviderModel maps provider schema data to a Go type.
type TerrakubeProviderModel struct {
	Endpoint                             types.String `tfsdk:"endpoint"`
	Token                                types.String `tfsdk:"token"`
	IdentityTokenEnvironmentVariableName types.String `tfsdk:"identity_token_environment_variable_name"`
	InsecureHttpClient                   types.Bool   `tfsdk:"insecure_http_client"`
}

// TerrakubeConnectionData is the provider data handed to every resource and data source.
// Client is the shared terrakube-go client.
type TerrakubeConnectionData struct {
	Client *terrakube.Client
}

// newTerrakubeClient builds the API client shared by all resources and data sources.
func newTerrakubeClient(endpoint, token string, insecure bool, version string) (*terrakube.Client, error) {
	opts := []terrakube.Option{
		terrakube.WithEndpoint(endpoint),
		terrakube.WithToken(token),
		terrakube.WithUserAgent("terraform-provider-terrakube/" + version),
	}
	if insecure {
		opts = append(opts, terrakube.WithInsecureTLS())
	}
	return terrakube.NewClient(opts...)
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &TerrakubeProvider{
			version: version,
		}
	}
}

func (p *TerrakubeProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "terrakube"
	resp.Version = p.version
}

func (p *TerrakubeProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Optional:    true,
				Description: "Terrakube API Endpoint. Example: https://terrakube-api.minikube.net, can also be specified with environment variable `TERRAKUBE_ENDPOINT`.",
			},
			"token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Access Token generated in Terrakube UI (https://docs.terrakube.io/user-guide/organizations/api-tokens), can also be specificed with environment variable `TERRAKUBE_TOKEN`.",
			},
			"identity_token_environment_variable_name": schema.StringAttribute{
				Optional: true,
				Description: "Name of an environment variable holding an OIDC token from an identity provider that a Terrakube " +
					"federated credential trusts, such as a token a GitHub Actions or GitLab CI job requests. The provider sends " +
					"that token instead of an API token, so a pipeline needs no long-lived secret. When set, the token is read only " +
					"from this variable: `token` and `TERRAKUBE_TOKEN` are not used, and setting `token` as well is an error.",
				Validators: []validator.String{environmentVariableNameValidator{}},
			},
			"insecure_http_client": schema.BoolAttribute{
				Optional:    true,
				Description: "Disable https certificate validation, default is `false`.",
			},
		},
	}
}

// ConfigValidators runs at terraform validate, and again with known values before Configure.
func (p *TerrakubeProvider) ConfigValidators(_ context.Context) []provider.ConfigValidator {
	return []provider.ConfigValidator{
		// The error is on the first path, so Terraform quotes that line of the configuration, not the token.
		providervalidator.Conflicting(path.MatchRoot("identity_token_environment_variable_name"), path.MatchRoot("token")),
	}
}

func (p *TerrakubeProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Retrieving provider data from configuration")

	var config TerrakubeProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.Endpoint.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Unknown Terrakube API Host",
			"The provider cannot create the Terrakube API client as there is an unknown configuration value for the Terrakube API host. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the TERRAKUBE_ENDPOINT environment variable.",
		)
	}

	if config.Token.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Unknown Terrakube API token",
			"The provider cannot create the Terrakube API client as there is an unknown configuration value for the Terrakube API token. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the TERRAKUBE_TOKEN environment variable.",
		)
	}

	if config.IdentityTokenEnvironmentVariableName.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("identity_token_environment_variable_name"),
			"Unknown Terrakube identity token environment variable",
			"The provider cannot create the Terrakube API client as there is an unknown configuration value for the name of "+
				"the identity token environment variable. Set the name statically in the configuration.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Default values to environment variables, but override
	// with Terraform configuration value if set.

	endpoint := os.Getenv("TERRAKUBE_ENDPOINT")
	token := os.Getenv("TERRAKUBE_TOKEN")
	insecureHttpClient := false

	if !config.Endpoint.IsNull() {
		endpoint = config.Endpoint.ValueString()
	}

	if !config.Token.IsNull() {
		token = config.Token.ValueString()
	}

	useIdentityToken := !config.IdentityTokenEnvironmentVariableName.IsNull()
	if useIdentityToken {
		// CI often writes a token from a file, with a trailing newline.
		token = strings.TrimSpace(os.Getenv(config.IdentityTokenEnvironmentVariableName.ValueString()))
	}

	if !config.InsecureHttpClient.IsNull() {
		insecureHttpClient = config.InsecureHttpClient.ValueBool()
	}

	// If any of the expected configurations are missing, return
	// errors with provider-specific guidance.

	if endpoint == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Missing Terrakube API Host",
			"The provider cannot create the Terrakube API client as there is a missing or empty value for the Terrakube API host. "+
				"Set the host value in the configuration or use the TERRAKUBE_ENDPOINT environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	switch {
	case useIdentityToken && token == "":
		resp.Diagnostics.AddAttributeError(
			path.Root("identity_token_environment_variable_name"),
			"Missing Terrakube API Token",
			"The provider cannot create the Terrakube API client as the environment variable named by "+
				"identity_token_environment_variable_name is unset or empty. Set it to an OIDC token from an identity "+
				"provider that a Terrakube federated credential trusts, such as one a GitHub Actions or GitLab CI job requests.",
		)
	case useIdentityToken && !compactJWT.MatchString(token):
		resp.Diagnostics.AddAttributeError(
			path.Root("identity_token_environment_variable_name"),
			"Invalid Terrakube identity token",
			"The provider cannot create the Terrakube API client as the environment variable named by "+
				"identity_token_environment_variable_name does not hold a JWT, three base64url segments separated by dots. "+
				"Check that it names the variable that holds the OIDC token. The value is not shown in case it is a secret.",
		)
	case token == "":
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Missing Terrakube API Token",
			"The provider cannot create the Terrakube API client as there is a missing or empty value for the Terrakube API token. "+
				"Set the token value in the configuration or use the TERRAKUBE_TOKEN environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	client, err := newTerrakubeClient(endpoint, token, insecureHttpClient, p.version)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to create Terrakube API client",
			"The provider cannot create the Terrakube API client: "+err.Error(),
		)
		return
	}

	connection := &TerrakubeConnectionData{Client: client}

	resp.DataSourceData = connection
	resp.ResourceData = connection
	resp.EphemeralResourceData = connection

	ctx = tflog.SetField(ctx, "terrakube_endpoint", endpoint)
	ctx = tflog.SetField(ctx, "terrakube_token", token)
	ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "terrakube_token")

	tflog.Info(ctx, "Creating Terrakube client information", map[string]any{"success": true})
}

func (p *TerrakubeProvider) EphemeralResources(_ context.Context) []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{
		NewOutputEphemeralResource,
	}
}

func (p *TerrakubeProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewModuleResource,
		NewRegistryProviderResource,
		NewRegistryProviderVersionResource,
		NewRegistryProviderImplementationResource,
		NewOrganizationResource,
		NewOrganizationTemplateResource,
		NewOrganizationTagResource,
		NewOrganizationVariableResource,
		NewTeamResource,
		NewTeamTokenResource,
		NewWorkspaceCliResource,
		NewWorkspaceTagResource, NewProjectTagResource,
		NewWorkspaceVariableResource,
		NewWorkspaceVcsResource,
		NewWorkspaceWebhookV2Resource,
		NewWorkspaceWebhookEventResource,
		NewVcsResource,
		NewWorkspaceScheduleResource,
		NewWorkspaceRunTriggerResource,
		NewCollectionResource,
		NewCollectionItemResource,
		NewCollectionReferenceResource,
		NewAgentResource,
		NewWorkspaceAccessResource,
		NewSshResource,
		NewFederatedCredentialResource,
		NewFederatedCredentialClaimResource,
		NewProjectResource,
		NewProviderSigningKeyResource,
		NewAnnouncementResource,
		NewDefaultAgentResource, NewDefaultProjectResource,
		NewProjectAccessResource,
		NewOrganizationNotificationConfigurationResource,
		NewWorkspaceNotificationConfigurationResource,
		NewPolicySetResource,
		NewPolicySetParameterResource,
		NewPolicyAttachmentResource,
		NewPolicyExemptionResource,
	}
}

func (p *TerrakubeProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewOrganizationDataSource,
		NewOrganizationTemplateDataSource,
		NewOrganizationTagDataSource,
		NewWorkspaceTagDataSource, NewProjectTagDataSource,
		NewVcsDataSource,
		NewSshDataSource,
		NewWorkspaceDataSource,
		NewOutputDataSource,
		NewTeamDataSource,
		NewFederatedCredentialDataSource,
		NewProjectDataSource,
		NewNotificationConfigurationDataSource,
		NewSelfHostedAgentDataSource,
		NewCollectionDataSource,
		NewCollectionItemDataSource,
		NewProjectAccessDataSource,
		NewWorkspaceAccessDataSource,
		NewWorkspaceScheduleDataSource,
		NewWorkspaceRunTriggerDataSource,
		NewOrganizationVariableDataSource,
		NewWorkspaceVariableDataSource,
		NewModuleDataSource,
		NewRegistryProviderDataSource,
		NewPolicySetDataSource,
		NewPolicySetParameterDataSource,
		NewPolicyAttachmentDataSource,
		NewPolicyExemptionDataSource,
	}
}
