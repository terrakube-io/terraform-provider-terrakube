package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const exemptionAddress = "module.edge[\"eu\"].aws_instance.web[1]"
const exemptionExpiry = "2032-01-01T00:00:00Z"

func TestPolicyExemptionResource_AddressPlan(t *testing.T) {
	ctx := t.Context()
	s, obj := policyExemptionResourceSchemaAndType(t, ctx)
	fields := func(address, expiry any) tftypes.Value {
		return buildObjectValue(obj, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, "e"),
			"organization_id":  tftypes.NewValue(tftypes.String, "o"),
			"policy_set_id":    tftypes.NewValue(tftypes.String, "ps"),
			"resource_address": tftypes.NewValue(tftypes.String, address),
			"expires_at":       tftypes.NewValue(tftypes.String, expiry),
		})
	}
	scoped := fields(exemptionAddress, exemptionExpiry)
	unscoped := fields(nil, exemptionExpiry)
	none := tftypes.NewValue(obj, nil)
	t.Run("unresolved create", func(t *testing.T) {
		req := resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: fields(tftypes.UnknownValue, exemptionExpiry)}}
		resp := resource.CreateResponse{State: tfsdk.State{Schema: s}}
		(&PolicyExemptionResource{}).Create(ctx, req, &resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("unresolved address must not create an unrestricted exemption")
		}
	})
	t.Run("fractional apply", func(t *testing.T) {
		invalid := tfsdk.Plan{Schema: s, Raw: fields(exemptionAddress, "2032-01-01T00:00:00.123Z")}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			t.Errorf("unexpected %s before expiry validation", req.Method)
			w.WriteHeader(http.StatusBadRequest)
		}))
		defer server.Close()
		r := &PolicyExemptionResource{client: newTestClient(server.Client(), server.URL)}
		created := resource.CreateResponse{State: tfsdk.State{Schema: s}}
		r.Create(ctx, resource.CreateRequest{Plan: invalid}, &created)
		if !created.Diagnostics.HasError() {
			t.Fatal("fractional create must fail before writing")
		}
		prior := tfsdk.State{Schema: s, Raw: scoped}
		updated := resource.UpdateResponse{State: prior}
		r.Update(ctx, resource.UpdateRequest{State: prior, Plan: invalid}, &updated)
		if !updated.Diagnostics.HasError() || !updated.State.Raw.Equal(scoped) {
			t.Fatal("fractional update must fail without changing state")
		}
	})
	for _, tc := range []struct {
		name          string
		prior, config tftypes.Value
		reject        bool
	}{
		{"new", none, scoped, false},
		{"fractional create", none, fields(exemptionAddress, "2032-01-01T00:00:00.123Z"), true},
		{"fractional edit", scoped, fields(exemptionAddress, "2032-01-01T00:00:00.000000001Z"), true},
		{"fractional retarget", scoped, fields("aws_instance.web[0]", "2032-01-01T01:00:00.123+01:00"), true},
		{"subnanosecond", none, fields(exemptionAddress, "2032-01-01T00:00:00.0000000001Z"), true},
		{"unscoped", none, fields(nil, "2032-01-01T00:00:00.123Z"), false},
		{"zero fraction", none, fields(exemptionAddress, "2032-01-01T00:00:00.000Z"), false},
		{"offset", scoped, fields(exemptionAddress, "2032-01-01T02:00:00+02:00"), false},
		{"destroy", scoped, none, false},
		{"legacy", unscoped, fields(nil, nil), false},
		{"import", scoped, fields(nil, exemptionExpiry), true},
		{"unknown address", scoped, fields(tftypes.UnknownValue, exemptionExpiry), true},
		{"omitted expiry", scoped, fields(exemptionAddress, nil), true},
		{"unknown expiry", scoped, fields(exemptionAddress, tftypes.UnknownValue), true},
		{"keep", scoped, scoped, false},
		{"narrow", unscoped, scoped, false},
		{"move", scoped, fields("aws_instance.web[0]", exemptionExpiry), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := resource.ModifyPlanRequest{
				State:  tfsdk.State{Schema: s, Raw: tc.prior},
				Plan:   tfsdk.Plan{Schema: s, Raw: tc.config},
				Config: tfsdk.Config{Schema: s, Raw: tc.config},
			}
			var resp resource.ModifyPlanResponse
			(&PolicyExemptionResource{}).ModifyPlan(ctx, req, &resp)
			if resp.Diagnostics.HasError() != tc.reject {
				t.Fatalf("want rejection %v, got %v", tc.reject, resp.Diagnostics)
			}
		})
	}
}

