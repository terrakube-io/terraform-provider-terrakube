package provider

import (
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Deleting a workspace only marks it deleted. The PATCH must also clear its links, or Terrakube
// refuses to delete the project, VCS connection, SSH key or agent it pointed to (409 Conflict).
func TestWorkspaceDelete_ClearsRelationships(t *testing.T) {
	str := func(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	cases := []struct {
		name      string
		newSource func(c *http.Client, e string) resource.Resource
		state     map[string]tftypes.Value // the configuration the workspace is created with
	}{
		{"workspace_cli", func(c *http.Client, e string) resource.Resource {
			return &WorkspaceCliResource{client: newTestClient(c, e)}
		}, map[string]tftypes.Value{
			"name": str("cli"), "execution_mode": str("remote"), "iac_type": str("terraform"), "iac_version": str("1.12.0"),
			"project_id": str("project-1"), "agent_id": str("agent-1"),
		}},
		{"workspace_vcs", func(c *http.Client, e string) resource.Resource {
			return &WorkspaceVcsResource{client: newTestClient(c, e)}
		}, map[string]tftypes.Value{
			"name": str("vcs"), "repository": str("https://github.com/example/infra.git"), "template_id": str("tpl-1"),
			"iac_version": str("1.12.0"), "iac_type": str("terraform"), "execution_mode": str("remote"),
			"project_id": str("project-1"), "vcs_id": str("vcs-1"), "ssh_id": str("ssh-1"), "agent_id": str("agent-1"),
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newCrudHarness(t, crudResourceCase{
				itemType: "workspace", collection: "/api/v1/organization/org-1/workspace", newSource: c.newSource,
				create: c.state,
			})
			resp := h.delete(h.createdState())
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
			}
			request, ok := h.server.lastRequest(http.MethodPatch)
			if !ok {
				t.Fatal("no PATCH was sent")
			}
			if got := bodyAttributes(t, request)["deleted"]; got != true {
				t.Errorf("deleted = %v, want true", got)
			}
			data, _ := request.body["data"].(map[string]any)
			relationships, _ := data["relationships"].(map[string]any)
			for _, name := range []string{"project", "vcs", "ssh", "agent"} {
				link, ok := relationships[name].(map[string]any)
				if !ok {
					t.Errorf("relationship %s was not sent: %v", name, relationships)
					continue
				}
				if value, present := link["data"]; !present || value != nil {
					t.Errorf("relationship %s = %v, want {\"data\": null}", name, link)
				}
			}
		})
	}
}
