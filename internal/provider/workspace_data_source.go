package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	terrakube "github.com/terrakube-io/terrakube-go"
)

var (
	_ datasource.DataSource              = &WorkspaceDataSource{}
	_ datasource.DataSourceWithConfigure = &WorkspaceDataSource{}
)

type WorkspaceDataSource struct {
	client *terrakube.Client
}

type WorkspaceDataSourceModel struct {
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
	Description                     types.String  `tfsdk:"description"`
	Organization                    types.String  `tfsdk:"organization"`
	OrganizationID                  types.String  `tfsdk:"organization_id"`
	Source                          types.String  `tfsdk:"source"`
	Branch                          types.String  `tfsdk:"branch"`
	Folder                          types.String  `tfsdk:"folder"`
	TemplateID                      types.String  `tfsdk:"template_id"`
	IaCType                         types.String  `tfsdk:"iactype"`
	IaCVersion                      types.String  `tfsdk:"iacversion"`
	ExecutionMode                   types.String  `tfsdk:"executionmode"`
	Deleted                         types.Bool    `tfsdk:"deleted"`
	AllowRemoteApply                types.Bool    `tfsdk:"allowremoteapply"`
	VCSID                           types.String  `tfsdk:"vcsid"`
	SSHID                           types.String  `tfsdk:"sshid"`
	ModuleSshKey                    types.String  `tfsdk:"module_ssh_key"`
	PolicyComplianceStatus          types.String  `tfsdk:"policy_compliance_status"`
	GlobalRemoteState               types.Bool    `tfsdk:"global_remote_state"`
	SharedIDs                       types.Set     `tfsdk:"shared_ids"`
}

func NewWorkspaceDataSource() datasource.DataSource {
	return &WorkspaceDataSource{}
}

func (d *WorkspaceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics, "Workspace Data Source")
}

func (d *WorkspaceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace"
}

func (d *WorkspaceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Looks up a workspace by name and reads its settings. Unlike most data sources, it takes the organization's name, not its ID, and returns `organization_id` as well.",
		Attributes: map[string]schema.Attribute{
			"drift_detection_enabled":    schema.BoolAttribute{Computed: true, Description: "Enable scheduled drift checks. Requires Terrakube 2.35 or later."},
			"drift_schedule_mode":        schema.StringAttribute{Computed: true, Description: "Drift check schedule mode. Requires Terrakube 2.35 or later."},
			"drift_cron":                 schema.StringAttribute{Computed: true, Description: "Cron expression for custom drift checks. Requires Terrakube 2.35 or later."},
			"drift_timezone":             schema.StringAttribute{Computed: true, Description: "Time zone for drift checks. Requires Terrakube 2.35 or later."},
			"drift_auto_remediate":       schema.BoolAttribute{Computed: true, Description: "Allow automatic remediation of detected drift. Requires Terrakube 2.35 or later."},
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

			"inherit_execution_mode":   schema.BoolAttribute{Computed: true, Description: "Use the execution mode inherited from the project or organization. Requires Terrakube 2.35 or later."},
			"inherit_agent":            schema.BoolAttribute{Computed: true, Description: "Use the agent inherited from the project or organization. Requires Terrakube 2.35 or later."},
			"project_remote_state":     schema.BoolAttribute{Computed: true, Description: "Share state with workspaces in this project. Requires Terrakube 2.35 or later."},
			"effective_execution_mode": schema.StringAttribute{Computed: true, Description: "Resolved execution mode after inheritance. Requires Terrakube 2.35 or later."},
			"effective_agent_id":       schema.StringAttribute{Computed: true, Description: "Resolved agent ID after inheritance. Requires Terrakube 2.35 or later."},

			"restrict_apply_to_configured_branch": schema.BoolAttribute{Computed: true, Description: "Restrict infrastructure-changing runs to the configured workspace branch (Terrakube 2.34.0+)"},
			"require_approve_to_apply":            schema.BoolAttribute{Computed: true, Description: "Require approval permission to start an apply without a preceding approval step (Terrakube 2.34.0+)"},
			"id": schema.StringAttribute{
				Description: "ID of the workspace.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the workspace.",
			},
			"organization": schema.StringAttribute{
				Required:    true,
				Description: "Name of the organization the workspace belongs to.",
			},
			"description": schema.StringAttribute{
				Description: "Description of the workspace.",
				Computed:    true,
			},
			"organization_id": schema.StringAttribute{
				Description: "ID of the organization the workspace belongs to.",
				Computed:    true,
			},
			"source": schema.StringAttribute{
				Description: "Repository URL of a VCS workspace. CLI workspaces have `empty`.",
				Computed:    true,
			},
			"branch": schema.StringAttribute{
				Description: "Branch the workspace runs from. CLI workspaces have `remote-content`.",
				Computed:    true,
			},
			"folder": schema.StringAttribute{
				Description: "Folder in the repository where the workspace runs.",
				Computed:    true,
			},
			"template_id": schema.StringAttribute{
				Description: "ID of the workspace's default template.",
				Computed:    true,
			},
			"iactype": schema.StringAttribute{
				Description: "IaC tool of the workspace: `terraform` or `tofu`.",
				Computed:    true,
			},
			"iacversion": schema.StringAttribute{
				Description: "Version of the IaC tool.",
				Computed:    true,
			},
			"executionmode": schema.StringAttribute{
				Description: "Execution mode of the workspace: `remote` or `local`.",
				Computed:    true,
			},
			"deleted": schema.BoolAttribute{
				Description: "Whether the workspace is marked as deleted.",
				Computed:    true,
			},
			"allowremoteapply": schema.BoolAttribute{
				Description: "Whether a VCS workspace allows an apply started from the CLI.",
				Computed:    true,
			},
			"vcsid": schema.StringAttribute{
				Description: "ID of the VCS connection the workspace clones its repository with. Empty for a public repository or a CLI workspace.",
				Computed:    true,
			},
			"sshid": schema.StringAttribute{
				Description: "SSH key ID used to clone the workspace repository directly over SSH",
				Computed:    true,
			},
			"module_ssh_key": schema.StringAttribute{
				Description: "SSH key ID used to download private Terraform/OpenTofu modules referenced via git-based module sources within this workspace",
				Computed:    true,
			},
			"policy_compliance_status": schema.StringAttribute{
				Description: "OPA Policy compliance status: UNKNOWN, COMPLIANT, NON_COMPLIANT, or EXEMPTED",
				Computed:    true,
			},
			"global_remote_state": schema.BoolAttribute{
				Description: "Whether every workspace in the organization may read this workspace's state.",
				Computed:    true,
			},
			"shared_ids": schema.SetAttribute{
				ElementType: types.StringType,
				Description: "IDs of the workspaces that may read this workspace's state while `global_remote_state` is false.",
				Computed:    true,
			},
		},
	}
}

