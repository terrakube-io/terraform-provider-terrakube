package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const organizationSettingsTestID = "00000000-0000-0000-0000-000000000001"

func organizationSettingsSchemaAndType(t *testing.T, ctx context.Context) (schema.Schema, tftypes.Object) {
	t.Helper()

	r := &OrganizationSettingsResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics building schema: %v", schemaResp.Diagnostics)
	}

	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("expected schema type to be a tftypes.Object")
	}
	return schemaResp.Schema, objType
}

func managedInCodeObjectForTest(t *testing.T, repositoryURL, settingsMode string) types.Object {
	t.Helper()
	value, diags := types.ObjectValue(
		map[string]attr.Type{
			"repository_url": types.StringType,
			"settings_mode":  types.StringType,
		},
		map[string]attr.Value{
			"repository_url": types.StringValue(repositoryURL),
			"settings_mode":  types.StringValue(settingsMode),
		},
	)
	if diags.HasError() {
		t.Fatalf("creating managed_in_code test value: %v", diags)
	}
	return value
}

func TestOrganizationSettingsAPIRoundTrip(t *testing.T) {
	var gotPatch map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("Authorization = %q, want Bearer test-token", r.Header.Get("Authorization"))
		}
		if r.Header.Get("User-Agent") != "terraform-provider-terrakube/test" {
			t.Errorf("User-Agent = %q, want terraform-provider-terrakube/test", r.Header.Get("User-Agent"))
		}

		switch r.Method {
		case http.MethodGet:
			if r.URL.Path != "/tenant/api/v1/organization/"+organizationSettingsTestID {
				t.Errorf("GET path = %q", r.URL.Path)
			}
			if r.URL.Query().Get("include") != "defaultAgent" {
				t.Errorf("GET include = %q, want defaultAgent", r.URL.Query().Get("include"))
			}
			w.Header().Set("Content-Type", organizationSettingsMediaType)
			_, _ = fmt.Fprintf(w, `{"data":{"type":"organization","id":%q,"attributes":{"default_project_id":"project-1","projectLandingTab":"teams","managedInCodeRepository":"https://github.com/example/config","managedInCodeMode":"readonly","prApplyMinRequirement":"APPROVED","executionMode":"local"},"relationships":{"defaultAgent":{"data":{"type":"agent","id":"agent-1"}}}}}`, organizationSettingsTestID)
		case http.MethodPatch:
			if r.URL.Path != "/tenant/api/v1/organization/"+organizationSettingsTestID {
				t.Errorf("PATCH path = %q", r.URL.Path)
			}
			if r.Header.Get("Content-Type") != organizationSettingsMediaType {
				t.Errorf("Content-Type = %q, want %q", r.Header.Get("Content-Type"), organizationSettingsMediaType)
			}
			if err := json.NewDecoder(r.Body).Decode(&gotPatch); err != nil {
				t.Errorf("decoding PATCH body: %v", err)
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusTeapot)
		}
	}))
	defer server.Close()

	api, err := newOrganizationSettingsAPI(server.URL+"/tenant", "test-token", "terraform-provider-terrakube/test", false)
	if err != nil {
		t.Fatalf("newOrganizationSettingsAPI: %v", err)
	}

	settings, err := api.read(context.Background(), organizationSettingsTestID)
	if err != nil {
		t.Fatalf("read organization settings: %v", err)
	}
	want := &organizationSettings{
		DefaultProjectID:        "project-1",
		ProjectLandingTab:       "teams",
		ManagedInCodeRepository: "https://github.com/example/config",
		ManagedInCodeMode:       "readonly",
		PrApplyMinRequirement:   "APPROVED",
		ExecutionMode:           "local",
		DefaultAgentPoolID:      "agent-1",
	}
	if !reflect.DeepEqual(settings, want) {
		t.Errorf("read settings = %#v, want %#v", settings, want)
	}

	if err := api.update(context.Background(), organizationSettingsTestID,
		map[string]any{"default_project_id": nil, "executionMode": "remote"},
		map[string]any{"defaultAgent": map[string]any{"data": nil}},
	); err != nil {
		t.Fatalf("update organization settings: %v", err)
	}
	data, _ := gotPatch["data"].(map[string]any)
	attributes, _ := data["attributes"].(map[string]any)
	if !reflect.DeepEqual(attributes, map[string]any{"default_project_id": nil, "executionMode": "remote"}) {
		t.Errorf("PATCH attributes = %#v", attributes)
	}
	relationships, _ := data["relationships"].(map[string]any)
	agent, _ := relationships["defaultAgent"].(map[string]any)
	if data["type"] != "organization" || data["id"] != organizationSettingsTestID || agent["data"] != nil {
		t.Errorf("PATCH resource = %#v", data)
	}
}

