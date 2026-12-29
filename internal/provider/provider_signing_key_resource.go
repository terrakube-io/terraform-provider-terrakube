package provider

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"regexp"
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
var _ resource.Resource = &ProviderSigningKeyResource{}
var _ resource.ResourceWithImportState = &ProviderSigningKeyResource{}
var _ resource.ResourceWithIdentity = &ProviderSigningKeyResource{}

type ProviderSigningKeyResource struct {
	client *terrakube.Client
}

type ProviderSigningKeyResourceModel struct {
	ID             types.String `tfsdk:"id"`
	OrganizationId types.String `tfsdk:"organization_id"`
	ASCIIArmor     types.String `tfsdk:"ascii_armor"`
	Description    types.String `tfsdk:"description"`
	KeyID          types.String `tfsdk:"key_id"`
	Fingerprint    types.String `tfsdk:"fingerprint"`
	Identity       types.String `tfsdk:"identity"`
	Algorithm      types.String `tfsdk:"algorithm"`
	ExpiresDate    types.String `tfsdk:"expires_date"`
}

func NewProviderSigningKeyResource() resource.Resource {
	return &ProviderSigningKeyResource{}
}

func (r *ProviderSigningKeyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_provider_signing_key"
}

func (r *ProviderSigningKeyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Register an ASCII-armored public key for hosted providers in Terrakube 2.35+. Never supply a private key.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Public key ID",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"organization_id": schema.StringAttribute{
				Required:      true,
				Description:   "Terrakube organization id. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"ascii_armor":  schema.StringAttribute{Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`(?s)^-----BEGIN PGP PUBLIC KEY BLOCK-----[a-zA-Z0-9+/=:\s.()_-]+-----END PGP PUBLIC KEY BLOCK-----\s*$`), "Supply one ASCII-armored OpenPGP public key.")}, Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Description: "ASCII-armored OpenPGP public key. Changing this forces a new resource."},
			"description":  schema.StringAttribute{Optional: true, Description: "Description of this public key."},
			"key_id":       schema.StringAttribute{Computed: true, Description: "Signing key ID."},
			"fingerprint":  schema.StringAttribute{Computed: true, Description: "Public key fingerprint."},
			"identity":     schema.StringAttribute{Computed: true, Description: "Identity recorded on the key."},
			"algorithm":    schema.StringAttribute{Computed: true, Description: "Public key algorithm."},
			"expires_date": schema.StringAttribute{Computed: true, Description: "Expiration date when present."},
		},
	}
}

func (r *ProviderSigningKeyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics, "ProviderSigningKey Resource")
}

func (r *ProviderSigningKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ProviderSigningKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.createString("asciiArmor", plan.ASCIIArmor)
	attributes.createString("description", plan.Description)

	providerSigningKey, err := r.client.ProviderSigningKeys.CreateFields(ctx, plan.OrganizationId.ValueString(), terrakube.Patch{Attributes: attributes})
	if err != nil {
		reportClientError(&resp.Diagnostics, "creating signing key", err)
		return
	}

	plan.ID = types.StringValue(providerSigningKey.ID)
	setProviderSigningKeyState(&plan, providerSigningKey)

	tflog.Info(ctx, "ProviderSigningKey Resource Created", map[string]any{"success": true})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(providerSigningKeyResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *ProviderSigningKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ProviderSigningKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Set the identity before anything can remove the resource: the framework rejects a read
	// that ends without one, also when the resource is gone.
	resp.Diagnostics.Append(providerSigningKeyResourceIdentity.set(ctx, req.State, resp.Identity)...)

	providerSigningKey, err := r.client.ProviderSigningKeys.Get(ctx, state.OrganizationId.ValueString(), state.ID.ValueString())
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "ProviderSigningKey not found, removing from state", map[string]any{"id": state.ID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading signing key", err)
		return
	}

	setProviderSigningKeyState(&state, providerSigningKey)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(providerSigningKeyResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *ProviderSigningKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ProviderSigningKeyResourceModel
	var state ProviderSigningKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.updateString("description", plan.Description, state.Description)

	organizationID, id := state.OrganizationId.ValueString(), state.ID.ValueString()
	providerSigningKey, err := r.client.ProviderSigningKeys.UpdateFields(ctx, organizationID, id, terrakube.Patch{Attributes: attributes})
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "ProviderSigningKey not found during update, removing from state", map[string]any{"id": id})
		resp.State.RemoveResource(ctx)
		return
	}
	if patchFailed(err) {
		reportClientError(&resp.Diagnostics, "updating signing key", err)
		return
	}

	providerSigningKey, err = readAfterPatch(providerSigningKey, func() (*terrakube.ProviderSigningKey, error) {
		return r.client.ProviderSigningKeys.Get(ctx, organizationID, id)
	})
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "ProviderSigningKey not found after update, removing from state", map[string]any{"id": id})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading signing key after update", err)
		return
	}

	plan.ID = types.StringValue(id)
	setProviderSigningKeyState(&plan, providerSigningKey)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(providerSigningKeyResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *ProviderSigningKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ProviderSigningKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.ProviderSigningKeys.Delete(ctx, data.OrganizationId.ValueString(), data.ID.ValueString())
	if reportDeleteError(&resp.Diagnostics, "deleting signing key", err) {
		return
	}

	tflog.Info(ctx, "ProviderSigningKey Resource deleted", map[string]any{"success": true})
}

// providerSigningKeyResourceIdentity identifies the resource by the parts of its import ID.
var providerSigningKeyResourceIdentity = resourceIdentity{"organization_id", "id"}

func (r *ProviderSigningKeyResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	providerSigningKeyResourceIdentity.schema(resp)
}

func (r *ProviderSigningKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if providerSigningKeyResourceIdentity.importFromIdentity(ctx, req, resp) {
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

func setProviderSigningKeyState(m *ProviderSigningKeyResourceModel, item *terrakube.ProviderSigningKey) {
	m.ASCIIArmor = types.StringPointerValue(item.ASCIIArmor)
	m.Description = types.StringPointerValue(item.Description)
	m.KeyID = types.StringPointerValue(item.KeyID)
	m.Fingerprint = types.StringPointerValue(item.Fingerprint)
	m.Identity = types.StringPointerValue(item.Identity)
	m.Algorithm = types.StringPointerValue(item.Algorithm)
	m.ExpiresDate = expiresAtState(m.ExpiresDate, item.ExpiresDate)
}
