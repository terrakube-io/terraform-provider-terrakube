package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// workspaceCliSchemaAndType returns the resource's schema along with the
// tftypes.Object type it maps to, so tests can build raw plan/state values
// without hand-maintaining a duplicate of the attribute list.
func workspaceCliSchemaAndType(t *testing.T, ctx context.Context) (schema.Schema, tftypes.Object) {
	t.Helper()

	r := &WorkspaceCliResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics building schema: %v", schemaResp.Diagnostics)
	}

	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("expected schema type to be a tftypes.Object")
	}

	return schemaResp.Schema, objType
}

// TestWorkspaceCliResource_Create_OmitsRelationshipWhenFieldUnset mirrors
// TestWorkspaceVcsResource_Create_OmitsRelationshipWhenFieldUnset: project_id
// and agent_id are both Optional+Computed with no Default, so Terraform's
// plan leaves them *unknown* (not null) during Create when absent from
// config. A guard that only checks IsNull() would send a relationship with
// an empty id, which the API rejects.
func TestWorkspaceCliResource_Create_OmitsRelationshipWhenFieldUnset(t *testing.T) {
	tests := []struct {
		name            string
		attrName        string
		relationshipKey string
		getField        func(WorkspaceCliResourceModel) types.String
	}{
		{"project", "project_id", "project", func(m WorkspaceCliResourceModel) types.String { return m.ProjectId }},
		{"agent", "agent_id", "agent", func(m WorkspaceCliResourceModel) types.String { return m.AgentId }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, objType := workspaceCliSchemaAndType(t, ctx)

			const orgID = "org-1"

			var capturedBody []byte
			mux := http.NewServeMux()
			mux.HandleFunc("/api/v1/organization/"+orgID+"/workspace", func(w http.ResponseWriter, req *http.Request) {
				body, err := io.ReadAll(req.Body)
				if err != nil {
					t.Fatalf("reading request body: %v", err)
				}
				capturedBody = body
				fmt.Fprintf(w, `{"data":{"type":"workspace","id":"ws-created-1","attributes":{`+
					`"name":"my-workspace","description":null,"iacType":"terraform",`+
					`"terraformVersion":"1.12.0","executionMode":"remote"},`+
					`"relationships":{ "%s":{"data":null}}}}`, tc.relationshipKey)
			})

			server := httptest.NewServer(mux)
			defer server.Close()

			r := &WorkspaceCliResource{client: newTestClient(server.Client(), server.URL)}

			planValue := buildObjectValue(objType, map[string]tftypes.Value{
				"organization_id": tftypes.NewValue(tftypes.String, orgID),
				"name":            tftypes.NewValue(tftypes.String, "my-workspace"),
				"iac_version":     tftypes.NewValue(tftypes.String, "1.12.0"),
				"iac_type":        tftypes.NewValue(tftypes.String, "terraform"),
				"execution_mode":  tftypes.NewValue(tftypes.String, "remote"),
				// The attribute below is intentionally left unknown, matching what
				// Terraform actually produces for an Optional+Computed attribute
				// that's absent from config during Create (never null).
				tc.attrName: tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			})

			req := resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: planValue}}
			resp := &resource.CreateResponse{State: tfsdk.State{Schema: s}}

			r.Create(ctx, req, resp)

			if resp.Diagnostics.HasError() {
				t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
			}

			if strings.Contains(string(capturedBody), fmt.Sprintf(`"%s"`, tc.relationshipKey)) {
				t.Errorf("expected request body to omit the %s relationship when %s is unset, got: %s", tc.relationshipKey, tc.attrName, capturedBody)
			}

			var result WorkspaceCliResourceModel
			if diags := resp.State.Get(ctx, &result); diags.HasError() {
				t.Fatalf("reading resulting state: %v", diags)
			}

			if tc.getField(result).IsUnknown() {
				t.Errorf("expected %s to be resolved to null after create, but it is still unknown (Terraform's protocol rejects unknown values after apply)", tc.attrName)
			}
			if !tc.getField(result).IsNull() {
				t.Errorf("expected %s to be null after create since the API returned no %s, got: %v", tc.attrName, tc.relationshipKey, tc.getField(result))
			}
		})
	}
}

