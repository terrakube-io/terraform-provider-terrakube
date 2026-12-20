package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var identityTokenVariablePath = path.Root("identity_token_environment_variable_name")

// TestProviderClientSendsUserAgentAndToken configures the provider against a test server
// and sends a request through the client it hands to resources, so the headers are checked
// on the wire, end to end.
func TestProviderClientSendsUserAgentAndToken(t *testing.T) {
	var gotAgent, gotAuth, gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAgent = r.Header.Get("User-Agent")
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/vnd.api+json")
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()

	resp := configureProvider(t,
		tftypes.NewValue(tftypes.String, server.URL),
		tftypes.NewValue(tftypes.String, "test-token"))
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	connection, ok := resp.ResourceData.(*TerrakubeConnectionData)
	if !ok || connection.Client == nil {
		t.Fatalf("ResourceData = %#v, want *TerrakubeConnectionData with a client", resp.ResourceData)
	}

	if _, err := connection.Client.Organizations.List(context.Background(), nil); err != nil {
		t.Fatalf("list organizations: %v", err)
	}

	if gotPath != "/api/v1/organization" {
		t.Errorf("path = %q, want %q", gotPath, "/api/v1/organization")
	}
	if gotAgent != "terraform-provider-terrakube/test" {
		t.Errorf("User-Agent = %q, want %q", gotAgent, "terraform-provider-terrakube/test")
	}
	if gotAuth != "Bearer test-token" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer test-token")
	}
}

func TestNewTerrakubeClientTLSVerification(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.api+json")
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()

	tests := []struct {
		name     string
		insecure bool
		wantErr  bool
	}{
		{name: "insecure accepts a self-signed certificate", insecure: true},
		{name: "default rejects a self-signed certificate", insecure: false, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := newTerrakubeClient(server.URL, "test-token", tt.insecure, "test")
			if err != nil {
				t.Fatalf("newTerrakubeClient: %v", err)
			}
			_, err = client.Organizations.List(context.Background(), nil)
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "certificate") {
					t.Fatalf("want a certificate error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("list organizations: %v", err)
			}
		})
	}
}

var providerConfigType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
	"endpoint": tftypes.String,
	"token":    tftypes.String,
	"identity_token_environment_variable_name": tftypes.String,
	"insecure_http_client":                     tftypes.Bool,
}}

// providerConfig is a provider block with insecure_http_client unset.
func providerConfig(endpoint, token, identityTokenVariable tftypes.Value) tftypes.Value {
	return tftypes.NewValue(providerConfigType, map[string]tftypes.Value{
		"endpoint": endpoint,
		"token":    token,
		"identity_token_environment_variable_name": identityTokenVariable,
		"insecure_http_client":                     tftypes.NewValue(tftypes.Bool, nil),
	})
}

// validateProviderConfig runs the checks terraform validate runs on the provider block, through
// the provider's protocol server.
func validateProviderConfig(t *testing.T, config tftypes.Value) []*tfprotov6.Diagnostic {
	t.Helper()
	ctx := context.Background()
	server, err := providerserver.NewProtocol6WithError(New("test")())()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{}); err != nil {
		t.Fatal(err)
	}
	value, err := tfprotov6.NewDynamicValue(providerConfigType, config)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := server.ValidateProviderConfig(ctx, &tfprotov6.ValidateProviderConfigRequest{Config: &value})
	if err != nil {
		t.Fatal(err)
	}
	var errs []*tfprotov6.Diagnostic
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			errs = append(errs, d)
		}
	}
	return errs
}

func configureProvider(t *testing.T, endpoint, token tftypes.Value) *provider.ConfigureResponse {
	t.Helper()
	return configureProviderWithEnv(t, endpoint, token, tftypes.NewValue(tftypes.String, nil), nil)
}

