package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// openOutputEphemeral opens the ephemeral output against the harness and returns the response.
func openOutputEphemeral(t *testing.T, h *outputHarness) *ephemeral.OpenResponse {
	t.Helper()
	ctx := context.Background()
	e := &OutputEphemeralResource{client: h.client()}
	var schemaResp ephemeral.SchemaResponse
	e.Schema(ctx, ephemeral.SchemaRequest{}, &schemaResp)
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("expected schema type to be a tftypes.Object")
	}
	config := buildObjectValue(objType, map[string]tftypes.Value{
		"organization": tftypes.NewValue(tftypes.String, "my-org"),
		"workspace":    tftypes.NewValue(tftypes.String, "prod & more"),
	})
	resp := &ephemeral.OpenResponse{Result: tfsdk.EphemeralResultData{Schema: schemaResp.Schema}}
	e.Open(ctx, ephemeral.OpenRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: config}}, resp)
	return resp
}

func ephemeralDynamic(t *testing.T, resp *ephemeral.OpenResponse, name string) types.Dynamic {
	t.Helper()
	var value types.Dynamic
	if diags := resp.Result.GetAttribute(context.Background(), path.Root(name), &value); diags.HasError() {
		t.Fatalf("reading %s: %v", name, diags)
	}
	return value
}

func TestOutputEphemeralResource_Open(t *testing.T) {
	resp := openOutputEphemeral(t, newOutputHarness(t))
	if resp.Diagnostics.HasError() {
		t.Fatalf("Open returned diagnostics: %v", resp.Diagnostics)
	}

	values, ok := ephemeralDynamic(t, resp, "values").UnderlyingValue().(types.Object)
	if !ok {
		t.Fatal("values is not an object")
	}
	if got, ok := values.Attributes()["db_password"].(types.String); !ok || got.ValueString() != "hunter2" {
		t.Errorf("values.db_password = %v, want hunter2", values.Attributes()["db_password"])
	}

	nonSensitive, ok := ephemeralDynamic(t, resp, "nonsensitive_values").UnderlyingValue().(types.Object)
	if !ok {
		t.Fatal("nonsensitive_values is not an object")
	}
	if _, found := nonSensitive.Attributes()["db_password"]; found {
		t.Error("nonsensitive_values contains the sensitive output db_password")
	}
	if got, ok := nonSensitive.Attributes()["vpc_id"].(types.String); !ok || got.ValueString() != "vpc-123" {
		t.Errorf("nonsensitive_values.vpc_id = %v, want vpc-123", nonSensitive.Attributes()["vpc_id"])
	}
}

func TestOutputEphemeralResource_OpenWithoutHistory(t *testing.T) {
	h := newOutputHarness(t)
	h.histories = func(string) string { return `{"data":[]}` }
	resp := openOutputEphemeral(t, h)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Open returned diagnostics: %v", resp.Diagnostics)
	}
	for _, name := range []string{"values", "nonsensitive_values"} {
		if !ephemeralDynamic(t, resp, name).IsNull() {
			t.Errorf("%s should be null for a workspace without history", name)
		}
	}
}

func TestOutputEphemeralResource_OpenError(t *testing.T) {
	h := newOutputHarness(t)
	h.workspaces = `{"data":[]}`
	resp := openOutputEphemeral(t, h)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Open should fail when the workspace does not exist")
	}
}
