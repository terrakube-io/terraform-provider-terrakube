package provider

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tk "github.com/terrakube-io/terrakube-go"
	"strings"
)

// Each binding owns a single field. Parent creation never requires a child ID.
type defaultAssignment struct {
	client *tk.Client
	agent  bool
}
type defaultModel struct {
	Organization types.String `tfsdk:"organization_id"`
	Project      types.String `tfsdk:"project_id"`
	Agent        types.String `tfsdk:"agent_id"`
}

func NewDefaultProjectResource() resource.Resource { return &defaultAssignment{} }

func NewDefaultAgentResource() resource.Resource { return &defaultAssignment{agent: true} }

func (r *defaultAssignment) Metadata(_ context.Context, q resource.MetadataRequest, s *resource.MetadataResponse) {
	s.TypeName = q.ProviderTypeName + "_default_project"
	if r.agent {
		s.TypeName = q.ProviderTypeName + "_default_agent"
	}
}

func (r *defaultAssignment) Configure(_ context.Context, q resource.ConfigureRequest, s *resource.ConfigureResponse) {
	r.client = configuredClient(q.ProviderData, &s.Diagnostics, "Default assignment")
}

func (r *defaultAssignment) Schema(_ context.Context, _ resource.SchemaRequest, s *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	a := map[string]schema.Attribute{"organization_id": schema.StringAttribute{Required: true, PlanModifiers: replace, Description: "Organization that owns the assignment. Changing this forces a new resource."}}
	a["id"] = schema.StringAttribute{Computed: true, Description: "Organization ID, followed by a comma and project ID for project agents."}
	s.Schema = schema.Schema{Attributes: a, Description: "Sets the default project in Terrakube 2.35+. Setting this can migrate existing workspaces. Removing the assignment clears the default without undoing migrations."}
	if r.agent {
		s.Schema.Description = "Sets the default agent for one organization or project in Terrakube 2.35+. Disable project agent inheritance to use a project override."
		a["agent_id"] = schema.StringAttribute{Required: true, Description: "Agent to use by default."}
		a["project_id"] = schema.StringAttribute{Optional: true, PlanModifiers: replace, Description: "Project to configure. Omit for the organization default. Changing this forces a new resource."}
	} else {
		a["project_id"] = schema.StringAttribute{Required: true, Description: "Project to use by default."}
	}
}

func (r *defaultAssignment) patch(m defaultModel, remove bool) tk.Patch {
	if r.agent {
		id := m.Agent.ValueStringPointer()
		if remove {
			id = nil
		}
		return tk.Patch{Relationships: map[string]tk.Relationship{"defaultAgent": {Type: "agent", ID: id}}}
	}
	var id any = m.Project.ValueString()
	if remove {
		id = nil
	}
	return tk.Patch{Attributes: map[string]any{"default_project_id": id}}
}

func (r *defaultAssignment) write(ctx context.Context, m defaultModel, remove bool) error {
	p := r.patch(m, remove)
	var err error
	if r.agent && !m.Project.IsNull() {
		_, err = r.client.Projects.UpdateFields(ctx, m.Organization.ValueString(), m.Project.ValueString(), p)
	} else {
		_, err = r.client.Organizations.UpdateFields(ctx, m.Organization.ValueString(), p)
	}
	if !patchFailed(err) {
		return nil
	}
	return err
}

type defaultReader interface {
	GetAttribute(context.Context, path.Path, any) diag.Diagnostics
}

func (r *defaultAssignment) load(ctx context.Context, src defaultReader, m *defaultModel) diag.Diagnostics {
	d := src.GetAttribute(ctx, path.Root("organization_id"), &m.Organization)
	d.Append(src.GetAttribute(ctx, path.Root("project_id"), &m.Project)...)
	if r.agent {
		d.Append(src.GetAttribute(ctx, path.Root("agent_id"), &m.Agent)...)
	}
	return d
}

func (r *defaultAssignment) save(ctx context.Context, dst *tfsdk.State, m defaultModel) diag.Diagnostics {
	d := dst.SetAttribute(ctx, path.Root("organization_id"), m.Organization)
	d.Append(dst.SetAttribute(ctx, path.Root("project_id"), m.Project)...)
	if r.agent {
		d.Append(dst.SetAttribute(ctx, path.Root("agent_id"), m.Agent)...)
	}
	id := m.Organization.ValueString()
	if r.agent && !m.Project.IsNull() {
		id += "," + m.Project.ValueString()
	}
	d.Append(dst.SetAttribute(ctx, path.Root("id"), id)...)
	return d
}