// configureProviderWithEnv clears the provider's environment variables, sets env, then
// configures the provider.
func configureProviderWithEnv(t *testing.T, endpoint, token, identityTokenVariable tftypes.Value, env map[string]string) *provider.ConfigureResponse {
	t.Helper()
	t.Setenv("TERRAKUBE_ENDPOINT", "")
	t.Setenv("TERRAKUBE_TOKEN", "")
	for k, v := range env {
		t.Setenv(k, v)
	}

	p := New("test")()
	schemaResp := &provider.SchemaResponse{}
	p.Schema(context.Background(), provider.SchemaRequest{}, schemaResp)

	raw := providerConfig(endpoint, token, identityTokenVariable)

	resp := &provider.ConfigureResponse{}
	p.Configure(context.Background(), provider.ConfigureRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: raw},
	}, resp)
	return resp
}

// TestProviderSendsIdentityToken checks, on the wire, that the token comes from the variable
// identity_token_environment_variable_name names and that TERRAKUBE_TOKEN is ignored.
func TestProviderSendsIdentityToken(t *testing.T) {
	const token = "eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiJyZXBvOm9yZy9yZXBvIn0.c2lnbmF0dXJl"
	for _, tc := range []struct {
		name  string
		value string
	}{
		{"token", token},
		{"token with surrounding whitespace and a trailing newline", " \t" + token + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var gotAuth string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotAuth = r.Header.Get("Authorization")
				w.Header().Set("Content-Type", "application/vnd.api+json")
				_, _ = w.Write([]byte(`{"data":[]}`))
			}))
			defer server.Close()

			resp := configureProviderWithEnv(t,
				tftypes.NewValue(tftypes.String, server.URL),
				tftypes.NewValue(tftypes.String, nil),
				tftypes.NewValue(tftypes.String, "TERRAKUBE_WORKLOAD_IDENTITY_TOKEN_TERRAKUBE"),
				map[string]string{
					"TERRAKUBE_WORKLOAD_IDENTITY_TOKEN_TERRAKUBE": tc.value,
					"TERRAKUBE_TOKEN": "static-token",
				})
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			connection, ok := resp.ResourceData.(*TerrakubeConnectionData)
			if !ok || connection.Client == nil {
				t.Fatalf("ResourceData = %#v, want *TerrakubeConnectionData with a client", resp.ResourceData)
			}
			if _, err := connection.Client.Organizations.List(context.Background(), nil); err != nil {
				t.Fatalf("list organizations: %v", err)
			}
			if gotAuth != "Bearer "+token {
				t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer "+token)
			}
		})
	}
}

