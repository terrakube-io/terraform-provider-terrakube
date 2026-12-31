package provider

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	terrakube "github.com/terrakube-io/terrakube-go"
)

var _ resource.Resource = &PolicyExemptionResource{}
var _ resource.ResourceWithConfigure = &PolicyExemptionResource{}
var _ resource.ResourceWithImportState = &PolicyExemptionResource{}
var _ resource.ResourceWithIdentity = &PolicyExemptionResource{}
var _ resource.ResourceWithModifyPlan = &PolicyExemptionResource{}

type PolicyExemptionResource struct {
	client *terrakube.Client
}

type PolicyExemptionResourceModel struct {
	ID              types.String `tfsdk:"id"`
	OrganizationId  types.String `tfsdk:"organization_id"`
	PolicySetId     types.String `tfsdk:"policy_set_id"`
	ResourceAddress types.String `tfsdk:"resource_address"`
	RuleId          types.String `tfsdk:"rule_id"`
	TicketReference types.String `tfsdk:"ticket_reference"`
	Justification   types.String `tfsdk:"justification"`
	ExpiresAt       types.String `tfsdk:"expires_at"`
	WorkspaceId     types.String `tfsdk:"workspace_id"`
	ProjectId       types.String `tfsdk:"project_id"`
}

func NewPolicyExemptionResource() resource.Resource {
	return &PolicyExemptionResource{}
}

func (r *PolicyExemptionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_policy_exemption"
}

func (r *PolicyExemptionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Create and manage a time-bounded OPA Policy Rule Exemption in Terrakube. Exemptions allow specific rules to be safely bypassed with an audit trail (ticket reference and justification) for designated workspaces or projects until an expiration date.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Exemption ID (UUID)",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"organization_id": schema.StringAttribute{
				Required:    true,
				Description: "Terrakube organization ID. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"policy_set_id": schema.StringAttribute{
				Required:    true,
				Description: "Target Policy Set ID containing the rule to exempt",
			},
			"rule_id": schema.StringAttribute{
				Required:    true,
				Description: "OPA Rego rule ID or package path (e.g. azure_apim_no_public_network)",
			},
			"resource_address": schema.StringAttribute{
				Optional:    true,
				Description: "Exact Terraform resource address, including module paths and instance keys. Upgrade the API and all executors before using this argument. Omitting it on creation covers the whole rule within its scope. Keep the address and any expiry in the configuration after import. To remove a restriction, clear it explicitly in Terrakube and refresh state. New and changed restrictions require read access and remain expired until verified. If verification fails, review the saved address and expiry before retrying.",
				Validators:  []validator.String{exemptionAddressValidator{}},
			},
			"ticket_reference": schema.StringAttribute{
				Required:    true,
				Description: "Ticketing system reference (e.g. Jira SEC-8842, ServiceNow RITM10293)",
			},
			"justification": schema.StringAttribute{
				Required:    true,
				Description: "Detailed justification explaining why the policy rule is exempted",
			},
			"expires_at": schema.StringAttribute{
				Optional:    true,
				Description: "Expiration timestamp in RFC3339 format (e.g. 2026-12-31T23:59:59Z). After this date, the exemption automatically deactivates. When resource_address is set, use whole seconds. UTC offsets and zero fractional seconds are accepted.",
			},
			"workspace_id": schema.StringAttribute{
				Optional:    true,
				Description: "Optional workspace ID to restrict the exemption to a specific workspace",
			},
			"project_id": schema.StringAttribute{
				Optional:    true,
				Description: "Optional project ID to restrict the exemption to all workspaces in a project",
			},
		},
	}
}

// Replacement plans lose prior computed values. Require an explicit address
// before Terraform can replace a restricted exemption with a rule-wide one.
func (r *PolicyExemptionResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var prior, configured PolicyExemptionResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &configured)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateExemptionExpiry(configured, &resp.Diagnostics)
	if req.State.Raw.IsNull() {
		return
	}
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if !resp.Diagnostics.HasError() {
		validateExemptionEdit(prior, configured, &resp.Diagnostics)
	}
}

