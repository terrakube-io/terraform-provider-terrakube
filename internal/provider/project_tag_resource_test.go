package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	terrakube "github.com/terrakube-io/terrakube-go"
)

func TestProjectTagResourceSchema(t *testing.T) {
	ctx := context.Background()
	r := &ProjectTagResource{}
	var response resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &response)
	if response.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", response.Diagnostics)
	}

	for _, name := range []string{"tag_id", "organization_id", "project_id"} {
		stringAttribute, ok := response.Schema.Attributes[name].(schema.StringAttribute)
		if !ok || !stringAttribute.Required {
			t.Fatalf("expected %q to be a required StringAttribute", name)
		}
		foundRequiresReplace := false
		for _, modifier := range stringAttribute.PlanModifiers {
			if strings.Contains(modifier.Description(ctx), "destroy and recreate the resource") {
				foundRequiresReplace = true
			}
		}
		if !foundRequiresReplace {
			t.Errorf("expected %q to require replacement when changed", name)
		}
	}

	value, ok := response.Schema.Attributes["value"].(schema.StringAttribute)
	if !ok || !value.Optional || value.Computed || value.Required {
		t.Fatal("expected value to be an optional, non-computed StringAttribute")
	}
	if len(value.PlanModifiers) != 0 {
		t.Error("expected value to be updated in place")
	}
	if len(value.Validators) == 0 {
		t.Error("expected value to validate its length")
	}
}

func TestProjectTagUpdateRequestBody(t *testing.T) {
	tests := map[string]struct {
		value    types.String
		expected any
	}{
		"key/value tag": {value: types.StringValue("dev"), expected: "dev"},
		"key-only tag":  {value: types.StringNull(), expected: nil},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			model := ProjectTagResourceModel{
				TagID: types.StringValue("tag-1"),
				Value: test.value,
			}
			body, err := projectTagUpdateRequestBody(model, "project-tag-1")
			if err != nil {
				t.Fatalf("unexpected marshal error: %v", err)
			}

			var payload map[string]any
			if err := json.Unmarshal(body, &payload); err != nil {
				t.Fatalf("unmarshalling request body: %v", err)
			}
			data := objectField(t, payload, "data")
			if data["type"] != "project_tag" || data["id"] != "project-tag-1" {
				t.Errorf("unexpected JSON:API resource identifier: %#v", data)
			}
			attributes := objectField(t, data, "attributes")
			actual, exists := attributes["value"]
			if !exists {
				t.Fatalf("expected value to be sent so that it can be cleared, got %s", body)
			}
			if actual != test.expected {
				t.Errorf("expected value %#v, got %#v", test.expected, actual)
			}
			if _, exists := attributes["tagId"]; exists {
				t.Errorf("PATCH must only send the value, got %s", body)
			}
		})
	}
}

func TestProjectTagCreateRequestBody(t *testing.T) {
	tests := map[string]struct {
		value         types.String
		expectedValue any
		sendsValue    bool
	}{
		"key/value tag": {value: types.StringValue("dev"), expectedValue: "dev", sendsValue: true},
		"key-only tag":  {value: types.StringNull(), sendsValue: false},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			model := ProjectTagResourceModel{
				TagID: types.StringValue("tag-1"),
				Value: test.value,
			}
			body, err := projectTagCreateRequestBody(model)
			if err != nil {
				t.Fatalf("unexpected marshal error: %v", err)
			}

			var payload map[string]any
			if err := json.Unmarshal(body, &payload); err != nil {
				t.Fatalf("unmarshalling request body: %v", err)
			}
			attributes := objectField(t, objectField(t, payload, "data"), "attributes")
			if attributes["tagId"] != "tag-1" {
				t.Errorf("expected tagId tag-1, got %s", body)
			}
			actual, exists := attributes["value"]
			if exists != test.sendsValue {
				t.Fatalf("expected value to be sent: %t, got %s", test.sendsValue, body)
			}
			if exists && actual != test.expectedValue {
				t.Errorf("expected value %#v, got %#v", test.expectedValue, actual)
			}
		})
	}
}

func TestProjectTagValue(t *testing.T) {
	empty := ""
	dev := "dev"

	if !projectTagValue(nil).IsNull() {
		t.Error("expected a null API value to be null in state")
	}
	if !projectTagValue(&empty).IsNull() {
		t.Error("expected an empty API value to be null in state")
	}
	if got := projectTagValue(&dev); got.ValueString() != "dev" {
		t.Errorf("expected dev, got %s", got)
	}
}

const projectTagTestResponse = `{"data":{"type":"project_tag","id":"project-tag-1","attributes":{"tagId":"tag-1"}}}`

// projectTagCreateRequestBody returns the body Create sends for model.
func projectTagCreateRequestBody(model ProjectTagResourceModel) ([]byte, error) {
	return sentRequestBody(http.MethodPost, projectTagTestResponse, func(client *terrakube.Client) diag.Diagnostics {
		ctx := context.Background()
		r := &ProjectTagResource{client: client}
		model.ID = types.StringUnknown()
		model.OrganizationId = types.StringValue("org-1")
		model.ProjectId = types.StringValue("ws-1")
		plan, diags := modelPlan(ctx, r, model)
		if diags.HasError() {
			return diags
		}
		resp := resource.CreateResponse{State: tfsdk.State{Schema: plan.Schema}}
		r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
		return resp.Diagnostics
	})
}

// projectTagUpdateRequestBody returns the body Update sends for model on the project tag id.
func projectTagUpdateRequestBody(model ProjectTagResourceModel, id string) ([]byte, error) {
	return sentRequestBody(http.MethodPatch, projectTagTestResponse, func(client *terrakube.Client) diag.Diagnostics {
		ctx := context.Background()
		r := &ProjectTagResource{client: client}
		model.ID = types.StringValue(id)
		model.OrganizationId = types.StringValue("org-1")
		model.ProjectId = types.StringValue("ws-1")
		plan, diags := modelPlan(ctx, r, model)
		if diags.HasError() {
			return diags
		}
		state := tfsdk.State(plan)
		resp := resource.UpdateResponse{State: state}
		r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state, Config: tfsdk.Config(plan)}, &resp)
		return resp.Diagnostics
	})
}
