package provider

import (
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestAnnouncementResource(t *testing.T) {
	str := func(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	runCrudResourceTests(t, crudResourceCase{
		itemType:   "announcement",
		collection: "/api/v1/organization/org-1/announcement",
		newSource: func(c *http.Client, endpoint string) resource.Resource {
			return &AnnouncementResource{client: newTestClient(c, endpoint)}
		},
		create: map[string]tftypes.Value{
			"title":   str("platform"),
			"message": str("Platform workspaces"),
		},
		wantSent:      map[string]any{"title": "platform", "message": "Platform workspaces"},
		wantCreated:   map[string]string{"title": "platform", "message": "Platform workspaces"},
		drift:         map[string]any{"message": "changed outside Terraform"},
		wantDrifted:   map[string]string{"title": "platform", "message": "changed outside Terraform"},
		update:        map[string]tftypes.Value{"message": str("Shared platform workspaces")},
		wantSentPatch: map[string]any{"title": "platform", "message": "Shared platform workspaces"},
		wantUpdated:   map[string]string{"title": "platform", "message": "Shared platform workspaces"},

		deleteMissingIsOK: true,
	})
}
