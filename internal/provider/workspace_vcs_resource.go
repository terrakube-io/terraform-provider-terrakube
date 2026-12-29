package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	terrakube "github.com/terrakube-io/terrakube-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &WorkspaceVcsResource{}
	_ resource.ResourceWithImportState = &WorkspaceVcsResource{}
	_ resource.ResourceWithIdentity    = &WorkspaceVcsResource{}
)

type WorkspaceVcsResource struct {
	client *terrakube.Client
}

type WorkspaceVcsResourceModel struct {
	DriftDetectionEnabled           types.Bool    `tfsdk:"drift_detection_enabled"`
	DriftScheduleMode               types.String  `tfsdk:"drift_schedule_mode"`
	DriftCron                       types.String  `tfsdk:"drift_cron"`
	DriftTimezone                   types.String  `tfsdk:"drift_timezone"`
	DriftAutoRemediate              types.Bool    `tfsdk:"drift_auto_remediate"`
	DriftStatus                     types.String  `tfsdk:"drift_status"`
	DriftFirstSeen                  types.String  `tfsdk:"drift_first_seen"`
	DriftLastChecked                types.String  `tfsdk:"drift_last_checked"`
	DriftJobID                      types.Int64   `tfsdk:"drift_job_id"`
	DriftConsecutiveFailures        types.Int64   `tfsdk:"drift_consecutive_failures"`
	DriftAutoPaused                 types.Bool    `tfsdk:"drift_auto_paused"`
	DriftAdd                        types.Int64   `tfsdk:"drift_add"`
	DriftChange                     types.Int64   `tfsdk:"drift_change"`
	DriftDestroy                    types.Int64   `tfsdk:"drift_destroy"`
	PolicyHardViolations            types.Int64   `tfsdk:"policy_hard_violations"`
	PolicySoftViolations            types.Int64   `tfsdk:"policy_soft_violations"`
	CurrentMonthlyCost              types.Float64 `tfsdk:"current_monthly_cost"`
	CostCurrency                    types.String  `tfsdk:"cost_currency"`
	CostUpdatedAt                   types.String  `tfsdk:"cost_updated_at"`
	InheritExecutionMode            types.Bool    `tfsdk:"inherit_execution_mode"`
	InheritAgent                    types.Bool    `tfsdk:"inherit_agent"`
	ProjectRemoteState              types.Bool    `tfsdk:"project_remote_state"`
	EffectiveExecutionMode          types.String  `tfsdk:"effective_execution_mode"`
	EffectiveAgentID                types.String  `tfsdk:"effective_agent_id"`
	RestrictApplyToConfiguredBranch types.Bool    `tfsdk:"restrict_apply_to_configured_branch"`
	RequireApproveToApply           types.Bool    `tfsdk:"require_approve_to_apply"`
	ID                              types.String  `tfsdk:"id"`
	Name                            types.String  `tfsdk:"name"`
	OrganizationId                  types.String  `tfsdk:"organization_id"`
	Description                     types.String  `tfsdk:"description"`
	IaCType                         types.String  `tfsdk:"iac_type"`
	TemplateId                      types.String  `tfsdk:"template_id"`
	IaCVersion                      types.String  `tfsdk:"iac_version"`
	Repository                      types.String  `tfsdk:"repository"`
	Branch                          types.String  `tfsdk:"branch"`
	Folder                          types.String  `tfsdk:"folder"`
	ExecutionMode                   types.String  `tfsdk:"execution_mode"`
	AgentId                         types.String  `tfsdk:"agent_id"`
	VcsId                           types.String  `tfsdk:"vcs_id"`
	SshId                           types.String  `tfsdk:"ssh_id"`
	AllowRemoteApply                types.Bool    `tfsdk:"allow_remote_apply"`
	ProjectId                       types.String  `tfsdk:"project_id"`
	ModuleSshKey                    types.String  `tfsdk:"module_ssh_key"`
	PolicyComplianceStatus          types.String  `tfsdk:"policy_compliance_status"`
	GlobalRemoteState               types.Bool    `tfsdk:"global_remote_state"`
	SharedIDs                       types.Set     `tfsdk:"shared_ids"`
}

func NewWorkspaceVcsResource() resource.Resource {
	return &WorkspaceVcsResource{}
}

func (r *WorkspaceVcsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace_vcs"
}