func validateExemptionEdit(prior, configured PolicyExemptionResourceModel, diags *diag.Diagnostics) {
	if prior.ResourceAddress.IsNull() && configured.ResourceAddress.IsNull() {
		return
	}
	if !prior.ResourceAddress.IsNull() && (configured.ResourceAddress.IsNull() || configured.ResourceAddress.IsUnknown()) {
		diags.AddAttributeError(path.Root("resource_address"), "Resource address required for a restricted exemption",
			"Set resource_address to the saved address or another exact address before applying. To broaden this exemption, review and clear its restriction in Terrakube first.")
	}
	if !prior.ExpiresAt.IsNull() && (configured.ExpiresAt.IsNull() || configured.ExpiresAt.IsUnknown()) {
		diags.AddAttributeError(path.Root("expires_at"), "Expiry required for a time-limited restriction",
			"Set expires_at to the saved expiry or another date. To remove the time limit, review and clear it in Terrakube first.")
	}
}

type exemptionAddressValidator struct{}

func (exemptionAddressValidator) Description(context.Context) string {
	return "Use an exact address of up to 512 UTF-16 code units without surrounding whitespace or control characters."
}

func (v exemptionAddressValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v exemptionAddressValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	address := req.ConfigValue.ValueString()
	if address == "" || strings.TrimSpace(address) != address || strings.ContainsFunc(address, unicode.IsControl) || len(utf16.Encode([]rune(address))) > 512 {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid policy exemption address", v.Description(ctx))
	}
}

func (r *PolicyExemptionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics, "Policy Exemption Resource")
}

// time.Parse truncates fractions beyond nine digits.
var nonZeroExpiryFraction = regexp.MustCompile(`[.,]0*[1-9]`)

// Elide returns whole seconds. A fractional expiry cannot survive a scoped
// write and verification, even if the server accepts the timestamp.
func validateExemptionExpiry(model PolicyExemptionResourceModel, diags *diag.Diagnostics) {
	if model.ResourceAddress.IsNull() || model.ResourceAddress.IsUnknown() || model.ExpiresAt.IsNull() || model.ExpiresAt.IsUnknown() {
		return
	}
	value := model.ExpiresAt.ValueString()
	if _, err := time.Parse(time.RFC3339, value); err != nil || nonZeroExpiryFraction.MatchString(value) {
		diags.AddAttributeError(path.Root("expires_at"), "Invalid exemption expiry",
			"Use an RFC3339 timestamp with whole seconds when resource_address is set, for example 2032-01-01T00:00:00Z.")
	}
}

func validateExemptionWrite(plan PolicyExemptionResourceModel, diags *diag.Diagnostics) {
	validateExemptionExpiry(plan, diags)
	if plan.ResourceAddress.IsUnknown() || (!plan.ResourceAddress.IsNull() && plan.ExpiresAt.IsUnknown()) {
		diags.AddError("Unknown exemption restriction", "Resolve the exact resource address and any expiry before applying this exemption.")
	}
}

