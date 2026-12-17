package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Terrakube cannot delete an organization, so the resource disables it with a PATCH.
func TestOrganizationResource(t *testing.T) {
	str := func(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	runCrudResourceTests(t, crudResourceCase{
		itemType:   "organization",
		collection: "/api/v1/organization",
		newSource: func(c *http.Client, endpoint string) resource.Resource {
			return &OrganizationResource{client: newTestClient(c, endpoint)}
		},
		noOrganization: true,
		create: map[string]tftypes.Value{
			"name":           str("platform"),
			"description":    str("Platform engineering"),
			"execution_mode": str("remote"),
			"icon":           str("cloud"),
		},
		wantSent:      map[string]any{"name": "platform", "description": "Platform engineering", "executionMode": "remote", "icon": "cloud"},
		wantCreated:   map[string]string{"name": "platform", "description": "Platform engineering", "execution_mode": "remote", "icon": "cloud"},
		drift:         map[string]any{"executionMode": "local"},
		wantDrifted:   map[string]string{"execution_mode": "local", "name": "platform"},
		update:        map[string]tftypes.Value{"description": str("Platform and SRE")},
		wantSentPatch: map[string]any{"description": "Platform and SRE"},
		wantUpdated:   map[string]string{"description": "Platform and SRE"},

		deleteMethod:      http.MethodPatch,
		wantSentDelete:    map[string]any{"disabled": true},
		deleteMissingIsOK: true,

		importID:     "item-9",
		wantImported: map[string]string{"id": "item-9"},
	})
}

func TestOrganizationResourceExecutionModeOptionalPreservesServerValue(t *testing.T) {
	ctx := context.Background()
	r := &OrganizationResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", schemaResp.Diagnostics)
	}

	executionModeAttr, ok := schemaResp.Schema.Attributes["execution_mode"].(schema.StringAttribute)
	if !ok {
		t.Fatal("execution_mode must be a string attribute")
	}
	if !executionModeAttr.Optional || !executionModeAttr.Computed {
		t.Fatal("execution_mode must be optional and computed")
	}

	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("organization schema must be an object")
	}
	var gotCreateAttributes, gotUpdateAttributes map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		data, _ := body["data"].(map[string]any)
		attributes, _ := data["attributes"].(map[string]any)
		switch req.Method {
		case http.MethodPost:
			gotCreateAttributes = attributes
			w.Header().Set("Content-Type", "application/vnd.api+json")
			w.WriteHeader(http.StatusCreated)
			_, _ = fmt.Fprint(w, `{"data":{"type":"organization","id":"org-1","attributes":{"name":"platform","executionMode":"local"}}}`)
		case http.MethodPatch:
			gotUpdateAttributes = attributes
			w.Header().Set("Content-Type", "application/vnd.api+json")
			_, _ = fmt.Fprint(w, `{"data":{"type":"organization","id":"org-1","attributes":{"name":"platform","description":"updated","executionMode":"local"}}}`)
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusTeapot)
		}
	}))
	defer server.Close()
	r.client = newTestClient(server.Client(), server.URL)

	createPlan := buildObjectValue(objType, map[string]tftypes.Value{
		"id":   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"name": tftypes.NewValue(tftypes.String, "platform"),
	})
	createResp := &resource.CreateResponse{State: tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(objType, nil),
	}}
	r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: createPlan}}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", createResp.Diagnostics)
	}
	if _, exists := gotCreateAttributes["executionMode"]; exists {
		t.Errorf("Create sent executionMode despite it being omitted: %#v", gotCreateAttributes)
	}
	var created OrganizationResourceModel
	if diags := createResp.State.Get(ctx, &created); diags.HasError() {
		t.Fatalf("reading created state: %v", diags)
	}
	if created.ExecutionMode.ValueString() != "local" {
		t.Errorf("created execution_mode = %q, want server default local", created.ExecutionMode.ValueString())
	}

	updatePlan := buildObjectValue(objType, map[string]tftypes.Value{
		"id":             tftypes.NewValue(tftypes.String, "org-1"),
		"name":           tftypes.NewValue(tftypes.String, "platform"),
		"description":    tftypes.NewValue(tftypes.String, "updated"),
		"execution_mode": tftypes.NewValue(tftypes.String, "local"),
	})
	updateResp := &resource.UpdateResponse{State: createResp.State}
	r.Update(ctx, resource.UpdateRequest{
		State: createResp.State,
		Plan:  tfsdk.Plan{Schema: schemaResp.Schema, Raw: updatePlan},
	}, updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics: %v", updateResp.Diagnostics)
	}
	if _, exists := gotUpdateAttributes["executionMode"]; exists {
		t.Errorf("Update sent unchanged executionMode: %#v", gotUpdateAttributes)
	}
}
