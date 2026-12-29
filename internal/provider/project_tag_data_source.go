package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	terrakube "github.com/terrakube-io/terrakube-go"
)

var (
	_ datasource.DataSource              = &ProjectTagDataSource{}
	_ datasource.DataSourceWithConfigure = &ProjectTagDataSource{}
)

type ProjectTagDataSourceModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	OrganizationId types.String `tfsdk:"organization_id"`
	ProjectId      types.String `tfsdk:"project_id"`
	TagID          types.String `tfsdk:"tag_id"`
	Value          types.String `tfsdk:"value"`
}

type ProjectTagDataSource struct {
	client *terrakube.Client
}

func NewProjectTagDataSource() datasource.DataSource {
	return &ProjectTagDataSource{}
}

func (d *ProjectTagDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_tag"
}

func (d *ProjectTagDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Query a tag attached to a Terrakube project by the tag name.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Project Tag Id",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the tag",
			},
			"organization_id": schema.StringAttribute{
				Required:    true,
				Description: "Terrakube organization id",
			},
			"project_id": schema.StringAttribute{
				Required:    true,
				Description: "Terrakube project id",
			},
			"tag_id": schema.StringAttribute{
				Computed:    true,
				Description: "Organization Tag Id",
			},
			"value": schema.StringAttribute{
				Computed:    true,
				Description: "Value of a key/value tag (Terrakube 2.35.0+). Null for a key-only tag, or on older Terrakube versions.",
			},
		},
	}
}

func (d *ProjectTagDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics, "Project Tag Data Source")
}

func (d *ProjectTagDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state ProjectTagDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	organizationId := state.OrganizationId.ValueString()
	projectId := state.ProjectId.ValueString()
	name := state.Name.ValueString()

	// 1. Resolve the organization tag id from the tag name
	tags, err := d.client.Tags.List(ctx, organizationId, &terrakube.ListOptions{Filter: "name==" + rsqlQuote(name)})
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading organization tag", err)
		return
	}

	tagId := ""
	for _, data := range tags {
		if data != nil && data.Name == name {
			tagId = data.ID
			break
		}
	}
	if tagId == "" {
		resp.Diagnostics.AddError("Tag Not Found", fmt.Sprintf("Tag %s was not found in organization %s.", name, organizationId))
		return
	}

	// 2. Find the project tag that references the organization tag.
	// Filtering is done client side so it does not depend on server side filter support.
	projectTags, err := d.client.ProjectTags.List(ctx, organizationId, projectId, nil)
	if err != nil {
		reportClientError(&resp.Diagnostics, "reading project tag", err)
		return
	}

	for _, data := range projectTags {
		if data != nil && data.TagID == tagId {
			state.ID = types.StringValue(data.ID)
			state.TagID = types.StringValue(data.TagID)
			state.Value = projectTagValue(data.Value)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}

	resp.Diagnostics.AddError("Project Tag Not Found", fmt.Sprintf("Tag %s is not attached to project %s.", name, projectId))
}