func TestProviderConfigureRejectsBadIdentityTokenSettings(t *testing.T) {
	endpoint := tftypes.NewValue(tftypes.String, "https://terrakube.example.com")
	tests := []struct {
		name     string
		token    tftypes.Value
		variable tftypes.Value
		env      map[string]string
		want     string
	}{
		{
			name:     "named variable is empty, even with TERRAKUBE_TOKEN set",
			token:    tftypes.NewValue(tftypes.String, nil),
			variable: tftypes.NewValue(tftypes.String, "TERRAKUBE_WORKLOAD_IDENTITY_TOKEN_TERRAKUBE"),
			env: map[string]string{
				"TERRAKUBE_WORKLOAD_IDENTITY_TOKEN_TERRAKUBE": "",
				"TERRAKUBE_TOKEN": "static-token",
			},
			want: "Missing Terrakube API Token",
		},
		{
			name:     "named variable is only whitespace",
			token:    tftypes.NewValue(tftypes.String, nil),
			variable: tftypes.NewValue(tftypes.String, "TERRAKUBE_WORKLOAD_IDENTITY_TOKEN_TERRAKUBE"),
			env:      map[string]string{"TERRAKUBE_WORKLOAD_IDENTITY_TOKEN_TERRAKUBE": " \n"},
			want:     "Missing Terrakube API Token",
		},
		{
			name:     "named variable holds a Vault token, not a JWT",
			token:    tftypes.NewValue(tftypes.String, nil),
			variable: tftypes.NewValue(tftypes.String, "VAULT_TOKEN"),
			env:      map[string]string{"VAULT_TOKEN": "hvs.CAESIJ7oVyK3vXq9"},
			want:     "Invalid Terrakube identity token",
		},
		{
			name:     "named variable holds an AWS secret key, not a JWT",
			token:    tftypes.NewValue(tftypes.String, nil),
			variable: tftypes.NewValue(tftypes.String, "AWS_SECRET_ACCESS_KEY"),
			env:      map[string]string{"AWS_SECRET_ACCESS_KEY": "abcd1234/EFGH5678+ijklMNOP"},
			want:     "Invalid Terrakube identity token",
		},
		{
			name:     "JWT with an empty segment",
			token:    tftypes.NewValue(tftypes.String, nil),
			variable: tftypes.NewValue(tftypes.String, "OIDC_TOKEN"),
			env:      map[string]string{"OIDC_TOKEN": "eyJhbGciOiJub25lIn0.eyJzdWIiOiJ4In0."},
			want:     "Invalid Terrakube identity token",
		},
		{
			// An HTTP header cannot hold a newline, so this would otherwise fail on the first request.
			name:     "JWT with a newline inside",
			token:    tftypes.NewValue(tftypes.String, nil),
			variable: tftypes.NewValue(tftypes.String, "OIDC_TOKEN"),
			env:      map[string]string{"OIDC_TOKEN": "eyJhbGciOiJSUzI1NiJ9.eyJzdWIi\nOiJ4In0.c2lnbmF0dXJl"},
			want:     "Invalid Terrakube identity token",
		},
		{
			// terraform validate rejects the empty name first, but Configure must still blame
			// identity_token_environment_variable_name rather than token.
			name:     "empty variable name, even with TERRAKUBE_TOKEN set",
			token:    tftypes.NewValue(tftypes.String, nil),
			variable: tftypes.NewValue(tftypes.String, ""),
			env:      map[string]string{"TERRAKUBE_TOKEN": "static-token"},
			want:     "Missing Terrakube API Token",
		},
		{
			name:     "unknown variable name",
			token:    tftypes.NewValue(tftypes.String, nil),
			variable: tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			want:     "Unknown Terrakube identity token environment variable",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := configureProviderWithEnv(t, endpoint, tt.token, tt.variable, tt.env)
			if !resp.Diagnostics.HasError() {
				t.Fatal("want an error diagnostic")
			}
			got := resp.Diagnostics.Errors()[0]
			if got.Summary() != tt.want {
				t.Errorf("summary = %q, want %q", got.Summary(), tt.want)
			}
			if withPath, ok := got.(diag.DiagnosticWithPath); !ok || !withPath.Path().Equal(identityTokenVariablePath) {
				t.Errorf("diagnostic %v is not on %s", got, identityTokenVariablePath)
			}
			// A valid name can still be a secret, such as a ghp_ token pasted in place of the name.
			if strings.Contains(got.Detail(), "TERRAKUBE_WORKLOAD_IDENTITY_TOKEN_TERRAKUBE") {
				t.Errorf("detail = %q, must not repeat the variable name", got.Detail())
			}
			for _, value := range tt.env {
				if value = strings.TrimSpace(value); value != "" && strings.Contains(got.Detail(), value) {
					t.Errorf("detail = %q, must not repeat the variable's value", got.Detail())
				}
			}
			if resp.ResourceData != nil || resp.DataSourceData != nil {
				t.Error("provider data must not be set when configuration fails")
			}
		})
	}
}

// TestProviderValidateRejectsBadIdentityTokenVariableName checks names at terraform validate. A
// value that is not a name may be a token pasted in its place, so the error must not repeat it.
func TestProviderValidateRejectsBadIdentityTokenVariableName(t *testing.T) {
	endpoint := tftypes.NewValue(tftypes.String, "https://terrakube.example.com")
	noToken := tftypes.NewValue(tftypes.String, nil)
	wantPath := tftypes.NewAttributePath().WithAttributeName("identity_token_environment_variable_name")

	for _, name := range []string{
		"",
		"1_TOKEN",
		"OIDC-TOKEN",
		"eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiJyZXBvOm9yZy9yZXBvIn0.c2lnbmF0dXJl",
	} {
		t.Run(name, func(t *testing.T) {
			errs := validateProviderConfig(t, providerConfig(endpoint, noToken, tftypes.NewValue(tftypes.String, name)))
			if len(errs) != 1 {
				t.Fatalf("got %d errors, want 1: %v", len(errs), errs)
			}
			if errs[0].Summary != "Invalid identity token environment variable name" {
				t.Errorf("summary = %q", errs[0].Summary)
			}
			if !errs[0].Attribute.Equal(wantPath) {
				t.Errorf("attribute = %v, want %v", errs[0].Attribute, wantPath)
			}
			if name != "" && strings.Contains(errs[0].Summary+errs[0].Detail, name) {
				t.Errorf("diagnostic repeats the rejected value: %q", errs[0].Detail)
			}
		})
	}

	for _, name := range []string{"TERRAKUBE_OIDC_TOKEN", "_token1"} {
		t.Run(name, func(t *testing.T) {
			if errs := validateProviderConfig(t, providerConfig(endpoint, noToken, tftypes.NewValue(tftypes.String, name))); len(errs) != 0 {
				t.Fatalf("unexpected errors: %v", errs)
			}
		})
	}
}

