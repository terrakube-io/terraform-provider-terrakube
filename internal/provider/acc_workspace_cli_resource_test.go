package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Configuration: testdata/TestAccWorkspaceCliResource_remoteState/main.tf. Shares a workspace's
// state with one reader, then clears the list and shares it with the whole organization again.
func TestAccWorkspaceCliResource_remoteState(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(restricted bool) config.Variables {
		return config.Variables{
			"name":       config.StringVariable(name),
			"restricted": config.BoolVariable(restricted),
		}
	}
	const shared = "terrakube_workspace_cli.shared"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_workspace_cli", testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
				return "/api/v1/organization/" + rs.Primary.Attributes["organization_id"] + "/workspace/" + rs.Primary.ID
			})),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(shared, "global_remote_state", "false"),
					resource.TestCheckResourceAttr(shared, "shared_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(shared, "shared_ids.*", "terrakube_workspace_cli.reader", "id"),
					resource.TestCheckResourceAttr("terrakube_workspace_cli.reader", "global_remote_state", "true"),
					resource.TestCheckResourceAttr("terrakube_workspace_cli.reader", "shared_ids.#", "0"),
					resource.TestCheckResourceAttr("data.terrakube_workspace.shared", "global_remote_state", "false"),
					resource.TestCheckTypeSetElemAttrPair("data.terrakube_workspace.shared", "shared_ids.*", "terrakube_workspace_cli.reader", "id"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables(true),
				ResourceName:      shared,
				ImportState:       true,
				ImportStateIdFunc: testAccWorkspaceImportID(shared),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(shared, "global_remote_state", "true"),
					resource.TestCheckResourceAttr(shared, "shared_ids.#", "0"),
				),
			},
		},
	})
}

// testAccWorkspaceImportID returns the organization_ID,ID import identifier of a workspace.
func testAccWorkspaceImportID(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs := s.RootModule().Resources[resourceName]
		return rs.Primary.Attributes["organization_id"] + "," + rs.Primary.ID, nil
	}
}
