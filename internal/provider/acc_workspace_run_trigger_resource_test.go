package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Configuration: testdata/TestAccWorkspaceRunTriggerResource/main.tf.
func TestAccWorkspaceRunTriggerResource(t *testing.T) {
	// Run triggers were added in Terrakube 2.34.0.
	testAccRequireTerrakube(t, "2.34.0")
	name := "acc-" + acctest.RandString(8)
	variables := func(enabled bool) config.Variables {
		return config.Variables{
			"name":    config.StringVariable(name),
			"enabled": config.BoolVariable(enabled),
		}
	}

	// The data source reads the run trigger back by its source and destination workspaces.
	sameAsDataSource := testAccCheckSameAttrs("data.terrakube_workspace_run_trigger.test", "terrakube_workspace_run_trigger.test",
		"id", "source_workspace_id", "destination_workspace_id", "template_id", "enabled")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_workspace_run_trigger", testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
				return "/api/v1/runTrigger/" + rs.Primary.ID
			})),
			testAccCheckDestroyed("terrakube_workspace_cli", testAccWorkspaceGone),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("terrakube_workspace_run_trigger.test", "id"),
					resource.TestCheckResourceAttrPair("terrakube_workspace_run_trigger.test", "source_workspace_id", "terrakube_workspace_cli.upstream", "id"),
					resource.TestCheckResourceAttrPair("terrakube_workspace_run_trigger.test", "destination_workspace_id", "terrakube_workspace_cli.downstream", "id"),
					resource.TestCheckResourceAttr("terrakube_workspace_run_trigger.test", "enabled", "true"),
					sameAsDataSource,
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables(true),
				ResourceName:      "terrakube_workspace_run_trigger.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("terrakube_workspace_run_trigger.test", "enabled", "false"),
					sameAsDataSource,
				),
			},
		},
	})
}