func TestOrganizationSettingsAPIReportsActiveRunConflict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = fmt.Fprint(w, `{"errors":[{"detail":"Execution mode cannot change while a workspace run is active."}]}`)
	}))
	defer server.Close()

	api, err := newOrganizationSettingsAPI(server.URL, "test-token", "terraform-provider-terrakube/test", false)
	if err != nil {
		t.Fatalf("newOrganizationSettingsAPI: %v", err)
	}
	err = api.update(context.Background(), organizationSettingsTestID, map[string]any{"executionMode": "local"}, nil)
	var apiErr *organizationSettingsAPIError
	if !errors.As(err, &apiErr) || apiErr.statusCode != http.StatusConflict {
		t.Fatalf("update error = %v, want HTTP 409 API error", err)
	}
	if detail := apiErrorDetail(apiErr.body); !strings.Contains(detail, "workspace run is active") {
		t.Errorf("error detail = %q, want active-run explanation", detail)
	}
}

func TestOrganizationSettingsAPIHonorsInsecureTLS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", organizationSettingsMediaType)
		_, _ = fmt.Fprintf(w, `{"data":{"type":"organization","id":%q,"attributes":{"executionMode":"remote"}}}`, organizationSettingsTestID)
	}))
	defer server.Close()

	api, err := newOrganizationSettingsAPI(server.URL, "test-token", "terraform-provider-terrakube/test", true)
	if err != nil {
		t.Fatalf("newOrganizationSettingsAPI: %v", err)
	}
	if _, err := api.read(context.Background(), organizationSettingsTestID); err != nil {
		t.Fatalf("read with insecure_http_client: %v", err)
	}
}

func TestOrganizationSettingsPatchMappingsAndExplicitResets(t *testing.T) {
	state := &OrganizationSettingsResourceModel{
		DefaultProjectID:      types.StringValue("project-1"),
		ProjectLandingTab:     types.StringValue("overview"),
		ManagedInCode:         managedInCodeObjectForTest(t, "https://github.com/example/config", "notice"),
		PRCommentApplyMinimum: types.StringValue("write_access"),
		DefaultExecutionMode:  types.StringValue("remote"),
		DefaultAgentPoolID:    types.StringValue("agent-1"),
	}
	plan := &OrganizationSettingsResourceModel{
		DefaultProjectID:      types.StringValue(""),
		ProjectLandingTab:     types.StringValue("general"),
		ManagedInCode:         managedInCodeObjectForTest(t, "", "read_only"),
		PRCommentApplyMinimum: types.StringValue("approved_pull_request"),
		DefaultExecutionMode:  types.StringValue("local"),
		DefaultAgentPoolID:    types.StringValue(""),
	}
	var diags diag.Diagnostics
	attributes, relationships := organizationSettingsPatch(plan, state, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected patch diagnostics: %v", diags)
	}

	wantAttributes := map[string]any{
		"default_project_id":      nil,
		"projectLandingTab":       "general",
		"managedInCodeRepository": nil,
		"managedInCodeMode":       "readonly",
		"prApplyMinRequirement":   "APPROVED",
		"executionMode":           "local",
	}
	if !reflect.DeepEqual(attributes, wantAttributes) {
		t.Errorf("attributes = %#v, want %#v", attributes, wantAttributes)
	}
	if !reflect.DeepEqual(relationships, map[string]any{"defaultAgent": map[string]any{"data": nil}}) {
		t.Errorf("relationships = %#v, want cleared defaultAgent", relationships)
	}

	plan.DefaultAgentPoolID = types.StringValue("agent-2")
	_, relationships = organizationSettingsPatch(plan, state, &diags)
	if !reflect.DeepEqual(relationships, map[string]any{
		"defaultAgent": map[string]any{"data": map[string]string{"type": "agent", "id": "agent-2"}},
	}) {
		t.Errorf("agent pool selection relationship = %#v", relationships)
	}
	plan.DefaultProjectID = types.StringValue("project-2")
	attributes, _ = organizationSettingsPatch(plan, state, &diags)
	if attributes["default_project_id"] != "project-2" {
		t.Errorf("default project API attribute = %#v, want project-2", attributes["default_project_id"])
	}

	emptyPlan := &OrganizationSettingsResourceModel{
		DefaultProjectID:      types.StringNull(),
		ProjectLandingTab:     types.StringNull(),
		ManagedInCode:         types.ObjectNull(map[string]attr.Type{"repository_url": types.StringType, "settings_mode": types.StringType}),
		PRCommentApplyMinimum: types.StringNull(),
		DefaultExecutionMode:  types.StringNull(),
		DefaultAgentPoolID:    types.StringNull(),
	}
	attributes, relationships = organizationSettingsPatch(emptyPlan, nil, &diag.Diagnostics{})
	if len(attributes) != 0 || len(relationships) != 0 {
		t.Errorf("omitted settings patch = %#v / %#v, want no API changes", attributes, relationships)
	}
}

