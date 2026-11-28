package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestResourceIdentityIsStable checks every importable resource has an identity, and that the
// identity cannot change for an existing resource: Terraform rejects a changed identity, so each
// attribute is the computed id or forces a replacement.
func TestResourceIdentityIsStable(t *testing.T) {
	ctx := context.Background()
	requiresReplace := stringplanmodifier.RequiresReplace().Description(ctx)

	for _, f := range New("test")().Resources(ctx) {
		r := f()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "terrakube"}, &meta)
		name := strings.TrimPrefix(meta.TypeName, "terrakube_")

		withIdentity, ok := r.(resource.ResourceWithIdentity)
		if _, importable := r.(resource.ResourceWithImportState); !ok {
			if importable && !resourcesWithoutImport[name] {
				t.Errorf("%s can be imported but has no identity", name)
			}
			continue
		}

		var schemaResp resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
		var identityResp resource.IdentitySchemaResponse
		withIdentity.IdentitySchema(ctx, resource.IdentitySchemaRequest{}, &identityResp)
		if identityResp.Diagnostics.HasError() {
			t.Fatalf("%s identity schema: %v", name, identityResp.Diagnostics)
		}

		for attrName := range identityResp.IdentitySchema.Attributes {
			attribute, ok := schemaResp.Schema.Attributes[attrName].(schema.StringAttribute)
			if !ok {
				t.Errorf("%s identity attribute %s is not a string attribute of the resource", name, attrName)
				continue
			}
			if attrName == "id" {
				if !attribute.Computed {
					t.Errorf("%s.id is not computed", name)
				}
				continue
			}
			replaces := false
			for _, modifier := range attribute.PlanModifiers {
				if modifier.Description(ctx) == requiresReplace {
					replaces = true
				}
			}
			if !replaces {
				t.Errorf("%s identity attribute %s can change in place, so the identity could change", name, attrName)
			}
		}
	}
}

func TestResourceIdentity(t *testing.T) {
	ctx := context.Background()
	identity := resourceIdentity{"organization_id", "id"}
	var identityResp resource.IdentitySchemaResponse
	identity.schema(&identityResp)

	var schemaResp resource.SchemaResponse
	(&ModuleResource{}).Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("expected schema type to be a tftypes.Object")
	}
	identityType, ok := identityResp.IdentitySchema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("expected identity type to be a tftypes.Object")
	}
	state := tfsdk.State{Schema: schemaResp.Schema, Raw: buildObjectValue(objType, map[string]tftypes.Value{
		"organization_id": tftypes.NewValue(tftypes.String, "org-1"),
		"id":              tftypes.NewValue(tftypes.String, "mod-1"),
	})}

	t.Run("set copies the state", func(t *testing.T) {
		resourceIdentity := &tfsdk.ResourceIdentity{Schema: identityResp.IdentitySchema, Raw: tftypes.NewValue(identityType, nil)}
		if diags := identity.set(ctx, state, resourceIdentity); diags.HasError() {
			t.Fatalf("set: %v", diags)
		}
		var org, id string
		resourceIdentity.GetAttribute(ctx, path.Root("organization_id"), &org)
		resourceIdentity.GetAttribute(ctx, path.Root("id"), &id)
		if org != "org-1" || id != "mod-1" {
			t.Errorf("identity = %s, %s", org, id)
		}
	})

	t.Run("set without an identity", func(t *testing.T) {
		if diags := identity.set(ctx, state, nil); diags.HasError() {
			t.Fatalf("set with a nil identity: %v", diags)
		}
	})

	importReq := func(org, id string) resource.ImportStateRequest {
		return resource.ImportStateRequest{Identity: &tfsdk.ResourceIdentity{
			Schema: identityResp.IdentitySchema,
			Raw: tftypes.NewValue(identityType, map[string]tftypes.Value{
				"organization_id": tftypes.NewValue(tftypes.String, org),
				"id":              tftypes.NewValue(tftypes.String, id),
			}),
		}}
	}
	newImportResp := func() *resource.ImportStateResponse {
		return &resource.ImportStateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, nil)}}
	}

	t.Run("import from an identity", func(t *testing.T) {
		resp := newImportResp()
		if !identity.importFromIdentity(ctx, importReq("org-1", "mod-1"), resp) {
			t.Fatal("an identity import was not handled")
		}
		if resp.Diagnostics.HasError() {
			t.Fatalf("import: %v", resp.Diagnostics)
		}
		var org, id string
		resp.State.GetAttribute(ctx, path.Root("organization_id"), &org)
		resp.State.GetAttribute(ctx, path.Root("id"), &id)
		if org != "org-1" || id != "mod-1" {
			t.Errorf("state = %s, %s", org, id)
		}
	})

	t.Run("import from an identity missing an attribute", func(t *testing.T) {
		resp := newImportResp()
		identity.importFromIdentity(ctx, importReq("", "mod-1"), resp)
		if !resp.Diagnostics.HasError() {
			t.Error("an identity without organization_id was accepted")
		}
	})

	t.Run("an import ID is left to the resource", func(t *testing.T) {
		if identity.importFromIdentity(ctx, resource.ImportStateRequest{ID: "org-1,mod-1"}, newImportResp()) {
			t.Error("an import ID was handled as an identity")
		}
	})
}