func (r *PolicyExemptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan PolicyExemptionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	validateExemptionWrite(plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	attributes := patchAttributes{}
	attributes.createString("resourceAddress", plan.ResourceAddress)
	attributes.createString("ruleId", plan.RuleId)
	attributes.createString("ticketReference", plan.TicketReference)
	attributes.createString("justification", plan.Justification)
	attributes.createString("expiresAt", plan.ExpiresAt)

	patch := terrakube.Patch{Attributes: attributes, Relationships: policyExemptionRelationships(plan)}
	exemption, err := r.client.PolicyExemptions.CreateFields(ctx, plan.OrganizationId.ValueString(), patch)
	if err != nil {
		reportClientError(&resp.Diagnostics, "creating policy exemption", err)
		return
	}

	setPolicyExemptionState(&plan, exemption)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(policyExemptionResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *PolicyExemptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state PolicyExemptionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Set the identity before anything can remove the resource: the framework rejects a read
	// that ends without one, also when the resource is gone.
	resp.Diagnostics.Append(policyExemptionResourceIdentity.set(ctx, req.State, resp.Identity)...)

	exemption, err := r.client.PolicyExemptions.GetByID(ctx, state.ID.ValueString())
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Policy exemption not found, removing from state", map[string]any{"id": state.ID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading policy exemption", err)
		return
	}

	setPolicyExemptionState(&state, exemption)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(policyExemptionResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *PolicyExemptionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan PolicyExemptionResourceModel
	var state PolicyExemptionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	validateExemptionWrite(plan, &resp.Diagnostics)
	validateExemptionEdit(state, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	// Null in the configuration must never become "resourceAddress": null.
	// A stale plan must not undo a restriction that changed since the last read.
	if !plan.ResourceAddress.Equal(state.ResourceAddress) {
		attributes.createString("resourceAddress", plan.ResourceAddress)
	}
	attributes.updateString("ruleId", plan.RuleId, state.RuleId)
	attributes.updateString("ticketReference", plan.TicketReference, state.TicketReference)
	attributes.updateString("justification", plan.Justification, state.Justification)
	id := state.ID.ValueString()
	scoped := !state.ResourceAddress.IsNull() || !plan.ResourceAddress.IsNull()
	// Even a rule-wide exemption may have been restricted since planning.
	// Only write an intentional expiry change, and check both fields first.
	if !plan.ExpiresAt.Equal(state.ExpiresAt) {
		attributes.updateString("expiresAt", plan.ExpiresAt, state.ExpiresAt)
	}
	if _, writesExpiry := attributes["expiresAt"]; scoped || writesExpiry {
		current, err := r.client.PolicyExemptions.GetByID(ctx, id)
		if err != nil {
			reportClientError(&resp.Diagnostics, "checking the current exemption address", err)
			return
		}
		if !state.ResourceAddress.Equal(types.StringPointerValue(current.ResourceAddress)) {
			resp.Diagnostics.AddError("Policy exemption address changed", "The current address differs from the plan. Refresh the state and review the exemption before applying again.")
			return
		}
		if !state.ExpiresAt.Equal(expiresAtState(state.ExpiresAt, current.ExpiresAt)) {
			resp.Diagnostics.AddError("Policy exemption expiry changed", "The current expiry differs from the plan. Refresh the state and review the exemption before applying again.")
			return
		}
	}
	patch := terrakube.Patch{Attributes: attributes, Relationships: policyExemptionRelationships(plan)}
	exemption, err := r.client.PolicyExemptions.UpdateFieldsByID(ctx, id, patch)
	if scoped && err != nil {
		// A failed capability check or verification may also be a GET error.
		// Do not interpret it as a successful PATCH or remove the prior state.
		reportClientError(&resp.Diagnostics, "setting the policy exemption address", err)
		return
	}
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Policy exemption not found during update, removing from state", map[string]any{"id": id})
		resp.State.RemoveResource(ctx)
		return
	}
	if patchFailed(err) {
		reportClientError(&resp.Diagnostics, "updating policy exemption", err)
		return
	}

	exemption, err = readAfterPatch(exemption, func() (*terrakube.PolicyExemption, error) {
		return r.client.PolicyExemptions.GetByID(ctx, id)
	})
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Policy exemption not found after update, removing from state", map[string]any{"id": id})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading policy exemption after update", err)
		return
	}

	// A workspace or project link removed from the configuration is not sent, and Terrakube does
	// not clear a link that is left out, so the state keeps the planned IDs rather than the links
	// Terrakube still has.
	workspaceID, projectID := plan.WorkspaceId, plan.ProjectId
	setPolicyExemptionState(&plan, exemption)
	plan.WorkspaceId, plan.ProjectId = workspaceID, projectID
	plan.OrganizationId = state.OrganizationId
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(policyExemptionResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *PolicyExemptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state PolicyExemptionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.PolicyExemptions.DeleteByID(ctx, state.ID.ValueString())
	if reportDeleteError(&resp.Diagnostics, "deleting policy exemption", err) {
		return
	}

	tflog.Info(ctx, "Policy exemption deleted", map[string]any{"id": state.ID.ValueString()})
}

