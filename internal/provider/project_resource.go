package provider

import (
	"context"
	"fmt"
	"strings"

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
var _ resource.Resource = &ProjectResource{}
var _ resource.ResourceWithImportState = &ProjectResource{}
var _ resource.ResourceWithIdentity = &ProjectResource{}

type ProjectResource struct {
	client *terrakube.Client
}

type ProjectResourceModel struct {
	OwnerTeam               types.String `tfsdk:"owner_team"`
	LandingTab              types.String `tfsdk:"landing_tab"`
	DefaultTerraformVersion types.String `tfsdk:"default_terraform_version"`
	DefaultTemplate         types.String `tfsdk:"default_template"`
	DefaultExecutionMode    types.String `tfsdk:"default_execution_mode"`
	InheritAgent            types.Bool   `tfsdk:"inherit_agent"`
	ID                      types.String `tfsdk:"id"`
	Name                    types.String `tfsdk:"name"`
	OrganizationId          types.String `tfsdk:"organization_id"`
	Description             types.String `tfsdk:"description"`
}

func NewProjectResource() resource.Resource {
	return &ProjectResource{}
}

func (r *ProjectResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project"
}

func (r *ProjectResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create a project and bind it to an organization. Projects group workspaces together and enable project-scoped team access via `terrakube_project_access`.",

		Attributes: map[string]schema.Attribute{
			"owner_team":                schema.StringAttribute{Optional: true, Description: "Team responsible for this project. Requires Terrakube 2.35 or later."},
			"landing_tab":               schema.StringAttribute{Optional: true, Description: "Landing tab for the project. Requires Terrakube 2.35 or later."},
			"default_terraform_version": schema.StringAttribute{Optional: true, Description: "Default Terraform version for new workspaces. Requires Terrakube 2.35 or later."},
			"default_template":          schema.StringAttribute{Optional: true, Description: "Default template ID for new workspaces. Requires Terrakube 2.35 or later."},
			"default_execution_mode":    schema.StringAttribute{Optional: true, Description: "Project execution mode, remote or local. Requires Terrakube 2.35 or later."},
			"inherit_agent":             schema.BoolAttribute{Optional: true, Computed: true, Description: "Inherit the default agent from the organization. Requires Terrakube 2.35 or later."},

			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Project Id",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"organization_id": schema.StringAttribute{
				Required:      true,
				Description:   "Terrakube organization id. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Project name, unique within the organization",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Project description",
			},
		},
	}
}

func (r *ProjectResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics, "Project Resource")
}

