package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Configuration: testdata/TestAccOrganizationTagResource_moveOrganization/main.tf. A tag moved to
// another organization is replaced: Terrakube cannot move it, and an in-place update used to
// patch it under the old organization while the state named the new one.
func TestAccOrganizationTagResource_moveOrganization(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(owner string) config.Variables {
		return config.Variables{"name": config.StringVariable(name), "owner": config.StringVariable(owner)}
	}
	const tag = "terrakube_organization_tag.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("a"),
				Check:           resource.TestCheckResourceAttrPair(tag, "organization_id", "terrakube_organization.a", "id"),
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("b"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(tag, plancheck.ResourceActionDestroyBeforeCreate)},
				},
				Check: resource.TestCheckResourceAttrPair(tag, "organization_id", "terrakube_organization.b", "id"),
			},
		},
	})
}
