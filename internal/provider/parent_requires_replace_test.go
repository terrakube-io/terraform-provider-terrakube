package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// parentAttributes name the object a resource belongs to. Terrakube nests the child under its
// parent in the API path and cannot move it, so changing one must replace the resource.
var parentAttributes = []string{
	"organization_id", "workspace_id", "collection_id", "project_id", "provider_id", "version_id",
	"policy_set_id", "federated_credential_id", "webhook_id", "notification_configuration_id",
}

// Attributes with a parent's name that point at something the resource can change in place.
var parentAttributesUpdatedInPlace = map[string]string{
	"default_project.project_id":               "the assignment belongs to the organization and can target a different project",
	"workspace_cli.project_id":                 "a workspace can move to another project",
	"workspace_vcs.project_id":                 "a workspace can move to another project",
	"policy_exemption.policy_set_id":           "what the exemption applies to, not where it lives",
	"policy_exemption.workspace_id":            "what the exemption applies to, not where it lives",
	"policy_exemption.project_id":              "what the exemption applies to, not where it lives",
	"policy_set.notification_configuration_id": "a link to a notification configuration",
	"collection_reference.workspace_id":        "a relationship a superuser can change in place",
	"collection_reference.collection_id":       "a relationship a superuser can change in place",
}

func TestParentAttributesRequireReplace(t *testing.T) {
	ctx := context.Background()
	requiresReplace := stringplanmodifier.RequiresReplace().Description(ctx)
	checked := map[string]bool{}

	for _, f := range New("test")().Resources(ctx) {
		r := f()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "terrakube"}, &meta)
		name := strings.TrimPrefix(meta.TypeName, "terrakube_")

		var schemaResp resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

		for _, attrName := range parentAttributes {
			attribute, ok := schemaResp.Schema.Attributes[attrName].(schema.StringAttribute)
			if !ok || (attribute.Computed && !attribute.Optional && !attribute.Required) {
				continue
			}
			key := name + "." + attrName
			checked[key] = true
			replaces := false
			for _, modifier := range attribute.PlanModifiers {
				if modifier.Description(ctx) == requiresReplace {
					replaces = true
				}
			}
			_, inPlace := parentAttributesUpdatedInPlace[key]
			switch {
			case !replaces && !inPlace:
				t.Errorf("%s can change in place; add stringplanmodifier.RequiresReplace() or list it in parentAttributesUpdatedInPlace", key)
			case replaces && inPlace:
				t.Errorf("%s requires replacement; remove it from parentAttributesUpdatedInPlace", key)
			}
		}
	}

	for key := range parentAttributesUpdatedInPlace {
		if !checked[key] {
			t.Errorf("parentAttributesUpdatedInPlace lists %s, which is not a configurable attribute of a registered resource", key)
		}
	}
}
