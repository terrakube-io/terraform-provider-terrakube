package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	terrakube "github.com/terrakube-io/terrakube-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &OrganizationResource{}
var _ resource.ResourceWithImportState = &OrganizationResource{}
var _ resource.ResourceWithIdentity = &OrganizationResource{}

type OrganizationResource struct {
	client *terrakube.Client
}

type OrganizationResourceModel struct {
	PRApplyMinRequirement   types.String `tfsdk:"pr_apply_min_requirement"`
	ManagedInCodeRepository types.String `tfsdk:"managed_in_code_repository"`
	ManagedInCodeMode       types.String `tfsdk:"managed_in_code_mode"`
	ProjectLandingTab       types.String `tfsdk:"project_landing_tab"`
	ID                      types.String `tfsdk:"id"`
	Name                    types.String `tfsdk:"name"`
	Description             types.String `tfsdk:"description"`
	ExecutionMode           types.String `tfsdk:"execution_mode"`
	Icon                    types.String `tfsdk:"icon"`
}

func NewOrganizationResource() resource.Resource {
	return &OrganizationResource{}
}

func (r *OrganizationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization"
}

func (r *OrganizationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Creates an Organization on Terrakube instance.",

		Attributes: map[string]schema.Attribute{
			"pr_apply_min_requirement": schema.StringAttribute{Optional: true, Computed: true, Description: "Minimum PR apply permission, WRITE or APPROVED. The stricter organization or webhook setting wins. Requires Terrakube 2.35 or later."},

			"managed_in_code_repository": schema.StringAttribute{Optional: true, Description: "HTTP or HTTPS repository that manages this organization. Requires Terrakube 2.35 or later."},
			"managed_in_code_mode":       schema.StringAttribute{Optional: true, Description: "Use warn or readonly for changes outside the repository. Requires Terrakube 2.35 or later."},
			"project_landing_tab":        schema.StringAttribute{Optional: true, Description: "Default landing tab for projects. Requires Terrakube 2.35 or later."},

			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Organization Id",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Organization name",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Organization description",
			},
			"execution_mode": schema.StringAttribute{
				Required:    true,
				Description: "Select default execution mode for the organization (remote or local)",
			},
			"icon": schema.StringAttribute{
				Optional:    true,
				Description: "Organization icon in format name:color",
			},
		},
	}
}

func (r *OrganizationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics, "Organization Resource")
}

func (r *OrganizationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan OrganizationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.createString("name", plan.Name)
	attributes.createString("managedInCodeRepository", plan.ManagedInCodeRepository)
	attributes.createString("managedInCodeMode", plan.ManagedInCodeMode)
	attributes.createString("projectLandingTab", plan.ProjectLandingTab)
	attributes.createString("prApplyMinRequirement", plan.PRApplyMinRequirement)
	attributes.createString("description", plan.Description)
	attributes.createString("executionMode", plan.ExecutionMode)
	attributes.createString("icon", plan.Icon)

	organization, err := r.client.Organizations.CreateFields(ctx, terrakube.Patch{Attributes: attributes})
	if err != nil {
		reportClientError(&resp.Diagnostics, "creating organization", err)
		return
	}

	plan.ID = types.StringValue(organization.ID)
	setOrganizationState(&plan, organization)

	tflog.Info(ctx, "Organization Resource Created", map[string]any{"success": true})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(organizationResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *OrganizationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state OrganizationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Set the identity before anything can remove the resource: the framework rejects a read
	// that ends without one, also when the resource is gone.
	resp.Diagnostics.Append(organizationResourceIdentity.set(ctx, req.State, resp.Identity)...)

	organization, err := r.client.Organizations.Get(ctx, state.ID.ValueString())
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Organization not found, removing from state", map[string]any{"id": state.ID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading organization", err)
		return
	}

	state.ID = types.StringValue(organization.ID)
	setOrganizationState(&state, organization)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(organizationResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *OrganizationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan OrganizationResourceModel
	var state OrganizationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.updateString("name", plan.Name, state.Name)
	attributes.updateString("managedInCodeRepository", plan.ManagedInCodeRepository, state.ManagedInCodeRepository)
	attributes.updateString("managedInCodeMode", plan.ManagedInCodeMode, state.ManagedInCodeMode)
	attributes.updateString("projectLandingTab", plan.ProjectLandingTab, state.ProjectLandingTab)
	attributes.updateString("prApplyMinRequirement", plan.PRApplyMinRequirement, state.PRApplyMinRequirement)
	attributes.updateString("description", plan.Description, state.Description)
	attributes.updateString("executionMode", plan.ExecutionMode, state.ExecutionMode)
	attributes.updateString("icon", plan.Icon, state.Icon)

	id := state.ID.ValueString()
	organization, err := r.client.Organizations.UpdateFields(ctx, id, terrakube.Patch{Attributes: attributes})
	if patchFailed(err) {
		reportClientError(&resp.Diagnostics, "updating organization", err)
		return
	}

	organization, err = readAfterPatch(organization, func() (*terrakube.Organization, error) {
		return r.client.Organizations.Get(ctx, id)
	})
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading organization after update", err)
		return
	}

	plan.ID = types.StringValue(id)
	setOrganizationState(&plan, organization)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(organizationResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

// Delete disables the organization, since Terrakube cannot delete one, and renames it so the
// name can be used again.
func (r *OrganizationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data OrganizationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name, err := randomSoftDeletedName(data.Name.ValueString(), 32)
	if err != nil {
		resp.Diagnostics.AddError("Error generating random string to delete organization", fmt.Sprintf("Error generating random string to delete organization: %s", err))
		return
	}

	attributes := patchAttributes{
		"disabled":    true,
		"name":        name,
		"description": "Deleted from terraform provider",
	}
	attributes.createString("executionMode", data.ExecutionMode)

	_, err = r.client.Organizations.UpdateFields(ctx, data.ID.ValueString(), terrakube.Patch{Attributes: attributes})
	if patchFailed(err) && !terrakube.IsNotFound(err) {
		reportClientError(&resp.Diagnostics, "deleting organization", err)
	}
}

// organizationResourceIdentity identifies the resource by the parts of its import ID.
var organizationResourceIdentity = resourceIdentity{"id"}

func (r *OrganizationResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	organizationResourceIdentity.schema(resp)
}

func (r *OrganizationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if organizationResourceIdentity.importFromIdentity(ctx, req, resp) {
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// setOrganizationState copies the attributes Terrakube returned into the model.
func setOrganizationState(model *OrganizationResourceModel, organization *terrakube.Organization) {
	model.Name = types.StringValue(organization.Name)
	model.Description = types.StringPointerValue(organization.Description)
	model.PRApplyMinRequirement = types.StringPointerValue(organization.PRApplyMinRequirement)
	model.ManagedInCodeRepository = types.StringPointerValue(organization.ManagedInCodeRepository)
	model.ManagedInCodeMode = types.StringPointerValue(organization.ManagedInCodeMode)
	model.ProjectLandingTab = types.StringPointerValue(organization.ProjectLandingTab)
	model.ExecutionMode = types.StringValue(organization.ExecutionMode)
	model.Icon = types.StringPointerValue(organization.Icon)
}
