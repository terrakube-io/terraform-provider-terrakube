package provider

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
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
var _ resource.Resource = &CollectionReferenceResource{}
var _ resource.ResourceWithImportState = &CollectionReferenceResource{}
var _ resource.ResourceWithIdentity = &CollectionReferenceResource{}
var _ resource.ResourceWithUpgradeState = &CollectionReferenceResource{}

type CollectionReferenceResource struct {
	client *terrakube.Client
}

type CollectionReferenceResourceModel struct {
	Scope          types.String `tfsdk:"scope"`
	ProjectID      types.String `tfsdk:"project_id"`
	ID             types.String `tfsdk:"id"`
	OrganizationId types.String `tfsdk:"organization_id"`
	CollectionId   types.String `tfsdk:"collection_id"`
	WorkspaceId    types.String `tfsdk:"workspace_id"`
	Description    types.String `tfsdk:"description"`
}

func NewCollectionReferenceResource() resource.Resource {
	return &CollectionReferenceResource{}
}

func (r *CollectionReferenceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_collection_reference"
}

func (r *CollectionReferenceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:             1,
		MarkdownDescription: "Apply a collection to a workspace or, with Terrakube 2.35+, a project or organization.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Reference Id",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"organization_id": schema.StringAttribute{
				Required:      true,
				Description:   "Terrakube organization id. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"scope":      schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("WORKSPACE"), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Description: "WORKSPACE (default), PROJECT or ORGANIZATION. Changing this forces a new resource."},
			"project_id": schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Description: "Target for PROJECT scope only. Changing this forces a new resource."},
			"workspace_id": schema.StringAttribute{Optional: true,
				Description: "Terrakube workspace id. Only a superuser can change it on an existing reference.",
			},
			"collection_id": schema.StringAttribute{
				Required:    true,
				Description: "Terrakube collection id. Only a superuser can change it on an existing reference.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "Variable description",
			},
		},
	}
}

// Version 0 references always targeted one workspace. Populate scope without a
// server read so a plan with -refresh=false cannot replace a legacy reference.
func (r *CollectionReferenceResource) UpgradeState(context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: {
			PriorSchema: &schema.Schema{Attributes: map[string]schema.Attribute{
				"id":              schema.StringAttribute{Computed: true},
				"organization_id": schema.StringAttribute{Required: true},
				"collection_id":   schema.StringAttribute{Required: true},
				"workspace_id":    schema.StringAttribute{Required: true},
				"description":     schema.StringAttribute{Optional: true},
			}},
			StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
				model := CollectionReferenceResourceModel{
					Scope:     types.StringValue("WORKSPACE"),
					ProjectID: types.StringNull(),
				}
				resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &model.ID)...)
				resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("organization_id"), &model.OrganizationId)...)
				resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("collection_id"), &model.CollectionId)...)
				resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("workspace_id"), &model.WorkspaceId)...)
				resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("description"), &model.Description)...)
				if !resp.Diagnostics.HasError() {
					resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
				}
			},
		},
	}
}

func (r *CollectionReferenceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics, "Collection Reference Resource")
}

