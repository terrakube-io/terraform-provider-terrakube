package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// TestAccResourceIdentity checks the identity Terraform stores for resources with one and two
// identity attributes, and imports them with an identity instead of an import ID. It uses
// the configuration of TestAccWorkspaceRunTriggerResource.
func TestAccResourceIdentity(t *testing.T) {
	// Run triggers were added in Terrakube 2.34.0.
	testAccRequireTerrakube(t, "2.34.0")
	name := "acc-" + acctest.RandString(8)
	configDirectory := config.StaticDirectory("testdata/TestAccWorkspaceRunTriggerResource")
	variables := config.Variables{"name": config.StringVariable(name), "enabled": config.BoolVariable(true)}

	identityMatchesState := func(address string, attributes ...string) []statecheck.StateCheck {
		checks := []statecheck.StateCheck{}
		for _, attribute := range attributes {
			checks = append(checks, statecheck.ExpectIdentityValueMatchesState(address, tfjsonpath.New(attribute)))
		}
		return checks
	}
	var checks []statecheck.StateCheck
	checks = append(checks, statecheck.ExpectIdentity("terrakube_organization.test", map[string]knownvalue.Check{"id": knownvalue.NotNull()}))
	checks = append(checks, identityMatchesState("terrakube_organization.test", "id")...)
	checks = append(checks, statecheck.ExpectIdentity("terrakube_team.admins", map[string]knownvalue.Check{
		"organization_id": knownvalue.NotNull(), "id": knownvalue.NotNull(),
	}))
	checks = append(checks, identityMatchesState("terrakube_team.admins", "organization_id", "id")...)
	checks = append(checks, identityMatchesState("terrakube_workspace_cli.upstream", "organization_id", "id")...)
	checks = append(checks, identityMatchesState("terrakube_workspace_run_trigger.test", "id")...)

	importStep := func(address string) resource.TestStep {
		return resource.TestStep{
			ConfigDirectory: configDirectory,
			ConfigVariables: variables,
			ResourceName:    address,
			ImportState:     true,
			ImportStateKind: resource.ImportBlockWithResourceIdentity,
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_12_0)},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_workspace_cli", testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
				return "/api/v1/organization/" + rs.Primary.Attributes["organization_id"] + "/workspace/" + rs.Primary.ID
			})),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory:   configDirectory,
				ConfigVariables:   variables,
				ConfigStateChecks: checks,
			},
			importStep("terrakube_organization.test"),
			importStep("terrakube_team.admins"),
			importStep("terrakube_workspace_cli.upstream"),
			importStep("terrakube_workspace_run_trigger.test"),
		},
	})
}

// TestAccResourceIdentity_deletedOutsideTerraform deletes a resource through the API and checks
// the next plan creates it again. Read then removes a resource whose stored identity may still be
// empty (Terraform 1.11, or state from before identity), so it runs on every version.
// Configuration: testdata/TestAccOrganizationTagResource_moveOrganization/main.tf.
func TestAccResourceIdentity_deletedOutsideTerraform(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	configDirectory := config.StaticDirectory("testdata/TestAccOrganizationTagResource_moveOrganization")
	variables := config.Variables{"name": config.StringVariable(name), "owner": config.StringVariable("a")}
	const tag = "terrakube_organization_tag.test"
	var organizationID, tagID string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: configDirectory,
				ConfigVariables: variables,
				Check: func(s *terraform.State) error {
					rs := s.RootModule().Resources[tag]
					organizationID, tagID = rs.Primary.Attributes["organization_id"], rs.Primary.ID
					return nil
				},
			},
			{
				PreConfig: func() {
					if status, body, err := testAccAPIDelete("/api/v1/organization/" + organizationID + "/tag/" + tagID); err != nil || status >= 300 {
						t.Fatalf("deleting the tag: status %d, %v: %s", status, err, body)
					}
				},
				ConfigDirectory: configDirectory,
				ConfigVariables: variables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(tag, plancheck.ResourceActionCreate)},
				},
			},
		},
	})
}