// workspaceCliFolderServer fakes the workspace endpoints: it serves the current folder and records
// the attributes of each create or update request, applying a folder it receives.
func workspaceCliFolderServer(t *testing.T, folder string, sent *map[string]any) *httptest.Server {
	t.Helper()

	handler := func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet {
			body, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatalf("reading request body: %v", err)
			}
			var doc struct {
				Data struct {
					Attributes map[string]any `json:"attributes"`
				} `json:"data"`
			}
			if err := json.Unmarshal(body, &doc); err != nil {
				t.Fatalf("decoding request body: %v", err)
			}
			*sent = doc.Data.Attributes
			if f, ok := doc.Data.Attributes["folder"].(string); ok {
				folder = f
			}
		}
		fmt.Fprintf(w, `{"data":{"type":"workspace","id":"ws-1","attributes":{"name":"my-workspace",`+
			`"iacType":"terraform","terraformVersion":"1.12.0","executionMode":"remote","folder":%q}}}`, folder)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/organization/org-1/workspace", handler)
	mux.HandleFunc("/api/v1/organization/org-1/workspace/ws-1", handler)

	return httptest.NewServer(mux)
}

func workspaceCliFolderValue(t *testing.T, ctx context.Context, state tfsdk.State) types.String {
	t.Helper()

	var model WorkspaceCliResourceModel
	if diags := state.Get(ctx, &model); diags.HasError() {
		t.Fatalf("reading resulting state: %v", diags)
	}
	return model.Folder
}

func TestWorkspaceCliResource_Schema_FolderHasNoStaticDefault(t *testing.T) {
	s, _ := workspaceCliSchemaAndType(t, context.Background())

	attr, ok := s.Attributes["folder"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected folder to be a string attribute")
	}
	if !attr.Optional || !attr.Computed {
		t.Errorf("expected folder to be optional and computed, got optional=%v computed=%v", attr.Optional, attr.Computed)
	}
	if attr.Default != nil {
		t.Errorf("expected folder to have no static default, got %v", attr.Default)
	}
}

func TestWorkspaceCliResource_Create_DefaultsFolderToRoot(t *testing.T) {
	ctx := context.Background()
	s, objType := workspaceCliSchemaAndType(t, ctx)

	var sent map[string]any
	server := workspaceCliFolderServer(t, "/", &sent)
	defer server.Close()

	r := &WorkspaceCliResource{client: newTestClient(server.Client(), server.URL)}

	plan := buildObjectValue(objType, map[string]tftypes.Value{
		"organization_id": tftypes.NewValue(tftypes.String, "org-1"),
		"name":            tftypes.NewValue(tftypes.String, "my-workspace"),
		"iac_version":     tftypes.NewValue(tftypes.String, "1.12.0"),
		"iac_type":        tftypes.NewValue(tftypes.String, "terraform"),
		"execution_mode":  tftypes.NewValue(tftypes.String, "remote"),
		"folder":          tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})

	resp := &resource.CreateResponse{State: tfsdk.State{Schema: s}}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: plan}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}

	if sent["folder"] != "/" {
		t.Errorf("expected Create to default folder to /, got attributes: %v", sent)
	}
	if got := workspaceCliFolderValue(t, ctx, resp.State); got.ValueString() != "/" {
		t.Errorf("expected folder in state to be /, got %v", got)
	}
}

func TestWorkspaceCliResource_Create_SendsFolder(t *testing.T) {
	ctx := context.Background()
	s, objType := workspaceCliSchemaAndType(t, ctx)

	var sent map[string]any
	server := workspaceCliFolderServer(t, "/", &sent)
	defer server.Close()

	r := &WorkspaceCliResource{client: newTestClient(server.Client(), server.URL)}

	plan := buildObjectValue(objType, map[string]tftypes.Value{
		"organization_id": tftypes.NewValue(tftypes.String, "org-1"),
		"name":            tftypes.NewValue(tftypes.String, "my-workspace"),
		"iac_version":     tftypes.NewValue(tftypes.String, "1.12.0"),
		"iac_type":        tftypes.NewValue(tftypes.String, "terraform"),
		"execution_mode":  tftypes.NewValue(tftypes.String, "remote"),
		"folder":          tftypes.NewValue(tftypes.String, "/services/payments-api"),
	})

	resp := &resource.CreateResponse{State: tfsdk.State{Schema: s}}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: plan}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
	}

	if sent["folder"] != "/services/payments-api" {
		t.Errorf("expected the request to send folder, got attributes: %v", sent)
	}
	if got := workspaceCliFolderValue(t, ctx, resp.State); got.ValueString() != "/services/payments-api" {
		t.Errorf("expected folder in state to be /services/payments-api, got %v", got)
	}
}

