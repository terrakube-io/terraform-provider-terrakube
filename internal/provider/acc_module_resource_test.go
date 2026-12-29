package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Configuration: testdata/TestAccModuleResource/main.tf. Checks registry_path and latest_version,
// and that registry_path follows a rename.
func TestAccModuleResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(moduleName, description string) config.Variables {
		return config.Variables{
			"name":        config.StringVariable(name),
			"module_name": config.StringVariable(moduleName),
			"description": config.StringVariable(description),
		}
	}
	const module = "terrakube_module.test"

	// The data source reads the module back by organization, name and provider.
	sameAsDataSource := testAccCheckSameAttrs("data.terrakube_module.test", module,
		"id", "organization_id", "name", "provider_name", "description", "source", "registry_path")
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_module", testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
				return "/api/v1/organization/" + rs.Primary.Attributes["organization_id"] + "/module/" + rs.Primary.ID
			})),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("vpc", "first"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(module, "registry_path", name+"/vpc/aws"),
					// The repository does not resolve, so Terrakube never lists its tags.
					resource.TestCheckNoResourceAttr(module, "latest_version"),
					sameAsDataSource,
				),
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("vpc", "second"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(module, "description", "second"),
					resource.TestCheckResourceAttr(module, "registry_path", name+"/vpc/aws"),
					sameAsDataSource,
				),
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("network", "second"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(module, "registry_path", name+"/network/aws"),
					sameAsDataSource,
				),
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("network", "second"),
				ResourceName:    module,
				ImportState:     true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs := s.RootModule().Resources[module]
					return rs.Primary.Attributes["organization_id"] + "," + rs.Primary.ID, nil
				},
				ImportStateVerify: true,
				// The server refreshes the remote repository asynchronously between apply and import.
				ImportStateVerifyIgnore: []string{"last_refresh", "next_refresh", "last_refresh_error", "last_tag_detected_at"},
			},
		},
	})
}
