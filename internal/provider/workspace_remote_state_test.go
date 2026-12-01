package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	terrakube "github.com/terrakube-io/terrakube-go"
)

const (
	sharedWorkspaceA = "11111111-1111-1111-1111-111111111111"
	sharedWorkspaceB = "22222222-2222-2222-2222-222222222222"
)

func stringSetValue(t *testing.T, values ...string) types.Set {
	t.Helper()
	// A nil slice would give a null set; Terraform sends [] as a known empty set.
	set, diags := types.SetValueFrom(context.Background(), types.StringType, append([]string{}, values...))
	if diags.HasError() {
		t.Fatalf("building set: %v", diags)
	}
	return set
}

func setStrings(t *testing.T, set types.Set) []string {
	t.Helper()
	var values []string
	if diags := set.ElementsAs(context.Background(), &values, false); diags.HasError() {
		t.Fatalf("reading set: %v", diags)
	}
	sort.Strings(values)
	return values
}

func TestWorkspaceRemoteStateValues(t *testing.T) {
	ptr := func(s string) *string { return &s }
	tests := []struct {
		name      string
		sharedIDs *string
		want      []string
	}{
		{"missing", nil, nil},
		{"empty", ptr(""), nil},
		{"spaces, blanks and repeats", ptr(sharedWorkspaceB + ", " + sharedWorkspaceA + ",, " + sharedWorkspaceB), []string{sharedWorkspaceA, sharedWorkspaceB}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			global, shared := workspaceRemoteStateValues(&terrakube.Workspace{GlobalRemoteState: true, SharedIDs: tc.sharedIDs})
			if !global.ValueBool() {
				t.Errorf("global_remote_state = %v, want true", global)
			}
			if shared.IsNull() || shared.IsUnknown() {
				t.Fatalf("shared_ids = %v, want a known set so a configured empty set reads back unchanged", shared)
			}
			got := setStrings(t, shared)
			if len(got) != len(tc.want) {
				t.Fatalf("shared_ids = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("shared_ids = %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestSetWorkspaceRemoteStateAttributes(t *testing.T) {
	unknownSet := types.SetUnknown(types.StringType)
	nullSet := types.SetNull(types.StringType)
	tests := []struct {
		name                string
		global, priorGlobal types.Bool
		shared, priorShared types.Set
		want                map[string]any
	}{
		{"create leaves unset values out", types.BoolUnknown(), types.BoolNull(), unknownSet, nullSet, map[string]any{}},
		{"create sends an empty set as an empty string", types.BoolValue(false), types.BoolNull(), stringSetValue(t), nullSet,
			map[string]any{"globalRemoteState": false, "sharedIds": ""}},
		{"update leaves unchanged values out", types.BoolValue(false), types.BoolValue(false), stringSetValue(t, sharedWorkspaceA), stringSetValue(t, sharedWorkspaceA), map[string]any{}},
		{"update sends changed IDs sorted", types.BoolValue(true), types.BoolValue(false), stringSetValue(t, sharedWorkspaceB, sharedWorkspaceA), stringSetValue(t, sharedWorkspaceA),
			map[string]any{"globalRemoteState": true, "sharedIds": sharedWorkspaceA + "," + sharedWorkspaceB}},
		{"update clears IDs", types.BoolValue(false), types.BoolValue(false), stringSetValue(t), stringSetValue(t, sharedWorkspaceA), map[string]any{"sharedIds": ""}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attributes := patchAttributes{}
			if diags := setWorkspaceRemoteStateAttributes(context.Background(), attributes, tc.global, tc.priorGlobal, tc.shared, tc.priorShared); diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if len(attributes) != len(tc.want) {
				t.Fatalf("attributes = %v, want %v", attributes, tc.want)
			}
			for k, v := range tc.want {
				if attributes[k] != v {
					t.Errorf("attributes[%q] = %#v, want %#v", k, attributes[k], v)
				}
			}
		})
	}
}

// workspaceRequestAttributes decodes the attributes of a JSON:API workspace request body. It runs
// on the test server's goroutine, so it reports a failure with Errorf and answers 500 instead of
// stopping the test; ok is false then.
func workspaceRequestAttributes(t *testing.T, w http.ResponseWriter, req *http.Request) (attributes map[string]any, ok bool) {
	t.Helper()
	var doc struct {
		Data struct {
			Attributes map[string]any `json:"attributes"`
		} `json:"data"`
	}
	body, err := io.ReadAll(req.Body)
	if err == nil {
		err = json.Unmarshal(body, &doc)
	}
	if err != nil {
		t.Errorf("decoding request body %s: %v", body, err)
		w.WriteHeader(http.StatusInternalServerError)
		return nil, false
	}
	return doc.Data.Attributes, true
}

func TestWorkspaceCliResource_Create_RemoteState(t *testing.T) {
	setType := tftypes.Set{ElementType: tftypes.String}
	tests := []struct {
		name          string
		global        tftypes.Value
		shared        tftypes.Value
		serverGlobal  string
		serverShared  string
		wantSent      map[string]any
		wantGlobal    bool
		wantSharedIDs []string
	}{
		{
			name:         "unset keeps the server defaults",
			global:       tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue),
			shared:       tftypes.NewValue(setType, tftypes.UnknownValue),
			serverGlobal: "true", serverShared: "null",
			wantSent:   map[string]any{},
			wantGlobal: true,
		},
		{
			name:   "shared with chosen workspaces",
			global: tftypes.NewValue(tftypes.Bool, false),
			shared: tftypes.NewValue(setType, []tftypes.Value{
				tftypes.NewValue(tftypes.String, sharedWorkspaceB),
				tftypes.NewValue(tftypes.String, sharedWorkspaceA),
			}),
			serverGlobal: "false", serverShared: `"` + sharedWorkspaceA + "," + sharedWorkspaceB + `"`,
			wantSent:      map[string]any{"globalRemoteState": false, "sharedIds": sharedWorkspaceA + "," + sharedWorkspaceB},
			wantSharedIDs: []string{sharedWorkspaceA, sharedWorkspaceB},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, objType := workspaceCliSchemaAndType(t, ctx)

			var sent map[string]any
			mux := http.NewServeMux()
			mux.HandleFunc("/api/v1/organization/org-1/workspace", func(w http.ResponseWriter, req *http.Request) {
				var ok bool
				if sent, ok = workspaceRequestAttributes(t, w, req); !ok {
					return
				}
				_, _ = io.WriteString(w, `{"data":{"type":"workspace","id":"ws-1","attributes":{`+
					`"name":"ws","iacType":"terraform","terraformVersion":"1.12.0","executionMode":"remote",`+
					`"globalRemoteState":`+tc.serverGlobal+`,"sharedIds":`+tc.serverShared+`}}}`)
			})
			server := httptest.NewServer(mux)
			defer server.Close()

			r := &WorkspaceCliResource{client: newTestClient(server.Client(), server.URL)}
			plan := buildObjectValue(objType, map[string]tftypes.Value{
				"organization_id":     tftypes.NewValue(tftypes.String, "org-1"),
				"name":                tftypes.NewValue(tftypes.String, "ws"),
				"iac_type":            tftypes.NewValue(tftypes.String, "terraform"),
				"iac_version":         tftypes.NewValue(tftypes.String, "1.12.0"),
				"execution_mode":      tftypes.NewValue(tftypes.String, "remote"),
				"global_remote_state": tc.global,
				"shared_ids":          tc.shared,
			})
			resp := &resource.CreateResponse{State: tfsdk.State{Schema: s}}
			r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: plan}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create returned diagnostics: %v", resp.Diagnostics)
			}

			for _, name := range []string{"globalRemoteState", "sharedIds"} {
				want, wantOK := tc.wantSent[name]
				got, gotOK := sent[name]
				if wantOK != gotOK || got != want {
					t.Errorf("request %s = %#v (sent %v), want %#v (sent %v)", name, got, gotOK, want, wantOK)
				}
			}

			var state WorkspaceCliResourceModel
			if diags := resp.State.Get(ctx, &state); diags.HasError() {
				t.Fatalf("reading state: %v", diags)
			}
			if state.GlobalRemoteState.ValueBool() != tc.wantGlobal {
				t.Errorf("global_remote_state = %v, want %v", state.GlobalRemoteState, tc.wantGlobal)
			}
			got := setStrings(t, state.SharedIDs)
			if !slices.Equal(got, tc.wantSharedIDs) {
				t.Errorf("shared_ids = %v, want %v", got, tc.wantSharedIDs)
			}
		})
	}
}