func TestOrganizationSettingsResourceCreateReadImportAndNoOpDelete(t *testing.T) {
	ctx := context.Background()
	schemaValue, objType := organizationSettingsSchemaAndType(t, ctx)

	apiCalls := 0
	executionMode := "remote"
	managedRepository := "https://github.com/example/config"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiCalls++
		switch r.Method {
		case http.MethodPatch:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decoding PATCH body: %v", err)
			}
			data, _ := body["data"].(map[string]any)
			attributes, _ := data["attributes"].(map[string]any)
			if attributes["executionMode"] != "remote" || attributes["managedInCodeRepository"] != managedRepository {
				t.Errorf("unexpected create attributes: %#v", attributes)
			}
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			w.Header().Set("Content-Type", organizationSettingsMediaType)
			_, _ = fmt.Fprintf(w, `{"data":{"type":"organization","id":%q,"attributes":{"default_project_id":null,"projectLandingTab":"overview","managedInCodeRepository":%q,"managedInCodeMode":"warn","prApplyMinRequirement":"WRITE","executionMode":%q},"relationships":{"defaultAgent":{"data":null}}}}`, organizationSettingsTestID, managedRepository, executionMode)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusTeapot)
		}
	}))
	defer server.Close()

	api, err := newOrganizationSettingsAPI(server.URL, "test-token", "terraform-provider-terrakube/test", false)
	if err != nil {
		t.Fatalf("newOrganizationSettingsAPI: %v", err)
	}
	r := &OrganizationSettingsResource{api: api}

	managedType, ok := objType.AttributeTypes["managed_in_code"].(tftypes.Object)
	if !ok {
		t.Fatal("managed_in_code must be an object")
	}
	managedValue := tftypes.NewValue(managedType, map[string]tftypes.Value{
		"repository_url": tftypes.NewValue(tftypes.String, "https://github.com/example/config"),
		"settings_mode":  tftypes.NewValue(tftypes.String, "notice"),
	})
	plan := buildObjectValue(objType, map[string]tftypes.Value{
		"id":                       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"organization_id":          tftypes.NewValue(tftypes.String, organizationSettingsTestID),
		"default_project_id":       tftypes.NewValue(tftypes.String, nil),
		"project_landing_tab":      tftypes.NewValue(tftypes.String, "overview"),
		"managed_in_code":          managedValue,
		"pr_comment_apply_minimum": tftypes.NewValue(tftypes.String, "write_access"),
		"default_execution_mode":   tftypes.NewValue(tftypes.String, "remote"),
		"default_agent_pool_id":    tftypes.NewValue(tftypes.String, nil),
	})
	req := resource.CreateRequest{
		Plan: tfsdk.Plan{Schema: schemaValue, Raw: plan},
	}
	resp := &resource.CreateResponse{State: tfsdk.State{Schema: schemaValue, Raw: tftypes.NewValue(objType, nil)}}
	r.Create(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", resp.Diagnostics)
	}

	var state OrganizationSettingsResourceModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("reading created state: %v", diags)
	}
	if state.ID.ValueString() != organizationSettingsTestID || state.DefaultExecutionMode.ValueString() != "remote" {
		t.Errorf("created state ID/mode = %q/%q", state.ID.ValueString(), state.DefaultExecutionMode.ValueString())
	}
	if state.ManagedInCode.IsNull() || state.ManagedInCode.IsUnknown() {
		t.Fatal("managed_in_code should be populated from the API")
	}

	executionMode = "local"
	readResp := &resource.ReadResponse{State: resp.State}
	r.Read(ctx, resource.ReadRequest{State: resp.State}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics: %v", readResp.Diagnostics)
	}
	var drifted OrganizationSettingsResourceModel
	if diags := readResp.State.Get(ctx, &drifted); diags.HasError() {
		t.Fatalf("reading refreshed state: %v", diags)
	}
	if drifted.DefaultExecutionMode.ValueString() != "local" {
		t.Errorf("Read execution mode = %q, want local", drifted.DefaultExecutionMode.ValueString())
	}

	importResp := &resource.ImportStateResponse{State: tfsdk.State{Schema: schemaValue, Raw: tftypes.NewValue(objType, nil)}}
	r.ImportState(ctx, resource.ImportStateRequest{ID: organizationSettingsTestID}, importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatalf("ImportState diagnostics: %v", importResp.Diagnostics)
	}
	var imported OrganizationSettingsResourceModel
	if diags := importResp.State.Get(ctx, &imported); diags.HasError() {
		t.Fatalf("reading imported state: %v", diags)
	}
	if imported.OrganizationID.ValueString() != organizationSettingsTestID {
		t.Errorf("imported organization_id = %q, want the imported UUID", imported.OrganizationID.ValueString())
	}

	r.Delete(ctx, resource.DeleteRequest{State: resp.State}, &resource.DeleteResponse{State: resp.State})
	if apiCalls != 3 {
		t.Errorf("API calls = %d, want 3 (PATCH, GET, GET; Delete must preserve settings)", apiCalls)
	}
}

func TestOrganizationSettingsResourceRejectsEmptyImportID(t *testing.T) {
	ctx := context.Background()
	schemaValue, objType := organizationSettingsSchemaAndType(t, ctx)
	resp := &resource.ImportStateResponse{State: tfsdk.State{Schema: schemaValue, Raw: tftypes.NewValue(objType, nil)}}

	(&OrganizationSettingsResource{}).ImportState(ctx, resource.ImportStateRequest{ID: "not-an-organization-uuid"}, resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "organization UUID") {
		t.Fatalf("ImportState diagnostics = %v, want missing organization UUID error", resp.Diagnostics)
	}
}
