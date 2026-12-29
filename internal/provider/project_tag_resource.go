package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	terrakube "github.com/terrakube-io/terrakube-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &ProjectTagResource{}
var _ resource.ResourceWithImportState = &ProjectTagResource{}

type ProjectTagResource struct {
	client *terrakube.Client
}

type ProjectTagResourceModel struct {
	ID             types.String `tfsdk:"id"`
	OrganizationId types.String `tfsdk:"organization_id"`
	ProjectId      types.String `tfsdk:"project_id"`
	TagID          types.String `tfsdk:"tag_id"`
	Value          types.String `tfsdk:"value"`
}

func NewProjectTagResource() resource.Resource {
	return &ProjectTagResource{}
}

func (r *ProjectTagResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_tag"
}

func (r *ProjectTagResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Assign a default tag to a project in Terrakube 2.35 or later. Workspaces can inherit this tag.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Project Tag Id",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tag_id": schema.StringAttribute{
				Required:    true,
				Description: "Tag Id. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				Optional:    true,
				Description: "Value of the tag in this project (Terrakube 2.35.0+). Omit it for a key-only tag.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 256),
				},
			},
			"organization_id": schema.StringAttribute{
				Required:    true,
				Description: "Terrakube organization id. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"project_id": schema.StringAttribute{
				Required:    true,
				Description: "Terrakube project id. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *ProjectTagResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics, "Project Tag Resource")
}

func (r *ProjectTagResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ProjectTagResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// value is left out for a key-only tag, so key-only tags can still be created on Terrakube
	// versions without key/value tags, whose API rejects the unknown attribute.
	attributes := patchAttributes{}
	attributes.createString("tagId", plan.TagID)
	attributes.createString("value", plan.Value)

	projectTag, err := r.client.ProjectTags.CreateFields(ctx, plan.OrganizationId.ValueString(), plan.ProjectId.ValueString(), terrakube.Patch{Attributes: attributes})
	if err != nil {
		reportClientError(&resp.Diagnostics, "creating project tag", err)
		return
	}

	plan.ID = types.StringValue(projectTag.ID)
	plan.TagID = types.StringValue(projectTag.TagID)
	plan.Value = projectTagValue(projectTag.Value)

	tflog.Info(ctx, "Project Tag Resource Created", map[string]any{"success": true})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(projectTagIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *ProjectTagResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ProjectTagResourceModel
	var state ProjectTagResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Only the value can change in place; every other attribute requires replacement. The value
	// is always sent, so removing it from the configuration turns the tag back into a key-only
	// tag (null) instead of leaving the previous value in place.
	attributes := patchAttributes{"value": plan.Value.ValueStringPointer()}

	organizationID, projectID, id := state.OrganizationId.ValueString(), state.ProjectId.ValueString(), state.ID.ValueString()
	projectTag, err := r.client.ProjectTags.UpdateFields(ctx, organizationID, projectID, id, terrakube.Patch{Attributes: attributes})
	if patchFailed(err) {
		reportClientError(&resp.Diagnostics, "updating project tag", err)
		return
	}

	projectTag, err = readAfterPatch(projectTag, func() (*terrakube.ProjectTag, error) {
		return r.client.ProjectTags.Get(ctx, organizationID, projectID, id)
	})
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading project tag after update", err)
		return
	}

	plan.ID = state.ID
	plan.TagID = types.StringValue(projectTag.TagID)
	plan.Value = projectTagValue(projectTag.Value)

	tflog.Info(ctx, "Project Tag Resource Updated", map[string]any{"success": true})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(projectTagIdentity.set(ctx, resp.State, resp.Identity)...)
}

// projectTagValue maps the API value to state. The API stores a key-only tag as null, and the TFE API
// reports it as "", so both become null here.
func projectTagValue(value *string) types.String {
	if value == nil || *value == "" {
		return types.StringNull()
	}
	return types.StringValue(*value)
}

func (r *ProjectTagResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ProjectTagResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(projectTagIdentity.set(ctx, req.State, resp.Identity)...)
	projectTag, err := r.client.ProjectTags.Get(ctx, state.OrganizationId.ValueString(), state.ProjectId.ValueString(), state.ID.ValueString())
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Project tag not found, removing from state", map[string]any{"id": state.ID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading project tag", err)
		return
	}

	state.ID = types.StringValue(projectTag.ID)
	state.TagID = types.StringValue(projectTag.TagID)
	state.Value = projectTagValue(projectTag.Value)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(projectTagIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *ProjectTagResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ProjectTagResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// 404 means the tag is already gone, which is what destroy wants.
	err := r.client.ProjectTags.Delete(ctx, data.OrganizationId.ValueString(), data.ProjectId.ValueString(), data.ID.ValueString())
	reportDeleteError(&resp.Diagnostics, "deleting project tag", err)
}

var projectTagIdentity = resourceIdentity{"organization_id", "project_id", "id"}

func (r *ProjectTagResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, s *resource.IdentitySchemaResponse) {
	projectTagIdentity.schema(s)
}
func (r *ProjectTagResource) ImportState(ctx context.Context, q resource.ImportStateRequest, s *resource.ImportStateResponse) {
	if !projectTagIdentity.importFromIdentity(ctx, q, s) {
		importParts(ctx, q, s, projectTagIdentity...)
	}
}