// TestWorkspaceVcsResource_Update_RemoteState checks that Update sends only what changed and
// that clearing shared_ids sends an empty string.
func TestWorkspaceVcsResource_Update_RemoteState(t *testing.T) {
	ctx := context.Background()
	r := &WorkspaceVcsResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	s := schemaResp.Schema
	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("expected schema type to be a tftypes.Object")
	}
	setType := tftypes.Set{ElementType: tftypes.String}

	var sent map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/organization/org-1/workspace/ws-1", func(w http.ResponseWriter, req *http.Request) {
		if req.Method == http.MethodPatch {
			var ok bool
			if sent, ok = workspaceRequestAttributes(t, w, req); !ok {
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, _ = io.WriteString(w, `{"data":{"type":"workspace","id":"ws-1","attributes":{`+
			`"name":"ws","source":"https://example.com/repo.git","branch":"main","folder":"/",`+
			`"defaultTemplate":"tpl-1","iacType":"terraform","terraformVersion":"1.12.0","executionMode":"remote",`+
			`"globalRemoteState":false,"sharedIds":""}}}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	r.client = newTestClient(server.Client(), server.URL)

	base := map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "ws-1"),
		"organization_id":     tftypes.NewValue(tftypes.String, "org-1"),
		"name":                tftypes.NewValue(tftypes.String, "ws"),
		"repository":          tftypes.NewValue(tftypes.String, "https://example.com/repo.git"),
		"branch":              tftypes.NewValue(tftypes.String, "main"),
		"folder":              tftypes.NewValue(tftypes.String, "/"),
		"template_id":         tftypes.NewValue(tftypes.String, "tpl-1"),
		"iac_type":            tftypes.NewValue(tftypes.String, "terraform"),
		"iac_version":         tftypes.NewValue(tftypes.String, "1.12.0"),
		"execution_mode":      tftypes.NewValue(tftypes.String, "remote"),
		"allow_remote_apply":  tftypes.NewValue(tftypes.Bool, false),
		"global_remote_state": tftypes.NewValue(tftypes.Bool, false),
	}
	with := func(shared tftypes.Value) tftypes.Value {
		values := map[string]tftypes.Value{"shared_ids": shared}
		for k, v := range base {
			values[k] = v
		}
		return buildObjectValue(objType, values)
	}
	prior := with(tftypes.NewValue(setType, []tftypes.Value{tftypes.NewValue(tftypes.String, sharedWorkspaceA)}))
	planned := with(tftypes.NewValue(setType, []tftypes.Value{}))

	resp := &resource.UpdateResponse{State: tfsdk.State{Schema: s}}
	r.Update(ctx, resource.UpdateRequest{
		State:  tfsdk.State{Schema: s, Raw: prior},
		Plan:   tfsdk.Plan{Schema: s, Raw: planned},
		Config: tfsdk.Config{Schema: s, Raw: planned},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}

	if got, ok := sent["sharedIds"]; !ok || got != "" {
		t.Errorf("request sharedIds = %#v (sent %v), want an empty string", got, ok)
	}
	if _, ok := sent["globalRemoteState"]; ok {
		t.Errorf("request sent an unchanged globalRemoteState: %v", sent)
	}

	var state WorkspaceVcsResourceModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("reading state: %v", diags)
	}
	if state.SharedIDs.IsNull() || len(state.SharedIDs.Elements()) != 0 {
		t.Errorf("shared_ids = %v, want an empty set", state.SharedIDs)
	}
}
