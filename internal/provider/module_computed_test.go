package provider

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func moduleSchemaAndType(t *testing.T) (resource.SchemaResponse, tftypes.Object) {
	t.Helper()
	var schemaResp resource.SchemaResponse
	(&ModuleResource{}).Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatal("expected schema type to be a tftypes.Object")
	}
	return schemaResp, objType
}

func TestModuleResource_Read_ComputedAttributes(t *testing.T) {
	ctx := context.Background()
	schemaResp, objType := moduleSchemaAndType(t)
	s := schemaResp.Schema

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/organization/org-1/module/mod-1", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"data":{"type":"module","id":"mod-1","attributes":{"name":"vpc","provider":"aws",`+
			`"description":"VPC","source":"https://example.com/vpc.git","registryPath":"acme/vpc/aws","latestVersion":"1.4.0"}}}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	r := &ModuleResource{client: newTestClient(server.Client(), server.URL)}
	state := buildObjectValue(objType, map[string]tftypes.Value{
		"id":              tftypes.NewValue(tftypes.String, "mod-1"),
		"organization_id": tftypes.NewValue(tftypes.String, "org-1"),
	})
	resp := &resource.ReadResponse{State: tfsdk.State{Schema: s, Raw: state}}
	r.Read(ctx, resource.ReadRequest{State: tfsdk.State{Schema: s, Raw: state}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Read returned diagnostics: %v", resp.Diagnostics)
	}

	var got ModuleResourceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if got.RegistryPath.ValueString() != "acme/vpc/aws" || got.LatestVersion.ValueString() != "1.4.0" {
		t.Errorf("registry_path = %v, latest_version = %v", got.RegistryPath, got.LatestVersion)
	}
}