func (r *ProjectResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ProjectResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.createString("name", plan.Name)
	attributes.createString("ownerTeam", plan.OwnerTeam)
	attributes.createString("landingTab", plan.LandingTab)
	attributes.createString("defaultTerraformVersion", plan.DefaultTerraformVersion)
	attributes.createString("defaultTemplate", plan.DefaultTemplate)
	attributes.createString("defaultExecutionMode", plan.DefaultExecutionMode)
	attributes.createBool("inheritAgent", plan.InheritAgent)
	attributes.createString("description", plan.Description)

	project, err := r.client.Projects.CreateFields(ctx, plan.OrganizationId.ValueString(), terrakube.Patch{Attributes: attributes})
	if err != nil {
		reportClientError(&resp.Diagnostics, "creating project", err)
		return
	}

	plan.ID = types.StringValue(project.ID)
	plan.Name = types.StringValue(project.Name)
	plan.Description = types.StringPointerValue(project.Description)
	plan.OwnerTeam = types.StringPointerValue(project.OwnerTeam)
	plan.LandingTab = types.StringPointerValue(project.LandingTab)
	plan.DefaultTerraformVersion = types.StringPointerValue(project.DefaultTerraformVersion)
	plan.DefaultTemplate = types.StringPointerValue(project.DefaultTemplate)
	plan.DefaultExecutionMode = types.StringPointerValue(project.DefaultExecutionMode)
	plan.InheritAgent = types.BoolPointerValue(project.InheritAgent)

	tflog.Info(ctx, "Project Resource Created", map[string]any{"success": true})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(projectResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *ProjectResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ProjectResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Set the identity before anything can remove the resource: the framework rejects a read
	// that ends without one, also when the resource is gone.
	resp.Diagnostics.Append(projectResourceIdentity.set(ctx, req.State, resp.Identity)...)

	project, err := r.client.Projects.Get(ctx, state.OrganizationId.ValueString(), state.ID.ValueString())
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Project not found, removing from state", map[string]any{"id": state.ID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading project", err)
		return
	}

	state.Name = types.StringValue(project.Name)
	state.Description = types.StringPointerValue(project.Description)
	state.OwnerTeam = types.StringPointerValue(project.OwnerTeam)
	state.LandingTab = types.StringPointerValue(project.LandingTab)
	state.DefaultTerraformVersion = types.StringPointerValue(project.DefaultTerraformVersion)
	state.DefaultTemplate = types.StringPointerValue(project.DefaultTemplate)
	state.DefaultExecutionMode = types.StringPointerValue(project.DefaultExecutionMode)
	state.InheritAgent = types.BoolPointerValue(project.InheritAgent)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(projectResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *ProjectResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ProjectResourceModel
	var state ProjectResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.updateString("name", plan.Name, state.Name)
	attributes.updateString("ownerTeam", plan.OwnerTeam, state.OwnerTeam)
	attributes.updateString("landingTab", plan.LandingTab, state.LandingTab)
	attributes.updateString("defaultTerraformVersion", plan.DefaultTerraformVersion, state.DefaultTerraformVersion)
	attributes.updateString("defaultTemplate", plan.DefaultTemplate, state.DefaultTemplate)
	attributes.updateString("defaultExecutionMode", plan.DefaultExecutionMode, state.DefaultExecutionMode)
	attributes.updateBool("inheritAgent", plan.InheritAgent, state.InheritAgent)
	attributes.updateString("description", plan.Description, state.Description)

	organizationID, id := state.OrganizationId.ValueString(), state.ID.ValueString()
	project, err := r.client.Projects.UpdateFields(ctx, organizationID, id, terrakube.Patch{Attributes: attributes})
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Project not found during update, removing from state", map[string]any{"id": id})
		resp.State.RemoveResource(ctx)
		return
	}
	if patchFailed(err) {
		reportClientError(&resp.Diagnostics, "updating project", err)
		return
	}

	project, err = readAfterPatch(project, func() (*terrakube.Project, error) {
		return r.client.Projects.Get(ctx, organizationID, id)
	})
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Project not found after update, removing from state", map[string]any{"id": id})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading project after update", err)
		return
	}

	plan.ID = types.StringValue(id)
	plan.Name = types.StringValue(project.Name)
	plan.Description = types.StringPointerValue(project.Description)
	plan.OwnerTeam = types.StringPointerValue(project.OwnerTeam)
	plan.LandingTab = types.StringPointerValue(project.LandingTab)
	plan.DefaultTerraformVersion = types.StringPointerValue(project.DefaultTerraformVersion)
	plan.DefaultTemplate = types.StringPointerValue(project.DefaultTemplate)
	plan.DefaultExecutionMode = types.StringPointerValue(project.DefaultExecutionMode)
	plan.InheritAgent = types.BoolPointerValue(project.InheritAgent)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(projectResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *ProjectResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ProjectResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Projects.Delete(ctx, data.OrganizationId.ValueString(), data.ID.ValueString())
	if reportDeleteError(&resp.Diagnostics, "deleting project", err) {
		return
	}

	tflog.Info(ctx, "Project Resource deleted", map[string]any{"success": true})
}

// projectResourceIdentity identifies the resource by the parts of its import ID.
var projectResourceIdentity = resourceIdentity{"organization_id", "id"}

func (r *ProjectResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	projectResourceIdentity.schema(resp)
}

func (r *ProjectResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if projectResourceIdentity.importFromIdentity(ctx, req, resp) {
		return
	}
	idParts := strings.Split(req.ID, ",")

	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: 'organization_ID,ID', Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization_id"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), idParts[1])...)
}
