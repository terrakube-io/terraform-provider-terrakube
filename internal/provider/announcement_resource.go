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
var _ resource.Resource = &AnnouncementResource{}
var _ resource.ResourceWithImportState = &AnnouncementResource{}
var _ resource.ResourceWithIdentity = &AnnouncementResource{}

type AnnouncementResource struct {
	client *terrakube.Client
}

type AnnouncementResourceModel struct {
	ID             types.String `tfsdk:"id"`
	OrganizationId types.String `tfsdk:"organization_id"`
	Title          types.String `tfsdk:"title"`
	Message        types.String `tfsdk:"message"`
	Severity       types.String `tfsdk:"severity"`
	ScheduleType   types.String `tfsdk:"schedule_type"`
	StartsAt       types.String `tfsdk:"starts_at"`
	EndsAt         types.String `tfsdk:"ends_at"`
	Active         types.Bool   `tfsdk:"active"`
	Dismissible    types.Bool   `tfsdk:"dismissible"`
}

func NewAnnouncementResource() resource.Resource {
	return &AnnouncementResource{}
}

func (r *AnnouncementResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_announcement"
}

func (r *AnnouncementResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage an organization announcement in Terrakube 2.35+. Scheduled announcements need both timestamps, with the end after the start.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Announcement Id",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"organization_id": schema.StringAttribute{
				Required:      true,
				Description:   "Terrakube organization id. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"title":         schema.StringAttribute{Required: true, Description: "Announcement title, up to 120 characters."},
			"message":       schema.StringAttribute{Required: true, Description: "Message shown to organization members."},
			"severity":      schema.StringAttribute{Optional: true, Computed: true, Description: "INFO, WARNING or CRITICAL."},
			"schedule_type": schema.StringAttribute{Optional: true, Computed: true, Description: "IMMEDIATE or SCHEDULED."},
			"starts_at":     schema.StringAttribute{Optional: true, Description: "Start time in UTC RFC 3339 format."},
			"ends_at":       schema.StringAttribute{Optional: true, Description: "End time in UTC RFC 3339 format."},
			"active":        schema.BoolAttribute{Optional: true, Computed: true, Description: "Whether the announcement is enabled."},
			"dismissible":   schema.BoolAttribute{Optional: true, Computed: true, Description: "Whether members can dismiss the announcement."},
		},
	}
}

func (r *AnnouncementResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics, "Announcement Resource")
}

func (r *AnnouncementResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AnnouncementResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.createString("title", plan.Title)
	attributes.createString("message", plan.Message)
	attributes.createString("severity", plan.Severity)
	attributes.createString("scheduleType", plan.ScheduleType)
	attributes.createString("startsAt", plan.StartsAt)
	attributes.createString("endsAt", plan.EndsAt)
	attributes.createBool("active", plan.Active)
	attributes.createBool("dismissible", plan.Dismissible)

	announcement, err := r.client.Announcements.CreateFields(ctx, plan.OrganizationId.ValueString(), terrakube.Patch{Attributes: attributes})
	if err != nil {
		reportClientError(&resp.Diagnostics, "creating announcement", err)
		return
	}

	plan.ID = types.StringValue(announcement.ID)
	setAnnouncementState(&plan, announcement)

	tflog.Info(ctx, "Announcement Resource Created", map[string]any{"success": true})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(announcementResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *AnnouncementResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AnnouncementResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Set the identity before anything can remove the resource: the framework rejects a read
	// that ends without one, also when the resource is gone.
	resp.Diagnostics.Append(announcementResourceIdentity.set(ctx, req.State, resp.Identity)...)

	announcement, err := r.client.Announcements.Get(ctx, state.OrganizationId.ValueString(), state.ID.ValueString())
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Announcement not found, removing from state", map[string]any{"id": state.ID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading announcement", err)
		return
	}

	setAnnouncementState(&state, announcement)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(announcementResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *AnnouncementResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AnnouncementResourceModel
	var state AnnouncementResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	attributes := patchAttributes{}
	attributes.updateString("title", plan.Title, state.Title)
	attributes.updateString("message", plan.Message, state.Message)
	attributes.updateString("severity", plan.Severity, state.Severity)
	attributes.updateString("scheduleType", plan.ScheduleType, state.ScheduleType)
	attributes.updateString("startsAt", plan.StartsAt, state.StartsAt)
	attributes.updateString("endsAt", plan.EndsAt, state.EndsAt)
	attributes.updateBool("active", plan.Active, state.Active)
	attributes.updateBool("dismissible", plan.Dismissible, state.Dismissible)

	organizationID, id := state.OrganizationId.ValueString(), state.ID.ValueString()
	announcement, err := r.client.Announcements.UpdateFields(ctx, organizationID, id, terrakube.Patch{Attributes: attributes})
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Announcement not found during update, removing from state", map[string]any{"id": id})
		resp.State.RemoveResource(ctx)
		return
	}
	if patchFailed(err) {
		reportClientError(&resp.Diagnostics, "updating announcement", err)
		return
	}

	announcement, err = readAfterPatch(announcement, func() (*terrakube.Announcement, error) {
		return r.client.Announcements.Get(ctx, organizationID, id)
	})
	if terrakube.IsNotFound(err) {
		tflog.Warn(ctx, "Announcement not found after update, removing from state", map[string]any{"id": id})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading announcement after update", err)
		return
	}

	plan.ID = types.StringValue(id)
	setAnnouncementState(&plan, announcement)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(announcementResourceIdentity.set(ctx, resp.State, resp.Identity)...)
}

func (r *AnnouncementResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data AnnouncementResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Announcements.Delete(ctx, data.OrganizationId.ValueString(), data.ID.ValueString())
	if reportDeleteError(&resp.Diagnostics, "deleting announcement", err) {
		return
	}

	tflog.Info(ctx, "Announcement Resource deleted", map[string]any{"success": true})
}

// announcementResourceIdentity identifies the resource by the parts of its import ID.
var announcementResourceIdentity = resourceIdentity{"organization_id", "id"}

func (r *AnnouncementResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	announcementResourceIdentity.schema(resp)
}

func (r *AnnouncementResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if announcementResourceIdentity.importFromIdentity(ctx, req, resp) {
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

func setAnnouncementState(m *AnnouncementResourceModel, item *terrakube.Announcement) {
	m.Title = types.StringPointerValue(item.Title)
	m.Message = types.StringPointerValue(item.Message)
	m.Severity = types.StringPointerValue(item.Severity)
	m.ScheduleType = types.StringPointerValue(item.ScheduleType)
	m.StartsAt = expiresAtState(m.StartsAt, item.StartsAt)
	m.EndsAt = expiresAtState(m.EndsAt, item.EndsAt)
	m.Active = types.BoolPointerValue(item.Active)
	m.Dismissible = types.BoolPointerValue(item.Dismissible)
}