// policyExemptionRelationships links the exemption to its policy set, and to its workspace and
// project when they are set. A workspace or project link is never cleared.
func policyExemptionRelationships(model PolicyExemptionResourceModel) map[string]terrakube.Relationship {
	policySetID := model.PolicySetId.ValueString()
	relationships := map[string]terrakube.Relationship{"policySet": {Type: "policy_set", ID: &policySetID}}
	if !model.WorkspaceId.IsNull() && !model.WorkspaceId.IsUnknown() && model.WorkspaceId.ValueString() != "" {
		workspaceID := model.WorkspaceId.ValueString()
		relationships["workspace"] = terrakube.Relationship{Type: "workspace", ID: &workspaceID}
	}
	if !model.ProjectId.IsNull() && !model.ProjectId.IsUnknown() && model.ProjectId.ValueString() != "" {
		projectID := model.ProjectId.ValueString()
		relationships["project"] = terrakube.Relationship{Type: "project", ID: &projectID}
	}
	return relationships
}

func setPolicyExemptionState(model *PolicyExemptionResourceModel, exemption *terrakube.PolicyExemption) {
	model.ID = types.StringValue(exemption.ID)
	model.ResourceAddress = types.StringPointerValue(exemption.ResourceAddress)
	model.RuleId = types.StringValue(stringOrEmpty(exemption.RuleID))
	model.TicketReference = types.StringValue(stringOrEmpty(exemption.TicketReference))
	model.Justification = types.StringValue(stringOrEmpty(exemption.Justification))
	model.ExpiresAt = expiresAtState(model.ExpiresAt, exemption.ExpiresAt)
	if exemption.PolicySet != nil {
		model.PolicySetId = types.StringValue(exemption.PolicySet.ID)
	}
	if exemption.Workspace != nil {
		model.WorkspaceId = types.StringValue(exemption.Workspace.ID)
	}
	if exemption.Project != nil {
		model.ProjectId = types.StringValue(exemption.Project.ID)
	}
}

// expiresAtState is the expires_at value for an expiry time from the API. expires_at is sent to
// Terrakube exactly as written, but terrakube-go decodes the answer into a time, so the text the
// server returned is gone. The current text is kept when it names the same instant, so a value
// written as 2026-12-31T23:59:59Z stays that way; otherwise the time is written in RFC 3339.
func expiresAtState(current types.String, expiresAt *time.Time) types.String {
	if expiresAt == nil {
		return types.StringNull()
	}
	if !current.IsNull() && !current.IsUnknown() {
		if written, err := time.Parse(time.RFC3339, current.ValueString()); err == nil && written.Equal(*expiresAt) {
			return current
		}
	}
	return types.StringValue(expiresAt.Format(time.RFC3339Nano))
}

// policyExemptionResourceIdentity identifies the resource by the parts of its import ID.
var policyExemptionResourceIdentity = resourceIdentity{"organization_id", "id"}

func (r *PolicyExemptionResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	policyExemptionResourceIdentity.schema(resp)
}

func (r *PolicyExemptionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if policyExemptionResourceIdentity.importFromIdentity(ctx, req, resp) {
		return
	}
	idParts := strings.Split(req.ID, ",")

	if len(idParts) == 2 {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization_id"), idParts[0])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), idParts[1])...)
		return
	}

	if len(idParts) == 1 && idParts[0] != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), idParts[0])...)
		return
	}

	resp.Diagnostics.AddError(
		"Unexpected Import Identifier",
		fmt.Sprintf("Expected import identifier with format: 'organization_id,id' or 'id', Got: %q", req.ID),
	)
}