func TestWorkspaceCliResource_Read_RefreshesFolder(t *testing.T) {
	ctx := context.Background()
	s, objType := workspaceCliSchemaAndType(t, ctx)

	var sent map[string]any
	server := workspaceCliFolderServer(t, "/changed-outside-terraform", &sent)
	defer server.Close()

	r := &WorkspaceCliResource{client: newTestClient(server.Client(), server.URL)}

	state := buildObjectValue(objType, map[string]tftypes.Value{
		"id":              tftypes.NewValue(tftypes.String, "ws-1"),
		"organization_id": tftypes.NewValue(tftypes.String, "org-1"),
		"folder":          tftypes.NewValue(tftypes.String, "/services/payments-api"),
	})

	resp := &resource.ReadResponse{State: tfsdk.State{Schema: s, Raw: state}}
	r.Read(ctx, resource.ReadRequest{State: tfsdk.State{Schema: s, Raw: state}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}

	if got := workspaceCliFolderValue(t, ctx, resp.State); got.ValueString() != "/changed-outside-terraform" {
		t.Errorf("expected Read to refresh folder from the API, got %v", got)
	}
}

func TestWorkspaceCliResource_Update_SendsFolder(t *testing.T) {
	ctx := context.Background()
	s, objType := workspaceCliSchemaAndType(t, ctx)

	var sent map[string]any
	server := workspaceCliFolderServer(t, "/old", &sent)
	defer server.Close()

	r := &WorkspaceCliResource{client: newTestClient(server.Client(), server.URL)}

	values := func(folder string) tftypes.Value {
		return buildObjectValue(objType, map[string]tftypes.Value{
			"id":              tftypes.NewValue(tftypes.String, "ws-1"),
			"organization_id": tftypes.NewValue(tftypes.String, "org-1"),
			"name":            tftypes.NewValue(tftypes.String, "my-workspace"),
			"iac_version":     tftypes.NewValue(tftypes.String, "1.12.0"),
			"iac_type":        tftypes.NewValue(tftypes.String, "terraform"),
			"execution_mode":  tftypes.NewValue(tftypes.String, "remote"),
			"folder":          tftypes.NewValue(tftypes.String, folder),
		})
	}

	req := resource.UpdateRequest{
		State:  tfsdk.State{Schema: s, Raw: values("/old")},
		Plan:   tfsdk.Plan{Schema: s, Raw: values("/new")},
		Config: tfsdk.Config{Schema: s, Raw: values("/new")},
	}
	resp := &resource.UpdateResponse{State: tfsdk.State{Schema: s, Raw: values("/old")}}

	r.Update(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}

	if sent["folder"] != "/new" {
		t.Errorf("expected the request to send folder /new, got attributes: %v", sent)
	}
	if got := workspaceCliFolderValue(t, ctx, resp.State); got.ValueString() != "/new" {
		t.Errorf("expected folder in state to be /new, got %v", got)
	}
}

func TestWorkspaceCliResource_Update_DescriptionOnlyPreservesFolder(t *testing.T) {
	ctx := context.Background()
	s, objType := workspaceCliSchemaAndType(t, ctx)

	var sent map[string]any
	const folder = "/services/payments-api"
	server := workspaceCliFolderServer(t, folder, &sent)
	defer server.Close()

	r := &WorkspaceCliResource{client: newTestClient(server.Client(), server.URL)}

	values := func(description string) tftypes.Value {
		return buildObjectValue(objType, map[string]tftypes.Value{
			"id":              tftypes.NewValue(tftypes.String, "ws-1"),
			"organization_id": tftypes.NewValue(tftypes.String, "org-1"),
			"name":            tftypes.NewValue(tftypes.String, "my-workspace"),
			"description":     tftypes.NewValue(tftypes.String, description),
			"iac_version":     tftypes.NewValue(tftypes.String, "1.12.0"),
			"iac_type":        tftypes.NewValue(tftypes.String, "terraform"),
			"execution_mode":  tftypes.NewValue(tftypes.String, "remote"),
			"folder":          tftypes.NewValue(tftypes.String, folder),
		})
	}

	req := resource.UpdateRequest{
		State:  tfsdk.State{Schema: s, Raw: values("old description")},
		Plan:   tfsdk.Plan{Schema: s, Raw: values("new description")},
		Config: tfsdk.Config{Schema: s, Raw: values("new description")},
	}
	resp := &resource.UpdateResponse{State: tfsdk.State{Schema: s, Raw: values("old description")}}

	r.Update(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}

	if _, ok := sent["folder"]; ok {
		t.Errorf("expected description-only update not to send folder, got attributes: %v", sent)
	}
	if got := workspaceCliFolderValue(t, ctx, resp.State); got.ValueString() != folder {
		t.Errorf("expected folder in state to remain %q, got %v", folder, got)
	}
}
