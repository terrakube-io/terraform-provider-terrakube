package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	terrakube "github.com/terrakube-io/terrakube-go"
)

var (
	_ ephemeral.EphemeralResource              = &OutputEphemeralResource{}
	_ ephemeral.EphemeralResourceWithConfigure = &OutputEphemeralResource{}
)

// OutputEphemeralResource reads the outputs of a workspace like the terrakube_output data source,
// without saving them in the plan or the state.
type OutputEphemeralResource struct {
	client *terrakube.Client
}

func NewOutputEphemeralResource() ephemeral.EphemeralResource {
	return &OutputEphemeralResource{}
}

func (e *OutputEphemeralResource) Configure(_ context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	e.client = configuredClient(req.ProviderData, &resp.Diagnostics, "Output Ephemeral Resource")
}

func (e *OutputEphemeralResource) Metadata(_ context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_output"
}

func (e *OutputEphemeralResource) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads the outputs of a workspace, like the `terrakube_output` data source, but " +
			"Terraform does not save them in the plan or the state. Use it to pass a sensitive output to a " +
			"provider configuration or a write-only argument. Terraform reads the outputs while it plans as well " +
			"as when it applies, so the workspace must already exist when you plan: a workspace created in the " +
			"same run is not found. Needs Terraform 1.10 or OpenTofu 1.11 or later; passing the value to a " +
			"write-only argument, as in the example, needs Terraform 1.11.",
		Attributes: map[string]schema.Attribute{
			"workspace": schema.StringAttribute{
				Required:    true,
				Description: "Name of the workspace.",
			},
			"organization": schema.StringAttribute{
				Required:    true,
				Description: "Name of the organization the workspace belongs to.",
			},
			"values": schema.DynamicAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "Every output of the workspace, keyed by name. Null while the workspace has no outputs.",
			},
			"nonsensitive_values": schema.DynamicAttribute{
				Computed:    true,
				Description: "The outputs not marked sensitive, keyed by name. Null while the workspace has no outputs.",
			},
		},
	}
}

func (e *OutputEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var data OutputDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.Values, data.NonSensitiveValues = readWorkspaceOutputs(ctx, e.client, data.Organization.ValueString(), data.Workspace.ValueString(), &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
