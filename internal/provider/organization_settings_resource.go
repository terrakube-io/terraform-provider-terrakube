package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var _ resource.Resource = &OrganizationSettingsResource{}
var _ resource.ResourceWithImportState = &OrganizationSettingsResource{}
var _ resource.ResourceWithIdentity = &OrganizationSettingsResource{}

type OrganizationSettingsResource struct {
	api *organizationSettingsAPI
}

type OrganizationSettingsResourceModel struct {
	ID                    types.String `tfsdk:"id"`
	OrganizationID        types.String `tfsdk:"organization_id"`
	DefaultProjectID      types.String `tfsdk:"default_project_id"`
	ProjectLandingTab     types.String `tfsdk:"project_landing_tab"`
	ManagedInCode         types.Object `tfsdk:"managed_in_code"`
	PRCommentApplyMinimum types.String `tfsdk:"pr_comment_apply_minimum"`
	DefaultExecutionMode  types.String `tfsdk:"default_execution_mode"`
	DefaultAgentPoolID    types.String `tfsdk:"default_agent_pool_id"`
}

type organizationSettingsManagedInCodeModel struct {
	RepositoryURL types.String `tfsdk:"repository_url"`
	SettingsMode  types.String `tfsdk:"settings_mode"`
}

func NewOrganizationSettingsResource() resource.Resource {
	return &OrganizationSettingsResource{}
}

func (r *OrganizationSettingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_settings"
}