func (r *defaultAssignment) Create(ctx context.Context, q resource.CreateRequest, s *resource.CreateResponse) {
	var m defaultModel
	s.Diagnostics.Append(r.load(ctx, q.Plan, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, m, false); err != nil {
		reportClientError(&s.Diagnostics, "setting default", err)
		return
	}
	s.Diagnostics.Append(r.save(ctx, &s.State, m)...)
	s.Diagnostics.Append(defaultIdentity.set(ctx, s.State, s.Identity)...)
}

func (r *defaultAssignment) Update(ctx context.Context, q resource.UpdateRequest, s *resource.UpdateResponse) {
	var m defaultModel
	s.Diagnostics.Append(r.load(ctx, q.Plan, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, m, false); err != nil {
		reportClientError(&s.Diagnostics, "changing default", err)
		return
	}
	s.Diagnostics.Append(r.save(ctx, &s.State, m)...)
	s.Diagnostics.Append(defaultIdentity.set(ctx, s.State, s.Identity)...)
}

func (r *defaultAssignment) Read(ctx context.Context, q resource.ReadRequest, s *resource.ReadResponse) {
	var m defaultModel
	s.Diagnostics.Append(r.load(ctx, q.State, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	s.Diagnostics.Append(defaultIdentity.set(ctx, q.State, s.Identity)...)
	var a *tk.Agent
	var err error
	if r.agent && !m.Project.IsNull() {
		var project *tk.Project
		project, err = r.client.Projects.Get(ctx, m.Organization.ValueString(), m.Project.ValueString())
		if err == nil {
			a = project.DefaultAgent
		}
	} else {
		var org *tk.Organization
		org, err = r.client.Organizations.Get(ctx, m.Organization.ValueString())
		if err == nil {
			a = org.DefaultAgent
			if !r.agent {
				m.Project = types.StringPointerValue(org.DefaultProjectID)
			}
		}
	}
	if tk.IsNotFound(err) {
		s.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		reportClientError(&s.Diagnostics, "reading default", err)
		return
	}
	if r.agent {
		if a == nil {
			s.State.RemoveResource(ctx)
			return
		}
		m.Agent = types.StringValue(a.ID)
	} else if m.Project.ValueString() == "" {
		s.State.RemoveResource(ctx)
		return
	}
	s.Diagnostics.Append(r.save(ctx, &s.State, m)...)
	s.Diagnostics.Append(defaultIdentity.set(ctx, s.State, s.Identity)...)
}

func (r *defaultAssignment) Delete(ctx context.Context, q resource.DeleteRequest, s *resource.DeleteResponse) {
	var m defaultModel
	s.Diagnostics.Append(r.load(ctx, q.State, &m)...)
	if s.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, m, true); err != nil && !tk.IsNotFound(err) {
		reportClientError(&s.Diagnostics, "clearing default", err)
	}
}

func (r *defaultAssignment) ImportState(ctx context.Context, q resource.ImportStateRequest, s *resource.ImportStateResponse) {
	if q.ID == "" && q.Identity != nil {
		s.Diagnostics.Append(q.Identity.GetAttribute(ctx, path.Root("id"), &q.ID)...)
		if s.Diagnostics.HasError() {
			return
		}
	}
	keys := []string{"organization_id"}
	if r.agent && strings.Contains(q.ID, ",") {
		keys = append(keys, "project_id")
	}
	importParts(ctx, q, s, keys...)
	if !s.Diagnostics.HasError() {
		s.Diagnostics.Append(s.State.SetAttribute(ctx, path.Root("id"), q.ID)...)
	}
}

func importParts(ctx context.Context, q resource.ImportStateRequest, s *resource.ImportStateResponse, keys ...string) {
	parts := strings.Split(q.ID, ",")
	if len(parts) != len(keys) || strings.Contains(","+q.ID+",", ",,") {
		s.Diagnostics.AddError("Invalid import ID", "Expected "+strings.Join(keys, ","))
		return
	}
	for i, k := range keys {
		s.Diagnostics.Append(s.State.SetAttribute(ctx, path.Root(k), parts[i])...)
	}
}

var defaultIdentity = resourceIdentity{"id"}

func (r *defaultAssignment) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, s *resource.IdentitySchemaResponse) {
	defaultIdentity.schema(s)
}