func (r *WorkspaceVcsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create a VCS workspace for Terrakube. When running plan from UI with VCS workspace " +
			"it will compare files contained in github repository with the cloud provider. If you only want to compare state " +
			"with cloud provider API use CLI workspace instead.",

		Attributes: map[string]schema.Attribute{
			"drift_detection_enabled":    schema.BoolAttribute{Optional: true, Computed: true, Description: "Enable scheduled drift checks. Requires Terrakube 2.35 or later."},
			"drift_schedule_mode":        schema.StringAttribute{Optional: true, Computed: true, Description: "Drift check schedule mode. Requires Terrakube 2.35 or later."},
			"drift_cron":                 schema.StringAttribute{Optional: true, Description: "Cron expression for custom drift checks. Requires Terrakube 2.35 or later."},
			"drift_timezone":             schema.StringAttribute{Optional: true, Computed: true, Description: "Time zone for drift checks. Requires Terrakube 2.35 or later."},
			"drift_auto_remediate":       schema.BoolAttribute{Optional: true, Computed: true, Description: "Allow automatic remediation of detected drift. Requires Terrakube 2.35 or later."},
			"drift_status":               schema.StringAttribute{Computed: true, Description: "Latest drift status. Requires Terrakube 2.35 or later."},
			"drift_first_seen":           schema.StringAttribute{Computed: true, Description: "Time when drift was first detected. Requires Terrakube 2.35 or later."},
			"drift_last_checked":         schema.StringAttribute{Computed: true, Description: "Time of the last drift check. Requires Terrakube 2.35 or later."},
			"drift_job_id":               schema.Int64Attribute{Computed: true, Description: "Job ID of the latest drift check. Requires Terrakube 2.35 or later."},
			"drift_consecutive_failures": schema.Int64Attribute{Computed: true, Description: "Consecutive failed checks. Requires Terrakube 2.35 or later."},
			"drift_auto_paused":          schema.BoolAttribute{Computed: true, Description: "Whether the server paused checks after failures. Requires Terrakube 2.35 or later."},
			"drift_add":                  schema.Int64Attribute{Computed: true, Description: "Additions in the latest drift plan. Requires Terrakube 2.35 or later."},
			"drift_change":               schema.Int64Attribute{Computed: true, Description: "Changes in the latest drift plan. Requires Terrakube 2.35 or later."},
			"drift_destroy":              schema.Int64Attribute{Computed: true, Description: "Destructions in the latest drift plan. Requires Terrakube 2.35 or later."},
			"policy_hard_violations":     schema.Int64Attribute{Computed: true, Description: "Hard policy violations. Requires Terrakube 2.35 or later."},
			"policy_soft_violations":     schema.Int64Attribute{Computed: true, Description: "Soft policy violations. Requires Terrakube 2.35 or later."},
			"current_monthly_cost":       schema.Float64Attribute{Computed: true, Description: "Current estimated monthly cost. Requires Terrakube 2.35 or later."},
			"cost_currency":              schema.StringAttribute{Computed: true, Description: "Currency of the monthly estimate. Requires Terrakube 2.35 or later."},
			"cost_updated_at":            schema.StringAttribute{Computed: true, Description: "Time of the latest cost update. Requires Terrakube 2.35 or later."},

			"inherit_execution_mode":   schema.BoolAttribute{Optional: true, Computed: true, Description: "Use the execution mode inherited from the project or organization. Requires Terrakube 2.35 or later."},
			"inherit_agent":            schema.BoolAttribute{Optional: true, Computed: true, Description: "Use the agent inherited from the project or organization. Requires Terrakube 2.35 or later."},
			"project_remote_state":     schema.BoolAttribute{Optional: true, Computed: true, Description: "Share state with workspaces in this project. Requires Terrakube 2.35 or later."},
			"effective_execution_mode": schema.StringAttribute{Computed: true, Description: "Resolved execution mode after inheritance. Requires Terrakube 2.35 or later."},
			"effective_agent_id":       schema.StringAttribute{Computed: true, Description: "Resolved agent ID after inheritance. Requires Terrakube 2.35 or later."},

			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Workspace CLI Id",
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
				Description: "Workspace VCS name",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Workspace VCS description",
			},
			"execution_mode": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("remote"),
				Description: "Workspace VCS execution mode (remote or local)",
				Validators: []validator.String{
					stringvalidator.OneOf("remote", "local"),
				},
			},
			"agent_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Workspace executor agent ID. If you leave it empty, it defaults to the organization's default executor.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"iac_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("terraform"),
				Description: "Workspace VCS IaC type (Supported values terraform or tofu)",
				Validators: []validator.String{
					stringvalidator.OneOf("terraform", "tofu"),
				},
			},
			"iac_version": schema.StringAttribute{
				Required:    true,
				Description: "Workspace VCS VCS type",
			},
			"repository": schema.StringAttribute{
				Required:    true,
				Description: "Workspace VCS repository",
			},
			"template_id": schema.StringAttribute{
				Required:    true,
				Description: "Default template ID for the workspace",
			},
			"branch": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("main"),
				Description: "Workspace VCS branch",
			},
			"folder": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("/"),
				Description: "Workspace VCS folder",
			},
			"vcs_id": schema.StringAttribute{
				Optional:    true,
				Description: "VCS connection ID for private workspaces",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("ssh_id")),
				},
			},
			"ssh_id": schema.StringAttribute{
				Optional: true,
				Description: "SSH key ID (see terrakube_ssh) used to clone the workspace repository directly over SSH " +
					"(e.g. git@github.com:org/repo.git), as an alternative to an OAuth-based VCS connection. Mutually " +
					"exclusive with vcs_id. Leave unset to leave any existing SSH key assignment untouched.",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("vcs_id")),
				},
			},
			"module_ssh_key": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "SSH key ID (see terrakube_ssh) used to download private Terraform/OpenTofu modules " +
					"referenced via git-based module sources within this workspace. This key is not used to clone " +
					"the workspace repository itself; use vcs_id or ssh_id for that. Leave unset to leave any " +
					"existing value untouched; set to an empty string to clear it.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"allow_remote_apply": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Wether to allow remote apply. By default false to respect VCS philosophy.",
			},
			"project_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Id of the project this workspace belongs to. Leave unset to leave any existing project assignment (e.g. made outside Terraform) untouched.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"restrict_apply_to_configured_branch": schema.BoolAttribute{
				Optional: true, Computed: true,
				Description:   "Restrict apply and destroy to the configured workspace branch (Terrakube 2.34.0+). API runs pinned to a commit ID cannot change infrastructure. Terraform CLI uploads of local configuration can only run ordinary terraform plan; terraform apply, terraform destroy, and terraform plan -destroy are refused. Plan-only runs can use other branches. Updating requires organization workspace management permission. Leave unset to preserve the server value (false on creation).",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"require_approve_to_apply": schema.BoolAttribute{
				Optional: true, Computed: true,
				Description:   "Require approval permission to start an apply without a preceding approval step (Terrakube 2.34.0+). Updating requires organization workspace management permission. Leave unset to preserve the server value (false on creation).",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"policy_compliance_status": schema.StringAttribute{
				Computed:    true,
				Description: "OPA Policy compliance status: UNKNOWN, COMPLIANT, NON_COMPLIANT, or EXEMPTED",
			},
		},
	}
	addWorkspaceRemoteStateAttributes(resp.Schema.Attributes)
}

