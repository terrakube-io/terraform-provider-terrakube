package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Policy sets and their parameters, attachments and exemptions were added in Terrakube 2.34.0. Policy
// sets and exemptions are read by id alone, and parameters and attachments under their policy set.
var (
	testAccPolicySetGone = testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
		return "/api/v1/policy_set/" + rs.Primary.ID
	})
	testAccPolicyExemptionGone = testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
		return "/api/v1/policy_exemption/" + rs.Primary.ID
	})
)

// testAccGoneUnderPolicySet treats a policy set's child as gone when GET returns 404 on
// /api/v1/policy_set/<policy_set_id>/<collection>/<id>.
func testAccGoneUnderPolicySet(collection string) func(rs *terraform.ResourceState) (bool, error) {
	return testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
		return "/api/v1/policy_set/" + rs.Primary.Attributes["policy_set_id"] + "/" + collection + "/" + rs.Primary.ID
	})
}

// testAccPolicySetDestroyed checks that the policy set and organization each test creates are gone.
var testAccPolicySetDestroyed = resource.ComposeAggregateTestCheckFunc(
	testAccCheckDestroyed("terrakube_policy_set", testAccPolicySetGone),
	testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
)

// Configuration: testdata/TestAccPolicySetResource/main.tf.
func TestAccPolicySetResource(t *testing.T) {
	testAccRequireTerrakube(t, "2.34.0")
	name := "acc-" + acctest.RandString(8)
	variables := func(description, enforcementLevel string) config.Variables {
		return config.Variables{
			"name":              config.StringVariable(name),
			"description":       config.StringVariable(description),
			"enforcement_level": config.StringVariable(enforcementLevel),
		}
	}
	const policySet = "terrakube_policy_set.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccPolicySetDestroyed,
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("first description", "advisory"),
				Check: resource.ComposeAggregateTestCheckFunc(
					// The policy set could only be created through the team's manage_policies.
					resource.TestCheckResourceAttr("terrakube_team.admins", "manage_policies", "true"),
					resource.TestCheckResourceAttrSet(policySet, "id"),
					resource.TestCheckResourceAttr(policySet, "name", "guardrails"),
					resource.TestCheckResourceAttr(policySet, "description", "first description"),
					resource.TestCheckResourceAttr(policySet, "enforcement_level", "advisory"),
					resource.TestCheckResourceAttr(policySet, "override_team", "TERRAKUBE_ADMIN"),
					testAccCheckSameAttrs("data.terrakube_policy_set.test", policySet,
						"id", "organization_id", "name", "description", "enforcement_level", "override_team", "global"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("first description", "advisory"),
				ResourceName:      policySet,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(policySet, "organization_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("second description", "soft_mandatory"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(policySet, "description", "second description"),
					resource.TestCheckResourceAttr(policySet, "enforcement_level", "soft_mandatory"),
				),
			},
		},
	})
}

// Configuration: testdata/TestAccPolicySetParameterResource/main.tf.
func TestAccPolicySetParameterResource(t *testing.T) {
	testAccRequireTerrakube(t, "2.34.0")
	name := "acc-" + acctest.RandString(8)
	variables := func(value string) config.Variables {
		return config.Variables{"name": config.StringVariable(name), "value": config.StringVariable(value)}
	}
	const parameter = "terrakube_policy_set_parameter.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_policy_set_parameter", testAccGoneUnderPolicySet("parameters")),
			testAccPolicySetDestroyed,
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("50"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(parameter, "id"),
					resource.TestCheckResourceAttr(parameter, "key", "max_resource_changes"),
					resource.TestCheckResourceAttr(parameter, "value", "50"),
					testAccCheckSameAttrs("data.terrakube_policy_set_parameter.test", parameter,
						"id", "policy_set_id", "key", "value", "description"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("50"),
				ResourceName:      parameter,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(parameter, "policy_set_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("10"),
				Check:           resource.TestCheckResourceAttr(parameter, "value", "10"),
			},
		},
	})
}

// Configuration: testdata/TestAccPolicyAttachmentResource/main.tf. The attachment moves from a
// workspace to a tag, which replaces it.
func TestAccPolicyAttachmentResource(t *testing.T) {
	testAccRequireTerrakube(t, "2.34.0")
	name := "acc-" + acctest.RandString(8)
	variables := func(target string) config.Variables {
		return config.Variables{"name": config.StringVariable(name), "target": config.StringVariable(target)}
	}
	const attachment = "terrakube_policy_attachment.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_policy_attachment", testAccGoneUnderPolicySet("attachments")),
			testAccCheckDestroyed("terrakube_workspace_cli", testAccWorkspaceGone),
			testAccPolicySetDestroyed,
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("workspace"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(attachment, "id"),
					resource.TestCheckResourceAttrPair(attachment, "workspace_id", "terrakube_workspace_cli.test", "id"),
					resource.TestCheckNoResourceAttr(attachment, "tag_id"),
					testAccCheckSameAttrs("data.terrakube_policy_attachment.test.0", attachment,
						"id", "policy_set_id", "workspace_id"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("workspace"),
				ResourceName:      attachment,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(attachment, "policy_set_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("tag"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(attachment, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(attachment, "tag_id", "terrakube_organization_tag.test", "id"),
					resource.TestCheckNoResourceAttr(attachment, "workspace_id"),
				),
			},
		},
	})
}

// Configuration: testdata/TestAccPolicyExemptionResource/main.tf.
func TestAccPolicyExemptionResource(t *testing.T) {
	testAccRequireTerrakube(t, "2.34.0")
	name := "acc-" + acctest.RandString(8)
	variables := func(justification, expiresAt string) config.Variables {
		return config.Variables{
			"name":          config.StringVariable(name),
			"justification": config.StringVariable(justification),
			"expires_at":    config.StringVariable(expiresAt),
		}
	}
	const exemption = "terrakube_policy_exemption.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_policy_exemption", testAccPolicyExemptionGone),
			testAccCheckDestroyed("terrakube_workspace_cli", testAccWorkspaceGone),
			testAccPolicySetDestroyed,
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("first justification", "2099-01-01T00:00:00Z"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(exemption, "id"),
					resource.TestCheckResourceAttr(exemption, "rule_id", "no_public_buckets"),
					resource.TestCheckResourceAttr(exemption, "justification", "first justification"),
					resource.TestCheckResourceAttr(exemption, "expires_at", "2099-01-01T00:00:00Z"),
					resource.TestCheckResourceAttrPair(exemption, "workspace_id", "terrakube_workspace_cli.test", "id"),
					testAccCheckSameAttrs("data.terrakube_policy_exemption.test", exemption,
						"id", "organization_id", "policy_set_id", "rule_id", "ticket_reference", "justification", "workspace_id"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("first justification", "2099-01-01T00:00:00Z"),
				ResourceName:      exemption,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(exemption, "organization_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("second justification", "2099-06-30T12:00:00Z"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(exemption, "justification", "second justification"),
					resource.TestCheckResourceAttr(exemption, "expires_at", "2099-06-30T12:00:00Z"),
				),
			},
		},
	})
}
