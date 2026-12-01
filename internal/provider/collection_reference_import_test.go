package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestCollectionReferenceResource_ImportState(t *testing.T) {
	ctx := context.Background()
	r := &CollectionReferenceResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	s := schemaResp.Schema
	objType, ok := s.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("expected schema type to be a tftypes.Object")
	}
	importID := func(id string) *resource.ImportStateResponse {
		resp := &resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(objType, nil)}}
		r.ImportState(ctx, resource.ImportStateRequest{ID: id}, resp)
		return resp
	}

	resp := importID("org-1,collection-1,ws-1,ref-1")
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	want := map[string]string{"organization_id": "org-1", "collection_id": "collection-1", "workspace_id": "ws-1", "id": "ref-1"}
	for name, value := range want {
		var got string
		resp.Diagnostics.Append(resp.State.GetAttribute(ctx, path.Root(name), &got)...)
		if got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}

	// A three-part identifier used to panic with an index out of range.
	for _, id := range []string{"org-1,collection-1,ref-1", "org-1,collection-1,,ref-1", "org-1,collection-1,ws-1,ref-1,extra"} {
		if !importID(id).Diagnostics.HasError() {
			t.Errorf("import %q should fail", id)
		}
	}
}