func TestProviderValidateRejectsTokenWithIdentityToken(t *testing.T) {
	errs := validateProviderConfig(t, providerConfig(
		tftypes.NewValue(tftypes.String, "https://terrakube.example.com"),
		tftypes.NewValue(tftypes.String, "test-token"),
		tftypes.NewValue(tftypes.String, "TERRAKUBE_OIDC_TOKEN"),
	))
	if len(errs) != 1 || errs[0].Summary != "Invalid Attribute Combination" {
		t.Fatalf("got %v, want one Invalid Attribute Combination error", errs)
	}
	// Terraform quotes the line of the attribute an error is on, and that must not be the token's.
	if want := tftypes.NewAttributePath().WithAttributeName("identity_token_environment_variable_name"); !errs[0].Attribute.Equal(want) {
		t.Errorf("attribute = %v, want %v", errs[0].Attribute, want)
	}
}

func TestProviderConfigureSharesOneClient(t *testing.T) {
	resp := configureProvider(t,
		tftypes.NewValue(tftypes.String, "https://terrakube.example.com"),
		tftypes.NewValue(tftypes.String, "test-token"))

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	resourceData, ok := resp.ResourceData.(*TerrakubeConnectionData)
	if !ok || resourceData.Client == nil {
		t.Fatalf("ResourceData = %#v, want *TerrakubeConnectionData with a client", resp.ResourceData)
	}
	dataSourceData, ok := resp.DataSourceData.(*TerrakubeConnectionData)
	if !ok || dataSourceData.Client != resourceData.Client {
		t.Fatalf("DataSourceData does not share the resource client")
	}
}

func TestProviderConfigureRejectsMissingOrUnknownSettings(t *testing.T) {
	tests := []struct {
		name     string
		endpoint tftypes.Value
		token    tftypes.Value
		want     string
	}{
		{
			name:     "missing endpoint",
			endpoint: tftypes.NewValue(tftypes.String, nil),
			token:    tftypes.NewValue(tftypes.String, "test-token"),
			want:     "Missing Terrakube API Host",
		},
		{
			name:     "missing token",
			endpoint: tftypes.NewValue(tftypes.String, "https://terrakube.example.com"),
			token:    tftypes.NewValue(tftypes.String, nil),
			want:     "Missing Terrakube API Token",
		},
		{
			name:     "unknown token",
			endpoint: tftypes.NewValue(tftypes.String, "https://terrakube.example.com"),
			token:    tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			want:     "Unknown Terrakube API token",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := configureProvider(t, tt.endpoint, tt.token)
			if !resp.Diagnostics.HasError() {
				t.Fatal("want an error diagnostic")
			}
			if got := resp.Diagnostics.Errors()[0].Summary(); got != tt.want {
				t.Errorf("summary = %q, want %q", got, tt.want)
			}
			if resp.ResourceData != nil || resp.DataSourceData != nil {
				t.Error("provider data must not be set when configuration fails")
			}
		})
	}
}

func TestProviderSchemaTokenIsSensitive(t *testing.T) {
	var resp provider.SchemaResponse
	(&TerrakubeProvider{}).Schema(context.Background(), provider.SchemaRequest{}, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected schema diagnostics: %v", resp.Diagnostics)
	}

	token, ok := resp.Schema.Attributes["token"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("token attribute missing or not a string attribute")
	}
	if !token.Sensitive {
		t.Fatalf("token must be marked sensitive so it is redacted from plan output and logs")
	}
}
