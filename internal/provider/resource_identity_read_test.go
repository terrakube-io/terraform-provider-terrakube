package provider

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// configuredProviderServer returns the provider's protocol server, configured to talk to endpoint.
func configuredProviderServer(t *testing.T, endpoint string) tfprotov6.ProviderServer {
	t.Helper()
	ctx := context.Background()
	server, err := providerserver.NewProtocol6WithError(New("test")())()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{}); err != nil {
		t.Fatal(err)
	}
	providerType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"endpoint": tftypes.String, "token": tftypes.String, "identity_token_environment_variable_name": tftypes.String,
		"insecure_http_client": tftypes.Bool,
	}}
	config, err := tfprotov6.NewDynamicValue(providerType, tftypes.NewValue(providerType, map[string]tftypes.Value{
		"endpoint": tftypes.NewValue(tftypes.String, endpoint),
		"token":    tftypes.NewValue(tftypes.String, "test-token"),
		"identity_token_environment_variable_name": tftypes.NewValue(tftypes.String, nil),
		"insecure_http_client":                     tftypes.NewValue(tftypes.Bool, nil),
	}))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: &config})
	if err != nil {
		t.Fatal(err)
	}
	if hasErrorDiagnostic(resp.Diagnostics) {
		t.Fatalf("configuring provider: %v", resp.Diagnostics[0])
	}
	return server
}

func hasErrorDiagnostic(diags []*tfprotov6.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			return true
		}
	}
	return false
}

// TestResourceIdentity_ReadWithoutStoredIdentity reads a module whose state has no identity yet,
// as Terraform 1.11, OpenTofu before 1.12 and state from an older provider send it. A module that
// is gone must leave the state without the framework's "Missing Resource Identity After Read".
func TestResourceIdentity_ReadWithoutStoredIdentity(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
	}{
		{"module exists", http.StatusOK},
		{"module deleted outside Terraform", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v1/organization/org-1/module/mod-1" {
					t.Errorf("unexpected request: %s", r.URL)
				}
				w.WriteHeader(tc.status)
				if tc.status == http.StatusOK {
					_, _ = io.WriteString(w, `{"data":{"type":"module","id":"mod-1","attributes":{"name":"vpc","provider":"aws","description":"VPC","source":"https://example.com/vpc.git"}}}`)
				}
			}))
			defer api.Close()
			server := configuredProviderServer(t, api.URL)

			var schemaResp resource.SchemaResponse
			(&ModuleResource{}).Schema(ctx, resource.SchemaRequest{}, &schemaResp)
			objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatal("expected schema type to be a tftypes.Object")
			}
			state, err := tfprotov6.NewDynamicValue(objType, buildObjectValue(objType, map[string]tftypes.Value{
				"id":              tftypes.NewValue(tftypes.String, "mod-1"),
				"organization_id": tftypes.NewValue(tftypes.String, "org-1"),
				"name":            tftypes.NewValue(tftypes.String, "vpc"),
				"description":     tftypes.NewValue(tftypes.String, "VPC"),
				"provider_name":   tftypes.NewValue(tftypes.String, "aws"),
				"source":          tftypes.NewValue(tftypes.String, "https://example.com/vpc.git"),
			}))
			if err != nil {
				t.Fatal(err)
			}

			resp, err := server.ReadResource(ctx, &tfprotov6.ReadResourceRequest{TypeName: "terrakube_module", CurrentState: &state})
			if err != nil {
				t.Fatal(err)
			}
			if hasErrorDiagnostic(resp.Diagnostics) {
				t.Fatalf("Read failed: %s: %s", resp.Diagnostics[0].Summary, resp.Diagnostics[0].Detail)
			}
			if resp.NewIdentity == nil || resp.NewIdentity.IdentityData == nil {
				t.Fatal("Read returned no identity")
			}
			newState, err := resp.NewState.Unmarshal(objType)
			if err != nil {
				t.Fatal(err)
			}
			if gone := newState.IsNull(); gone != (tc.status == http.StatusNotFound) {
				t.Errorf("state removed = %v, want %v", gone, tc.status == http.StatusNotFound)
			}
		})
	}
}