func TestPolicyExemptionResource_AddressValidation(t *testing.T) {
	for _, tc := range []struct {
		value  types.String
		reject bool
	}{
		{types.StringNull(), false}, {types.StringUnknown(), false},
		{types.StringValue(exemptionAddress), false},
		{types.StringValue(strings.Repeat("x", 512)), false},
		{types.StringValue(strings.Repeat("x", 513)), true},
		{types.StringValue(strings.Repeat("😀", 257)), true},
		{types.StringValue(""), true}, {types.StringValue("  "), true},
		{types.StringValue("aws_instance.web "), true},
		{types.StringValue("a\nb"), true},
	} {
		var resp validator.StringResponse
		exemptionAddressValidator{}.ValidateString(t.Context(), validator.StringRequest{ConfigValue: tc.value}, &resp)
		if resp.Diagnostics.HasError() != tc.reject {
			t.Errorf("%v: want rejection %v, got %v", tc.value, tc.reject, resp.Diagnostics)
		}
	}
}

func TestPolicyExemptionResource_AddressUpdate(t *testing.T) {
	ctx := t.Context()
	s, obj := policyExemptionResourceSchemaAndType(t, ctx)
	value := func(address any, ticket string) tftypes.Value {
		return buildObjectValue(obj, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, "ex-1"),
			"policy_set_id":    tftypes.NewValue(tftypes.String, "ps-1"),
			"resource_address": tftypes.NewValue(tftypes.String, address),
			"ticket_reference": tftypes.NewValue(tftypes.String, ticket),
			"expires_at":       tftypes.NewValue(tftypes.String, exemptionExpiry),
		})
	}
	document := func(address, expiry string) string {
		return fmt.Sprintf(`{"data":{"type":"policy_exemption","id":"ex-1","attributes":{
			"resourceAddress":%q,"expiresAt":%q,"ticketReference":"TEST-2"
		}}}`, address, expiry)
	}
	t.Run("omitted restriction", func(t *testing.T) {
		req := resource.UpdateRequest{
			State: tfsdk.State{Schema: s, Raw: value(exemptionAddress, "TEST-1")},
			Plan:  tfsdk.Plan{Schema: s, Raw: value(nil, "TEST-2")},
		}
		resp := resource.UpdateResponse{State: req.State}
		(&PolicyExemptionResource{}).Update(ctx, req, &resp)
		if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(req.State.Raw) {
			t.Errorf("expected a diagnostic before writing, got %v", resp.Diagnostics)
		}
	})
	t.Run("edit ticket", func(t *testing.T) {
		server, sent := policyTestServer(t, document(exemptionAddress, exemptionExpiry))
		state := runUpdate(t, &PolicyExemptionResource{client: newTestClient(server.Client(), server.URL)},
			value(exemptionAddress, "TEST-1"), value(exemptionAddress, "TEST-2"))
		attrs := sentAttributes(sent(http.MethodPatch))
		if _, ok := attrs["resourceAddress"]; ok {
			t.Errorf("unexpected address in sparse PATCH: %v", attrs)
		}
		if _, ok := attrs["expiresAt"]; ok {
			t.Errorf("unexpected expiry in sparse PATCH: %v", attrs)
		}
		if got := policyStateString(t, state, "resource_address"); got != exemptionAddress {
			t.Errorf("lost address: %q", got)
		}
	})
	for _, tc := range []struct {
		name     string
		prior    any
		response string
	}{
		{"stale address", exemptionAddress, document("aws_instance.changed", exemptionExpiry)},
		{"stale expiry", exemptionAddress, document(exemptionAddress, "2030-01-01T00:00:00Z")},
		{"preflight not found", nil, fmt.Sprintf(`{"data":{"id":"ex-1","type":"policy_exemption","attributes":{"expiresAt":%q}}}`, exemptionExpiry)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Errorf("unexpected mutation %s", r.Method)
				}
				if r.URL.Query().Has("fields[policy_exemption]") {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				fmt.Fprint(w, tc.response)
			}))
			defer server.Close()
			r := &PolicyExemptionResource{client: newTestClient(server.Client(), server.URL)}
			req := resource.UpdateRequest{
				State: tfsdk.State{Schema: s, Raw: value(tc.prior, "TEST-1")},
				Plan:  tfsdk.Plan{Schema: s, Raw: value(exemptionAddress, "TEST-2")},
			}
			resp := resource.UpdateResponse{State: req.State}
			r.Update(ctx, req, &resp)
			if !resp.Diagnostics.HasError() || !resp.State.Raw.Equal(req.State.Raw) {
				t.Errorf("expected an error without state loss, got %v", resp.Diagnostics)
			}
		})
	}
}