func (r *OrganizationSettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages organization-wide defaults and policies. Use one resource per organization. Every setting in this resource requires Terrakube 2.35.0 or later: default project, Projects landing tab, managed-in-code behavior, pull-request apply minimum, default execution mode, and default agent pool. Values are read from the organization API during refresh, so changes made in Terrakube are detected as drift.\n\nInherited settings apply to projects and workspaces that inherit organization defaults; explicit project/workspace overrides and personal preferences are preserved. The default project also affects workspace project assignments, as described below. `default_execution_mode = \"remote\"` corresponds to Agent in the UI. The default agent pool is managed through the organization `defaultAgent` relationship. `managed_in_code.settings_mode` maps `notice` to API value `warn`, and `read_only` to `readonly`. The apply minimum maps `write_access` to `WRITE` and `approved_pull_request` to `APPROVED`.\n\nSet `default_project_id = \"\"` to clear the default project and `default_agent_pool_id = \"\"` to restore Default executor. Set `managed_in_code.repository_url = \"\"` to clear the repository; use `settings_mode = \"notice\"` to restore notice-only behavior. Omitted settings preserve their current server values. An organization execution-mode change is rejected by Terrakube while affected workspaces have active runs; wait for those runs to finish and retry.\n\nWhen migrating from `terrakube_organization.execution_mode`, keep the organization resource and remove only that argument, then add this resource with the organization's current mode and agent pool. Do not configure both resources to manage execution mode during migration. Destroying this resource does not delete the organization or reset its saved settings.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Organization ID. This is the same UUID as `organization_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"organization_id": schema.StringAttribute{
				Required:    true,
				Description: "Terrakube organization UUID. Changing this forces a new resource.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(uuidPattern, "must be an organization ID (a UUID)"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"default_project_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "ID of the organization default project (Terrakube 2.35.0+). Setting a nonempty value schedules asynchronous migration of existing unassigned workspaces; Terraform apply may finish before migration completes. On Terrakube builds containing the fix for [terrakube-io/terrakube#4207](https://github.com/terrakube-io/terrakube/issues/4207), workspaces already assigned to a project remain unchanged. Builds without that fix may also move already-assigned workspaces. A migrated workspace's inherited execution mode or agent pool may change if the destination project has different defaults. Set to `\"\"` to clear the selection. If omitted, the current server value is preserved.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"project_landing_tab": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Default Projects landing tab (Terrakube 2.35.0+): `overview`, `workspaces`, `variables`, `policies`, `teams`, or `general`. The server default is `overview`.",
				Validators: []validator.String{
					stringvalidator.OneOf("overview", "workspaces", "variables", "policies", "teams", "general"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"pr_comment_apply_minimum": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Organization-wide minimum for applying from a pull request comment (Terrakube 2.35.0+): `write_access` or `approved_pull_request`. These map to API values `WRITE` and `APPROVED`. A workspace may enforce a stricter requirement.",
				Validators: []validator.String{
					stringvalidator.OneOf("write_access", "approved_pull_request"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"default_execution_mode": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Organization default execution mode (Terrakube 2.35.0+): `remote` (Agent) or `local`.",
				Validators: []validator.String{
					stringvalidator.OneOf("remote", "local"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"default_agent_pool_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "ID of an agent pool available to the organization (Terrakube 2.35.0+). Set to `\"\"` to restore Default executor. If omitted, the current server value is preserved.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"managed_in_code": schema.SingleNestedAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Organization settings source-control notice and optional read-only screen behavior (Terrakube 2.35.0+). Read-only mode affects the UI only; authorized API clients, including Terraform, can still update settings.",
				Attributes: map[string]schema.Attribute{
					"repository_url": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Source repository URL. Set to `\"\"` to clear it. If omitted, the current server value is preserved.",
					},
					"settings_mode": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Description: "`notice` shows a notice; `read_only` also makes the affected settings screens read-only. The API values are `warn` and `readonly` respectively.",
						Validators: []validator.String{
							stringvalidator.OneOf("notice", "read_only"),
						},
					},
				},
			},
		},
	}
}

func (r *OrganizationSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	connection, ok := req.ProviderData.(*TerrakubeConnectionData)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Organization Settings Resource Configure Type",
			fmt.Sprintf("Expected *TerrakubeConnectionData, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.api = connection.OrganizationSettings
}

func (r *OrganizationSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan OrganizationSettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes, relationships := organizationSettingsPatch(&plan, nil, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.api == nil {
		resp.Diagnostics.AddError("Organization Settings API Is Not Configured", "The provider did not configure the organization settings API client.")
		return
	}
	if err := r.api.update(ctx, plan.OrganizationID.ValueString(), attributes, relationships); err != nil {
		reportOrganizationSettingsError(&resp.Diagnostics, "updating organization settings", err)
		return
	}

	settings, err := r.api.read(ctx, plan.OrganizationID.ValueString())
	if err != nil {
		reportOrganizationSettingsError(&resp.Diagnostics, "reading organization settings after update", err)
		return
	}

	plan.ID = types.StringValue(plan.OrganizationID.ValueString())
	setOrganizationSettingsState(&plan, settings, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Info(ctx, "Organization Settings Resource Created", map[string]any{"success": true})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(organizationSettingsResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *OrganizationSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state OrganizationSettingsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(organizationSettingsResourceIdentity.set(ctx, req.State, resp.Identity)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.api == nil {
		resp.Diagnostics.AddError("Organization Settings API Is Not Configured", "The provider did not configure the organization settings API client.")
		return
	}

	settings, err := r.api.read(ctx, state.OrganizationID.ValueString())
	if isOrganizationSettingsNotFound(err) {
		tflog.Warn(ctx, "Organization not found, removing settings resource from state", map[string]any{"id": state.OrganizationID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportOrganizationSettingsError(&resp.Diagnostics, "reading organization settings", err)
		return
	}

	state.ID = types.StringValue(state.OrganizationID.ValueString())
	setOrganizationSettingsState(&state, settings, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(organizationSettingsResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *OrganizationSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan OrganizationSettingsResourceModel
	var state OrganizationSettingsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes, relationships := organizationSettingsPatch(&plan, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.api == nil {
		resp.Diagnostics.AddError("Organization Settings API Is Not Configured", "The provider did not configure the organization settings API client.")
		return
	}
	if err := r.api.update(ctx, state.OrganizationID.ValueString(), attributes, relationships); err != nil {
		reportOrganizationSettingsError(&resp.Diagnostics, "updating organization settings", err)
		return
	}

	settings, err := r.api.read(ctx, state.OrganizationID.ValueString())
	if err != nil {
		reportOrganizationSettingsError(&resp.Diagnostics, "reading organization settings after update", err)
		return
	}

	plan.ID = state.ID
	plan.OrganizationID = state.OrganizationID
	setOrganizationSettingsState(&plan, settings, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(organizationSettingsResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

// Delete intentionally leaves the organization and its saved settings untouched.
func (r *OrganizationSettingsResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}

var organizationSettingsResourceIdentity = resourceIdentity{"organization_id"}

func (r *OrganizationSettingsResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	organizationSettingsResourceIdentity.schema(resp)
}

func (r *OrganizationSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if organizationSettingsResourceIdentity.importFromIdentity(ctx, req, resp) {
		return
	}
	id := strings.TrimSpace(req.ID)
	if !uuidPattern.MatchString(id) {
		resp.Diagnostics.AddError("Unexpected Import Identifier", "Expected an organization UUID.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization_id"), id)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

func organizationSettingsPatch(plan, state *OrganizationSettingsResourceModel, diags *diag.Diagnostics) (map[string]any, map[string]any) {
	attributes := map[string]any{}
	relationships := map[string]any{}

	var prior *OrganizationSettingsResourceModel
	if state != nil {
		prior = state
	}

	addOrganizationSettingsString(attributes, "default_project_id", plan.DefaultProjectID, priorString(prior, func(m *OrganizationSettingsResourceModel) types.String { return m.DefaultProjectID }), true, nil, diags)
	addOrganizationSettingsString(attributes, "projectLandingTab", plan.ProjectLandingTab, priorString(prior, func(m *OrganizationSettingsResourceModel) types.String { return m.ProjectLandingTab }), false, nil, diags)
	addOrganizationSettingsString(attributes, "prApplyMinRequirement", plan.PRCommentApplyMinimum, priorString(prior, func(m *OrganizationSettingsResourceModel) types.String { return m.PRCommentApplyMinimum }), false, func(value string) (string, error) {
		switch value {
		case "write_access":
			return "WRITE", nil
		case "approved_pull_request":
			return "APPROVED", nil
		default:
			return "", fmt.Errorf("unsupported pull request apply minimum %q", value)
		}
	}, diags)
	addOrganizationSettingsString(attributes, "executionMode", plan.DefaultExecutionMode, priorString(prior, func(m *OrganizationSettingsResourceModel) types.String { return m.DefaultExecutionMode }), false, nil, diags)

	addAgentPoolRelationship(relationships, plan.DefaultAgentPoolID, priorString(prior, func(m *OrganizationSettingsResourceModel) types.String { return m.DefaultAgentPoolID }))

	managedInCode, hasManagedInCode, err := managedInCodeValues(plan.ManagedInCode)
	if err != nil {
		diags.AddError("Invalid managed_in_code settings", err.Error())
		return attributes, relationships
	}
	if hasManagedInCode {
		var priorManaged *organizationSettingsManagedInCodeModel
		if prior != nil {
			previous, found, err := managedInCodeValues(prior.ManagedInCode)
			if err != nil {
				diags.AddError("Invalid managed_in_code state", err.Error())
				return attributes, relationships
			}
			if found {
				priorManaged = &previous
			}
		}

		addOrganizationSettingsString(attributes, "managedInCodeRepository", managedInCode.RepositoryURL, priorManagedString(priorManaged, func(m *organizationSettingsManagedInCodeModel) types.String { return m.RepositoryURL }), true, nil, diags)
		addOrganizationSettingsString(attributes, "managedInCodeMode", managedInCode.SettingsMode, priorManagedString(priorManaged, func(m *organizationSettingsManagedInCodeModel) types.String { return m.SettingsMode }), false, func(value string) (string, error) {
			switch value {
			case "notice":
				return "warn", nil
			case "read_only":
				return "readonly", nil
			default:
				return "", fmt.Errorf("unsupported managed-in-code settings mode %q", value)
			}
		}, diags)
	}

	return attributes, relationships
}

func addOrganizationSettingsString(attributes map[string]any, apiName string, value, prior types.String, clearEmpty bool, convert func(string) (string, error), diags *diag.Diagnostics) {
	if value.IsUnknown() {
		return
	}
	if value.IsNull() {
		if !prior.IsNull() && !prior.IsUnknown() {
			attributes[apiName] = nil
		}
		return
	}

	configured := value.ValueString()
	if clearEmpty && configured == "" {
		if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() != "" {
			attributes[apiName] = nil
		}
		return
	}
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() == configured {
		return
	}
	if convert != nil {
		converted, err := convert(configured)
		if err != nil {
			diags.AddError("Invalid organization settings value", err.Error())
			return
		}
		configured = converted
	}
	attributes[apiName] = configured
}

func priorString(state *OrganizationSettingsResourceModel, get func(*OrganizationSettingsResourceModel) types.String) types.String {
	if state == nil {
		return types.StringNull()
	}
	return get(state)
}

func priorManagedString(state *organizationSettingsManagedInCodeModel, get func(*organizationSettingsManagedInCodeModel) types.String) types.String {
	if state == nil {
		return types.StringNull()
	}
	return get(state)
}

func addAgentPoolRelationship(relationships map[string]any, value, prior types.String) {
	if value.IsUnknown() {
		return
	}
	if value.IsNull() {
		if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() != "" {
			relationships["defaultAgent"] = map[string]any{"data": nil}
		}
		return
	}

	agentPoolID := value.ValueString()
	if agentPoolID == "" {
		if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() != "" {
			relationships["defaultAgent"] = map[string]any{"data": nil}
		}
		return
	}
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() == agentPoolID {
		return
	}
	relationships["defaultAgent"] = map[string]any{
		"data": map[string]string{"type": "agent", "id": agentPoolID},
	}
}

func managedInCodeValues(value types.Object) (organizationSettingsManagedInCodeModel, bool, error) {
	if value.IsNull() || value.IsUnknown() {
		return organizationSettingsManagedInCodeModel{}, false, nil
	}

	attributes := value.Attributes()
	repositoryURL, ok := attributes["repository_url"].(types.String)
	if !ok {
		return organizationSettingsManagedInCodeModel{}, false, fmt.Errorf("repository_url must be a string")
	}
	settingsMode, ok := attributes["settings_mode"].(types.String)
	if !ok {
		return organizationSettingsManagedInCodeModel{}, false, fmt.Errorf("settings_mode must be a string")
	}
	return organizationSettingsManagedInCodeModel{
		RepositoryURL: repositoryURL,
		SettingsMode:  settingsMode,
	}, true, nil
}

func setOrganizationSettingsState(model *OrganizationSettingsResourceModel, settings *organizationSettings, diags *diag.Diagnostics) {
	landingTab := settings.ProjectLandingTab
	if landingTab == "" {
		landingTab = "overview"
	}
	prApplyMinimum := "write_access"
	switch settings.PrApplyMinRequirement {
	case "", "WRITE":
	case "APPROVED":
		prApplyMinimum = "approved_pull_request"
	default:
		diags.AddError("Unsupported organization setting value", fmt.Sprintf("Terrakube returned unrecognized prApplyMinRequirement %q.", settings.PrApplyMinRequirement))
		return
	}

	managedMode := "notice"
	switch settings.ManagedInCodeMode {
	case "", "warn":
	case "readonly":
		managedMode = "read_only"
	default:
		diags.AddError("Unsupported organization setting value", fmt.Sprintf("Terrakube returned unrecognized managedInCodeMode %q.", settings.ManagedInCodeMode))
		return
	}
	if settings.ExecutionMode != "remote" && settings.ExecutionMode != "local" {
		diags.AddError("Unsupported organization setting value", fmt.Sprintf("Terrakube returned unrecognized executionMode %q.", settings.ExecutionMode))
		return
	}

	managedInCode, objectDiags := types.ObjectValue(
		map[string]attr.Type{
			"repository_url": types.StringType,
			"settings_mode":  types.StringType,
		},
		map[string]attr.Value{
			"repository_url": types.StringValue(settings.ManagedInCodeRepository),
			"settings_mode":  types.StringValue(managedMode),
		},
	)
	diags.Append(objectDiags...)
	if diags.HasError() {
		return
	}

	model.DefaultProjectID = types.StringValue(settings.DefaultProjectID)
	model.ProjectLandingTab = types.StringValue(landingTab)
	model.ManagedInCode = managedInCode
	model.PRCommentApplyMinimum = types.StringValue(prApplyMinimum)
	model.DefaultExecutionMode = types.StringValue(settings.ExecutionMode)
	model.DefaultAgentPoolID = types.StringValue(settings.DefaultAgentPoolID)
}

func isOrganizationSettingsNotFound(err error) bool {
	var apiErr *organizationSettingsAPIError
	return errors.As(err, &apiErr) && apiErr.statusCode == 404
}