func (r *WorkspaceVcsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics, "Workspace VCS Resource")
}

func (r *WorkspaceVcsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WorkspaceVcsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.createString("name", plan.Name)
	attributes.createBool("inheritExecutionMode", plan.InheritExecutionMode)
	attributes.createBool("inheritAgent", plan.InheritAgent)
	attributes.createBool("projectRemoteState", plan.ProjectRemoteState)
	attributes.createBool("driftDetectionEnabled", plan.DriftDetectionEnabled)
	attributes.createString("driftScheduleMode", plan.DriftScheduleMode)
	attributes.createString("driftCron", plan.DriftCron)
	attributes.createString("driftTimezone", plan.DriftTimezone)
	attributes.createBool("driftAutoRemediate", plan.DriftAutoRemediate)
	attributes.createString("description", plan.Description)
	attributes.createString("source", plan.Repository)
	attributes.createString("branch", plan.Branch)
	attributes.createString("folder", plan.Folder)
	attributes.createString("defaultTemplate", plan.TemplateId)
	attributes.createString("iacType", plan.IaCType)
	attributes.createString("terraformVersion", plan.IaCVersion)
	attributes.createString("executionMode", plan.ExecutionMode)
	attributes.createBool("allowRemoteApply", plan.AllowRemoteApply)
	attributes.createString("moduleSshKey", plan.ModuleSshKey)
	attributes.createBool("restrictApplyToConfiguredBranch", plan.RestrictApplyToConfiguredBranch)
	attributes.createBool("requireApproveToApply", plan.RequireApproveToApply)
	resp.Diagnostics.Append(setWorkspaceRemoteStateAttributes(ctx, attributes, plan.GlobalRemoteState, types.BoolNull(), plan.SharedIDs, types.SetNull(types.StringType))...)
	if resp.Diagnostics.HasError() {
		return
	}

	relationships := map[string]terrakube.Relationship{}
	addWorkspaceRelationship(relationships, "vcs", plan.VcsId)
	addWorkspaceRelationship(relationships, "ssh", plan.SshId)
	addWorkspaceRelationship(relationships, "agent", plan.AgentId)
	addWorkspaceRelationship(relationships, "project", plan.ProjectId)

	workspace, err := r.client.Workspaces.CreateFields(ctx, plan.OrganizationId.ValueString(), terrakube.Patch{Attributes: attributes, Relationships: relationships})
	if err != nil {
		reportClientError(&resp.Diagnostics, "creating workspace vcs", err)
		return
	}

	plan.ID = types.StringValue(workspace.ID)
	setWorkspaceVcsState(&plan, workspace)
	if !plan.VcsId.IsNull() && workspace.Vcs != nil {
		plan.VcsId = types.StringValue(workspace.Vcs.ID)
	}
	if !plan.Folder.IsNull() {
		plan.Folder = types.StringValue(workspace.Folder)
	}

	tflog.Info(ctx, "Workspace VCS Resource Created", map[string]any{"success": true})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(workspaceVcsResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *WorkspaceVcsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WorkspaceVcsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Set the identity before anything can remove the resource: the framework rejects a read
	// that ends without one, also when the resource is gone.
	resp.Diagnostics.Append(workspaceVcsResourceIdentity.set(ctx, req.State, resp.Identity)...)

	workspace, err := r.client.Workspaces.Get(ctx, state.OrganizationId.ValueString(), state.ID.ValueString())
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Workspace VCS not found, removing from state", map[string]any{"id": state.ID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading workspace vcs", err)
		return
	}

	state.ID = types.StringValue(workspace.ID)
	setWorkspaceVcsState(&state, workspace)
	setWorkspaceVcsRefreshedState(&state, workspace)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(workspaceVcsResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *WorkspaceVcsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan WorkspaceVcsResourceModel
	var state WorkspaceVcsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read config rather than refreshed state: omitted guards must not be written
	// by a workspace manager who lacks organization-level guard permissions.
	var config WorkspaceVcsResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.updateString("name", plan.Name, state.Name)
	attributes.updateBool("inheritExecutionMode", plan.InheritExecutionMode, state.InheritExecutionMode)
	attributes.updateBool("inheritAgent", plan.InheritAgent, state.InheritAgent)
	attributes.updateBool("projectRemoteState", plan.ProjectRemoteState, state.ProjectRemoteState)
	attributes.updateBool("driftDetectionEnabled", plan.DriftDetectionEnabled, state.DriftDetectionEnabled)
	attributes.updateString("driftScheduleMode", plan.DriftScheduleMode, state.DriftScheduleMode)
	attributes.updateString("driftCron", plan.DriftCron, state.DriftCron)
	attributes.updateString("driftTimezone", plan.DriftTimezone, state.DriftTimezone)
	attributes.updateBool("driftAutoRemediate", plan.DriftAutoRemediate, state.DriftAutoRemediate)
	attributes.updateString("description", plan.Description, state.Description)
	attributes.updateString("source", plan.Repository, state.Repository)
	attributes.updateString("branch", plan.Branch, state.Branch)
	attributes.updateString("folder", plan.Folder, state.Folder)
	attributes.updateString("defaultTemplate", plan.TemplateId, state.TemplateId)
	attributes.updateString("iacType", plan.IaCType, state.IaCType)
	attributes.updateString("terraformVersion", plan.IaCVersion, state.IaCVersion)
	attributes.updateString("executionMode", plan.ExecutionMode, state.ExecutionMode)
	attributes.updateBool("allowRemoteApply", plan.AllowRemoteApply, state.AllowRemoteApply)
	// module_ssh_key is sent only when set: null leaves it unchanged, an empty string clears it.
	attributes.createString("moduleSshKey", plan.ModuleSshKey)
	attributes.createBool("restrictApplyToConfiguredBranch", config.RestrictApplyToConfiguredBranch)
	attributes.createBool("requireApproveToApply", config.RequireApproveToApply)
	resp.Diagnostics.Append(setWorkspaceRemoteStateAttributes(ctx, attributes, plan.GlobalRemoteState, state.GlobalRemoteState, plan.SharedIDs, state.SharedIDs)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A vcs_id, ssh_id or agent_id removed from the configuration is not sent, and Terrakube does
	// not clear a link that is left out, so the link stays on the server.
	relationships := map[string]terrakube.Relationship{}
	addWorkspaceRelationship(relationships, "vcs", plan.VcsId)
	addWorkspaceRelationship(relationships, "ssh", plan.SshId)
	addWorkspaceRelationship(relationships, "agent", plan.AgentId)
	// Resending an unchanged project invokes reassignment permissions in Elide.
	if !plan.ProjectId.Equal(state.ProjectId) {
		addWorkspaceRelationship(relationships, "project", plan.ProjectId)
	}

	organizationID, id := state.OrganizationId.ValueString(), state.ID.ValueString()
	workspace, err := r.client.Workspaces.UpdateFields(ctx, organizationID, id, terrakube.Patch{Attributes: attributes, Relationships: relationships})
	if patchFailed(err) {
		reportClientError(&resp.Diagnostics, "updating workspace vcs", err)
		return
	}

	workspace, err = readAfterPatch(workspace, func() (*terrakube.Workspace, error) {
		return r.client.Workspaces.Get(ctx, organizationID, id)
	})
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading workspace vcs after update", err)
		return
	}

	plan.ID = types.StringValue(id)
	setWorkspaceVcsState(&plan, workspace)
	setWorkspaceVcsRefreshedState(&plan, workspace)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(workspaceVcsResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

// Delete marks the workspace as deleted, as the Terrakube UI does, and renames it so the name can
// be used again.
func (r *WorkspaceVcsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data WorkspaceVcsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name, err := randomSoftDeletedName(data.Name.ValueString(), 128)
	if err != nil {
		resp.Diagnostics.AddError("Error generating random string to delete workspace", fmt.Sprintf("Error generating random string to delete workspace: %s", err))
		return
	}

	attributes := patchAttributes{
		"name":    name,
		"deleted": true,
	}
	attributes.createString("description", data.Description)
	attributes.createString("source", data.Repository)
	attributes.createString("branch", data.Branch)
	attributes.createString("iacType", data.IaCType)
	attributes.createString("defaultTemplate", data.TemplateId)
	attributes.createString("terraformVersion", data.IaCVersion)
	attributes.createString("executionMode", data.ExecutionMode)
	attributes.createBool("allowRemoteApply", data.AllowRemoteApply)

	_, err = r.client.Workspaces.UpdateFields(ctx, data.OrganizationId.ValueString(), data.ID.ValueString(), terrakube.Patch{Attributes: attributes, Relationships: softDeleteWorkspaceRelationships()})
	if patchFailed(err) && !terrakube.IsNotFound(err) {
		reportClientError(&resp.Diagnostics, "deleting workspace vcs", err)
		return
	}

	tflog.Info(ctx, "Workspace VCS Resource deleted", map[string]any{"success": true})
}

// workspaceVcsResourceIdentity identifies the resource by the parts of its import ID.
var workspaceVcsResourceIdentity = resourceIdentity{"organization_id", "id"}

func (r *WorkspaceVcsResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	workspaceVcsResourceIdentity.schema(resp)
}

func (r *WorkspaceVcsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if workspaceVcsResourceIdentity.importFromIdentity(ctx, req, resp) {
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

// setWorkspaceVcsState copies the attributes Terrakube returned into the model, except vcs_id and
// folder: Create, Read and Update each set those their own way.
func setWorkspaceVcsState(model *WorkspaceVcsResourceModel, workspace *terrakube.Workspace) {
	model.Name = types.StringValue(workspace.Name)
	model.Description = types.StringPointerValue(workspace.Description)
	model.DriftDetectionEnabled = types.BoolPointerValue(workspace.DriftDetectionEnabled)
	model.DriftScheduleMode = types.StringPointerValue(workspace.DriftScheduleMode)
	model.DriftCron = types.StringPointerValue(workspace.DriftCron)
	model.DriftTimezone = types.StringPointerValue(workspace.DriftTimezone)
	model.DriftAutoRemediate = types.BoolPointerValue(workspace.DriftAutoRemediate)
	model.DriftStatus = types.StringPointerValue(workspace.DriftStatus)
	model.DriftFirstSeen = expiresAtState(model.DriftFirstSeen, workspace.DriftFirstSeen)
	model.DriftLastChecked = expiresAtState(model.DriftLastChecked, workspace.DriftLastChecked)
	model.DriftJobID = optionalCount(workspace.DriftJobID)
	model.DriftConsecutiveFailures = optionalCount(workspace.DriftConsecutiveFailures)
	model.DriftAutoPaused = types.BoolPointerValue(workspace.DriftAutoPaused)
	model.DriftAdd = optionalCount(workspace.DriftAdd)
	model.DriftChange = optionalCount(workspace.DriftChange)
	model.DriftDestroy = optionalCount(workspace.DriftDestroy)
	model.PolicyHardViolations = optionalCount(workspace.PolicyHardViolations)
	model.PolicySoftViolations = optionalCount(workspace.PolicySoftViolations)
	model.CurrentMonthlyCost = types.Float64PointerValue(workspace.CurrentMonthlyCost)
	model.CostCurrency = types.StringPointerValue(workspace.CostCurrency)
	model.CostUpdatedAt = expiresAtState(model.CostUpdatedAt, workspace.CostUpdatedAt)
	model.InheritExecutionMode = types.BoolPointerValue(workspace.InheritExecutionMode)
	model.InheritAgent = types.BoolPointerValue(workspace.InheritAgent)
	model.ProjectRemoteState = types.BoolPointerValue(workspace.ProjectRemoteState)
	model.EffectiveExecutionMode = types.StringPointerValue(workspace.EffectiveExecutionMode)
	model.EffectiveAgentID = types.StringPointerValue(workspace.EffectiveAgentID)
	model.Repository = types.StringValue(workspace.Source)
	model.Branch = types.StringValue(workspace.Branch)
	model.IaCType = types.StringValue(workspace.IaCType)
	model.IaCVersion = types.StringValue(workspace.IaCVersion)
	model.TemplateId = types.StringValue(workspace.TemplateID)
	model.ExecutionMode = types.StringValue(workspace.ExecutionMode)
	model.AllowRemoteApply = types.BoolValue(workspace.AllowRemoteApply)
	model.ProjectId = types.StringNull()
	if workspace.Project != nil {
		model.ProjectId = types.StringValue(workspace.Project.ID)
	}
	model.AgentId = types.StringNull()
	if workspace.Agent != nil {
		model.AgentId = types.StringValue(workspace.Agent.ID)
	}
	model.SshId = types.StringNull()
	if workspace.SSH != nil {
		model.SshId = types.StringValue(workspace.SSH.ID)
	}
	model.ModuleSshKey = types.StringPointerValue(workspace.ModuleSSHKey)
	model.PolicyComplianceStatus = types.StringValue(workspacePolicyComplianceStatus(workspace))
	model.RestrictApplyToConfiguredBranch = types.BoolPointerValue(workspace.RestrictApplyToConfiguredBranch)
	model.RequireApproveToApply = types.BoolPointerValue(workspace.RequireApproveToApply)
	model.GlobalRemoteState, model.SharedIDs = workspaceRemoteStateValues(workspace)
}

// setWorkspaceVcsRefreshedState sets folder and vcs_id after a read. A missing vcs relationship
// keeps the previous vcs_id.
func setWorkspaceVcsRefreshedState(model *WorkspaceVcsResourceModel, workspace *terrakube.Workspace) {
	model.Folder = types.StringValue(workspace.Folder)
	if workspace.Vcs != nil {
		model.VcsId = types.StringValue(workspace.Vcs.ID)
	}
}
