package provider

import (
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestProviderSigningKeyResource(t *testing.T) {
	str := func(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	runCrudResourceTests(t, crudResourceCase{
		itemType:   "provider_signing_key",
		collection: "/api/v1/organization/org-1/providerSigningKey",
		newSource: func(c *http.Client, endpoint string) resource.Resource {
			return &ProviderSigningKeyResource{client: newTestClient(c, endpoint)}
		},
		create: map[string]tftypes.Value{
			"ascii_armor": str("public key fixture"),
			"description": str("Initial description"),
		},
		wantSent:      map[string]any{"asciiArmor": "public key fixture", "description": "Initial description"},
		wantCreated:   map[string]string{"ascii_armor": "public key fixture", "description": "Initial description"},
		drift:         map[string]any{"description": "changed outside Terraform"},
		wantDrifted:   map[string]string{"ascii_armor": "public key fixture", "description": "changed outside Terraform"},
		update:        map[string]tftypes.Value{"description": str("Updated description")},
		wantSentPatch: map[string]any{"description": "Updated description"},
		wantUpdated:   map[string]string{"ascii_armor": "public key fixture", "description": "Updated description"},

		deleteMissingIsOK: true,
	})
}