func TestPolicyExemptionResource_UnscopedUpdate(t *testing.T) {
	ctx := t.Context()
	s, obj := policyExemptionResourceSchemaAndType(t, ctx)
	value := func(expiry any, ticket string) tftypes.Value {
		return buildObjectValue(obj, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, "ex-1"),
			"policy_set_id":    tftypes.NewValue(tftypes.String, "ps-1"),
			"ticket_reference": tftypes.NewValue(tftypes.String, ticket),
			"expires_at":       tftypes.NewValue(tftypes.String, expiry),
		})
	}
	const earlier = "2030-01-01T00:00:00Z"
	for _, tc := range []struct {
		name                          string
		prior, plan                   any
		currentExpiry, currentAddress any
		writeExpiry                   bool
		wantError                     string
	}{
		{"ticket after restriction added", exemptionExpiry, exemptionExpiry, earlier, exemptionAddress, false, ""},
		{"ticket after expiry changed", exemptionExpiry, exemptionExpiry, earlier, nil, false, ""},
		{"ticket only", exemptionExpiry, exemptionExpiry, exemptionExpiry, nil, false, ""},
		{"null expiry", nil, nil, nil, nil, false, ""},
		{"unknown expiry", exemptionExpiry, tftypes.UnknownValue, earlier, nil, false, ""},
		{"add expiry", nil, exemptionExpiry, nil, nil, true, ""},
		{"edit expiry", "2032-01-01T01:00:00+01:00", earlier, exemptionExpiry, nil, true, ""},
		{"clear expiry", exemptionExpiry, nil, exemptionExpiry, nil, true, ""},
		{"edit after restriction added", exemptionExpiry, earlier, exemptionExpiry, exemptionAddress, false, "Policy exemption address changed"},
		{"clear after expiry changed", exemptionExpiry, nil, earlier, nil, false, "Policy exemption expiry changed"},
		{"add after expiry added", nil, exemptionExpiry, earlier, nil, false, "Policy exemption expiry changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var patched atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method {
				case http.MethodPatch:
					if tc.wantError != "" || patched.Swap(true) {
						t.Error("unexpected PATCH")
					}
					var body struct{ Data map[string]any }
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Error(err)
					}
					attrs := sentAttributes(body.Data)
					if _, ok := attrs["resourceAddress"]; ok || attrs["ticketReference"] != "TEST-2" {
						t.Errorf("unexpected PATCH attributes: %v", attrs)
					}
					if got, ok := attrs["expiresAt"]; ok != tc.writeExpiry || (ok && got != tc.plan) {
						t.Errorf("unexpected expiry in PATCH: %v", attrs)
					}
					w.WriteHeader(http.StatusNoContent)
				case http.MethodGet:
					expiry := tc.currentExpiry
					if patched.Load() && tc.writeExpiry {
						expiry = tc.plan
					}
					attrs := map[string]any{"resourceAddress": tc.currentAddress, "expiresAt": expiry, "ticketReference": "TEST-2"}
					data := map[string]any{"type": "policy_exemption", "id": "ex-1", "attributes": attrs}
					if err := json.NewEncoder(w).Encode(map[string]any{"data": data}); err != nil {
						t.Error(err)
					}
				default:
					t.Errorf("unexpected %s", r.Method)
				}
			}))
			defer server.Close()
			r := &PolicyExemptionResource{client: newTestClient(server.Client(), server.URL)}
			req := resource.UpdateRequest{
				State: tfsdk.State{Schema: s, Raw: value(tc.prior, "TEST-1")},
				Plan:  tfsdk.Plan{Schema: s, Raw: value(tc.plan, "TEST-2")},
			}
			resp := resource.UpdateResponse{State: req.State}
			r.Update(ctx, req, &resp)
			if tc.wantError != "" {
				if !resp.Diagnostics.HasError() || resp.Diagnostics[0].Summary() != tc.wantError || !resp.State.Raw.Equal(req.State.Raw) {
					t.Errorf("expected %q without state loss, got %v", tc.wantError, resp.Diagnostics)
				}
				return
			}
			if resp.Diagnostics.HasError() || !patched.Load() {
				t.Fatalf("expected a successful PATCH, got %v", resp.Diagnostics)
			}
			wantExpiry := tc.currentExpiry
			if tc.writeExpiry {
				wantExpiry = tc.plan
			}
			for name, want := range map[string]any{"expires_at": wantExpiry, "resource_address": tc.currentAddress} {
				if want == nil {
					want = "<null>"
				}
				if got := policyStateString(t, resp.State, name); got != want {
					t.Errorf("%s = %q, want %q", name, got, want)
				}
			}
		})
	}
}