func (r *CollectionReferenceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CollectionReferenceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.createString("description", plan.Description)
	if scope := plan.Scope.ValueString(); scope != "" && scope != "WORKSPACE" {
		attributes["scope"] = scope
	}

	patch := terrakube.Patch{Attributes: attributes, Relationships: collectionReferenceRelationships(plan)}
	collectionReference, err := r.client.CollectionReferences.CreateFields(ctx, plan.OrganizationId.ValueString(), plan.CollectionId.ValueString(), patch)
	if err != nil {
		reportClientError(&resp.Diagnostics, "creating collection reference", err)
		return
	}

	if collectionReference.Collection != nil {
		plan.CollectionId = types.StringValue(collectionReference.Collection.ID)
	} else {
		tflog.Warn(ctx, "Collection reference response missing collection relationship data, keeping planned value")
	}
	setReferenceTarget(&plan, collectionReference)
	plan.Description = types.StringPointerValue(collectionReference.Description)
	plan.ID = types.StringValue(collectionReference.ID)

	tflog.Info(ctx, "collection reference Resource Created", map[string]any{"success": true})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(collectionReferenceResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *CollectionReferenceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CollectionReferenceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Set the identity before anything can remove the resource: the framework rejects a read
	// that ends without one, also when the resource is gone.
	resp.Diagnostics.Append(collectionReferenceResourceIdentity.set(ctx, req.State, resp.Identity)...)

	collectionReference, err := r.client.CollectionReferences.Get(ctx, state.ID.ValueString())
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Collection reference not found, removing from state", map[string]any{"id": state.ID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading collection reference", err)
		return
	}

	setReferenceTarget(&state, collectionReference)
	if collectionReference.Collection != nil {
		state.CollectionId = types.StringValue(collectionReference.Collection.ID)
	} else {
		tflog.Warn(ctx, "Collection reference response missing collection relationship data, keeping last-known state value", map[string]any{"id": state.ID.ValueString()})
	}
	state.Description = types.StringPointerValue(collectionReference.Description)
	state.ID = types.StringValue(collectionReference.ID)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(collectionReferenceResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *CollectionReferenceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CollectionReferenceResourceModel
	var state CollectionReferenceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.updateString("description", plan.Description, state.Description)

	id := state.ID.ValueString()
	patch := terrakube.Patch{Attributes: attributes, Relationships: collectionReferenceRelationships(plan)}
	collectionReference, err := r.client.CollectionReferences.UpdateFields(ctx, id, patch)
	if patchFailed(err) {
		reportClientError(&resp.Diagnostics, "updating collection reference", err)
		return
	}

	collectionReference, err = readAfterPatch(collectionReference, func() (*terrakube.CollectionReference, error) {
		return r.client.CollectionReferences.Get(ctx, id)
	})
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading collection reference after update", err)
		return
	}

	plan.ID = types.StringValue(id)
	plan.Description = types.StringPointerValue(collectionReference.Description)
	setReferenceTarget(&plan, collectionReference)
	if collectionReference.Collection != nil {
		plan.CollectionId = types.StringValue(collectionReference.Collection.ID)
	} else {
		tflog.Warn(ctx, "Collection reference response missing collection relationship data, keeping planned value")
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(collectionReferenceResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *CollectionReferenceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data CollectionReferenceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.CollectionReferences.Delete(ctx, data.ID.ValueString())
	reportDeleteError(&resp.Diagnostics, "deleting collection reference", err)
}

// collectionReferenceResourceIdentity identifies the reference. A superuser can point it at
// another workspace or collection, so those are not part of it; Read reads them back by ID.
var collectionReferenceResourceIdentity = resourceIdentity{"organization_id", "id"}

func (r *CollectionReferenceResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	collectionReferenceResourceIdentity.schema(resp)
}

func (r *CollectionReferenceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if collectionReferenceResourceIdentity.importFromIdentity(ctx, req, resp) {
		return
	}
	idParts := strings.Split(req.ID, ",")

	if len(idParts) != 4 || idParts[0] == "" || idParts[1] == "" || idParts[2] == "" || idParts[3] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: 'organization_ID,collection_ID,workspace_ID,ID', Got: %q", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("organization_id"), idParts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("collection_id"), idParts[1])...)
	switch {
	case idParts[2] == "ORGANIZATION":
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("scope"), "ORGANIZATION")...)
	case strings.HasPrefix(idParts[2], "PROJECT:"):
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("scope"), "PROJECT")...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_id"), strings.TrimPrefix(idParts[2], "PROJECT:"))...)
	default:
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_id"), idParts[2])...)
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), idParts[3])...)
}

func setReferenceTarget(m *CollectionReferenceResourceModel, ref *terrakube.CollectionReference) {
	scope := "WORKSPACE"
	if ref.Scope != nil {
		scope = *ref.Scope
	}
	m.Scope = types.StringValue(scope)
	if scope != "WORKSPACE" {
		m.WorkspaceId = types.StringNull()
	} else if ref.Workspace != nil {
		m.WorkspaceId = types.StringValue(ref.Workspace.ID)
	}
	if scope != "PROJECT" {
		m.ProjectID = types.StringNull()
	} else if ref.Project != nil {
		m.ProjectID = types.StringValue(ref.Project.ID)
	}
}

func collectionReferenceRelationships(m CollectionReferenceResourceModel) map[string]terrakube.Relationship {
	rel := map[string]terrakube.Relationship{"collection": {Type: "collection", ID: m.CollectionId.ValueStringPointer()}}
	if !m.WorkspaceId.IsNull() {
		rel["workspace"] = terrakube.Relationship{Type: "workspace", ID: m.WorkspaceId.ValueStringPointer()}
	}
	if !m.ProjectID.IsNull() {
		rel["project"] = terrakube.Relationship{Type: "project", ID: m.ProjectID.ValueStringPointer()}
	}
	return rel
}
func (r *CollectionReferenceResource) ValidateConfig(ctx context.Context, q resource.ValidateConfigRequest, s *resource.ValidateConfigResponse) {
	var m CollectionReferenceResourceModel
	s.Diagnostics.Append(q.Config.Get(ctx, &m)...)
	if s.Diagnostics.HasError() || m.Scope.IsUnknown() {
		return
	}
	scope := m.Scope.ValueString()
	if m.Scope.IsNull() {
		scope = "WORKSPACE"
	}
	if scope != "WORKSPACE" && scope != "PROJECT" && scope != "ORGANIZATION" {
		s.Diagnostics.AddError("Invalid scope", "Choose WORKSPACE, PROJECT or ORGANIZATION.")
		return
	}
	if !m.ProjectID.IsUnknown() && (scope == "PROJECT") == m.ProjectID.IsNull() || !m.WorkspaceId.IsUnknown() && (scope == "WORKSPACE") == m.WorkspaceId.IsNull() {
		s.Diagnostics.AddError("Invalid collection target", "WORKSPACE needs only workspace_id, PROJECT needs only project_id and ORGANIZATION takes neither.")
	}
}
