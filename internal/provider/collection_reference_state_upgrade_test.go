package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// A plan with refresh disabled must retain the existing workspace reference.
func TestCollectionReferenceUpgradeV0(t *testing.T) {
	ctx := t.Context()
	r := &CollectionReferenceResource{}
	var current resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &current)
	if current.Diagnostics.HasError() || current.Schema.Version != 1 {
		t.Fatalf("expected schema version 1, got %d: %v", current.Schema.Version, current.Diagnostics)
	}
	upgrade, ok := r.UpgradeState(ctx)[0]
	if !ok || upgrade.PriorSchema == nil {
		t.Fatal("missing schema for v0 references")
	}
	for _, tc := range []struct {
		name        string
		description types.String
	}{
		{"omitted", types.StringNull()},
		{"blank", types.StringValue("")},
		{"existing", types.StringValue("keep this")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			descr, err := tc.description.ToTerraformValue(ctx)
			if err != nil {
				t.Fatal(err)
			}
			old := tftypes.NewValue(upgrade.PriorSchema.Type().TerraformType(ctx), map[string]tftypes.Value{
				"id":              tftypes.NewValue(tftypes.String, "ref-1"),
				"organization_id": tftypes.NewValue(tftypes.String, "org-1"),
				"collection_id":   tftypes.NewValue(tftypes.String, "col-1"),
				"workspace_id":    tftypes.NewValue(tftypes.String, "ws-1"),
				"description":     descr,
			})
			req := resource.UpgradeStateRequest{State: &tfsdk.State{Schema: *upgrade.PriorSchema, Raw: old}}
			resp := resource.UpgradeStateResponse{State: tfsdk.State{Schema: current.Schema}}
			upgrade.StateUpgrader(ctx, req, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			var got CollectionReferenceResourceModel
			if diags := resp.State.Get(ctx, &got); diags.HasError() {
				t.Fatal(diags)
			}
			if got.ID.ValueString() != "ref-1" || got.OrganizationId.ValueString() != "org-1" ||
				got.CollectionId.ValueString() != "col-1" || got.WorkspaceId.ValueString() != "ws-1" ||
				got.Scope.ValueString() != "WORKSPACE" || !got.ProjectID.IsNull() || !got.Description.Equal(tc.description) {
				t.Fatalf("unexpected migrated reference: %+v", got)
			}
		})
	}
}
