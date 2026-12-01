package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Configuration: testdata/TestAccWorkspaceResource_deleteLinked/main.tf. Terrakube keeps a deleted
// workspace with deleted=true. While it still links to its project, VCS connection and agent,
// Terrakube refuses to delete them with 409 Conflict, so destroying the whole configuration fails.
func TestAccWorkspaceResource_deleteLinked(t *testing.T) {
	gone := func(collection string) func(rs *terraform.ResourceState) (bool, error) {
		return testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
			return "/api/v1/organization/" + rs.Primary.Attributes["organization_id"] + "/" + collection + "/" + rs.Primary.ID
		})
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_project", gone("project")),
			testAccCheckDestroyed("terrakube_vcs", gone("vcs")),
			testAccCheckDestroyed("terrakube_self_hosted_agent", gone("agent")),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{"name": config.StringVariable("acc-" + acctest.RandString(8))},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("terrakube_workspace_vcs.test", "project_id", "terrakube_project.test", "id"),
					resource.TestCheckResourceAttrPair("terrakube_workspace_vcs.test", "vcs_id", "terrakube_vcs.test", "id"),
					resource.TestCheckResourceAttrPair("terrakube_workspace_cli.test", "project_id", "terrakube_project.test", "id"),
				),
			},
		},
	})
}