func (d *WorkspaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state WorkspaceDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	orgs, err := d.client.Organizations.List(ctx, &terrakube.ListOptions{Filter: "name==" + rsqlQuote(state.Organization.ValueString())})
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading organization", err)
		return
	}
	organization := findSingleByNameIn(&resp.Diagnostics, "organization", state.Organization.ValueString(), "", orgs,
		func(e *terrakube.Organization) string { return e.Name })
	if organization == nil {
		return
	}
	state.OrganizationID = types.StringValue(organization.ID)

	workspaces, err := d.client.Workspaces.List(ctx, organization.ID, &terrakube.ListOptions{Filter: "name==" + rsqlQuote(state.Name.ValueString())})
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading workspace", err)
		return
	}
	data := findSingleByNameIn(&resp.Diagnostics, "workspace", state.Name.ValueString(), " in organization "+state.Organization.ValueString(), workspaces,
		func(e *terrakube.Workspace) string { return e.Name })
	if data == nil {
		return
	}
	state.ID = types.StringValue(data.ID)
	state.Description = types.StringPointerValue(data.Description)
	state.DriftDetectionEnabled = types.BoolPointerValue(data.DriftDetectionEnabled)
	state.DriftScheduleMode = types.StringPointerValue(data.DriftScheduleMode)
	state.DriftCron = types.StringPointerValue(data.DriftCron)
	state.DriftTimezone = types.StringPointerValue(data.DriftTimezone)
	state.DriftAutoRemediate = types.BoolPointerValue(data.DriftAutoRemediate)
	state.DriftStatus = types.StringPointerValue(data.DriftStatus)
	state.DriftFirstSeen = expiresAtState(state.DriftFirstSeen, data.DriftFirstSeen)
	state.DriftLastChecked = expiresAtState(state.DriftLastChecked, data.DriftLastChecked)
	state.DriftJobID = optionalCount(data.DriftJobID)
	state.DriftConsecutiveFailures = optionalCount(data.DriftConsecutiveFailures)
	state.DriftAutoPaused = types.BoolPointerValue(data.DriftAutoPaused)
	state.DriftAdd = optionalCount(data.DriftAdd)
	state.DriftChange = optionalCount(data.DriftChange)
	state.DriftDestroy = optionalCount(data.DriftDestroy)
	state.PolicyHardViolations = optionalCount(data.PolicyHardViolations)
	state.PolicySoftViolations = optionalCount(data.PolicySoftViolations)
	state.CurrentMonthlyCost = types.Float64PointerValue(data.CurrentMonthlyCost)
	state.CostCurrency = types.StringPointerValue(data.CostCurrency)
	state.CostUpdatedAt = expiresAtState(state.CostUpdatedAt, data.CostUpdatedAt)
	state.InheritExecutionMode = types.BoolPointerValue(data.InheritExecutionMode)
	state.InheritAgent = types.BoolPointerValue(data.InheritAgent)
	state.ProjectRemoteState = types.BoolPointerValue(data.ProjectRemoteState)
	state.EffectiveExecutionMode = types.StringPointerValue(data.EffectiveExecutionMode)
	state.EffectiveAgentID = types.StringPointerValue(data.EffectiveAgentID)
	state.Source = types.StringValue(data.Source)
	state.Branch = types.StringValue(data.Branch)
	state.Folder = types.StringValue(data.Folder)
	state.TemplateID = types.StringValue(data.TemplateID)
	state.IaCType = types.StringValue(data.IaCType)
	state.IaCVersion = types.StringValue(data.IaCVersion)
	state.ExecutionMode = types.StringValue(data.ExecutionMode)
	state.Deleted = types.BoolValue(data.Deleted)
	state.RestrictApplyToConfiguredBranch = types.BoolPointerValue(data.RestrictApplyToConfiguredBranch)
	state.RequireApproveToApply = types.BoolPointerValue(data.RequireApproveToApply)
	state.AllowRemoteApply = types.BoolValue(data.AllowRemoteApply)
	if data.Vcs != nil {
		state.VCSID = types.StringValue(data.Vcs.ID)
	}
	if data.SSH != nil {
		state.SSHID = types.StringValue(data.SSH.ID)
	}
	state.ModuleSshKey = types.StringPointerValue(data.ModuleSSHKey)
	state.PolicyComplianceStatus = types.StringValue(workspacePolicyComplianceStatus(data))
	state.GlobalRemoteState, state.SharedIDs = workspaceRemoteStateValues(data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
