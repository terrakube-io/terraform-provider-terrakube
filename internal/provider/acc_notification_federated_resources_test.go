package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccNotificationGone treats a notification configuration as gone when GET on it returns 404.
// terrakube-go reads one at the top level, whether it belongs to an organization or a workspace.
var testAccNotificationGone = testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
	return "/api/v1/notification_configuration/" + rs.Primary.ID
})

// testAccNotificationSteps creates a notification configuration, imports it, then changes its
// trigger statuses, message style and whether it is active.
func testAccNotificationSteps(resourceName string, importAttrs ...string) []resource.TestStep {
	name := "acc-" + acctest.RandString(8)
	variables := func(messageStyle string, active bool, statuses ...string) config.Variables {
		list := make([]config.Variable, 0, len(statuses))
		for _, s := range statuses {
			list = append(list, config.StringVariable(s))
		}
		return config.Variables{
			"name":          config.StringVariable(name),
			"statuses":      config.ListVariable(list...),
			"message_style": config.StringVariable(messageStyle),
			"active":        config.BoolVariable(active),
		}
	}
	return []resource.TestStep{
		{
			ConfigDirectory: config.TestNameDirectory(),
			ConfigVariables: variables("DETAILED", true, "completed"),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "name", "deployments"),
				resource.TestCheckResourceAttr(resourceName, "channel_type", "WEBHOOK"),
				resource.TestCheckResourceAttr(resourceName, "trigger_statuses.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "trigger_statuses.0", "completed"),
				resource.TestCheckResourceAttr(resourceName, "message_style", "DETAILED"),
				resource.TestCheckResourceAttr(resourceName, "active", "true"),
			),
		},
		{
			ConfigDirectory:   config.TestNameDirectory(),
			ConfigVariables:   variables("DETAILED", true, "completed"),
			ResourceName:      resourceName,
			ImportState:       true,
			ImportStateIdFunc: testAccImportID(resourceName, importAttrs...),
			ImportStateVerify: true,
		},
		{
			ConfigDirectory: config.TestNameDirectory(),
			ConfigVariables: variables("SIMPLE", false, "completed", "rejected"),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(resourceName, "trigger_statuses.#", "2"),
				resource.TestCheckResourceAttr(resourceName, "message_style", "SIMPLE"),
				resource.TestCheckResourceAttr(resourceName, "active", "false"),
			),
		},
	}
}

// Configuration: testdata/TestAccOrganizationNotificationConfigurationResource/main.tf.
func TestAccOrganizationNotificationConfigurationResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_organization_notification_configuration", testAccNotificationGone),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: testAccNotificationSteps("terrakube_organization_notification_configuration.test", "organization_id"),
	})
}

// Configuration: testdata/TestAccWorkspaceNotificationConfigurationResource/main.tf.
func TestAccWorkspaceNotificationConfigurationResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_workspace_notification_configuration", testAccNotificationGone),
			testAccCheckDestroyed("terrakube_workspace_cli", testAccWorkspaceGone),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: testAccNotificationSteps("terrakube_workspace_notification_configuration.test", "organization_id", "workspace_id"),
	})
}

func TestAccNotificationConfigurationDataSource(t *testing.T) {
	testAccDataSource(t, testAccCheckSameAttrs("data.terrakube_notification_configuration.test", "terrakube_organization_notification_configuration.test",
		"id", "organization_id", "name", "description", "channel_type", "destination_url", "message_style", "active",
		"trigger_statuses.#", "trigger_statuses.0", "trigger_statuses.1"))
}

// testAccFederatedGone treats a federated credential as gone when GET on it returns 404.
// Federated credentials are global, not part of an organization.
var testAccFederatedGone = testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
	return "/api/v1/federated/" + rs.Primary.ID
})

// Configuration: testdata/TestAccFederatedCredentialResource/main.tf.
func TestAccFederatedCredentialResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(audience string) config.Variables {
		return config.Variables{"name": config.StringVariable(name), "audience": config.StringVariable(audience)}
	}
	const credential = "terrakube_federated_credential.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroyed("terrakube_federated_credential", testAccFederatedGone),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("terrakube"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(credential, "id"),
					resource.TestCheckResourceAttr(credential, "name", name),
					resource.TestCheckResourceAttr(credential, "issuer_url", "https://token.actions.githubusercontent.com"),
					resource.TestCheckResourceAttr(credential, "audience", "terrakube"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("terrakube"),
				ResourceName:      credential,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("terrakube-ci"),
				Check:           resource.TestCheckResourceAttr(credential, "audience", "terrakube-ci"),
			},
		},
	})
}

// Configuration: testdata/TestAccFederatedCredentialClaimResource/main.tf.
func TestAccFederatedCredentialClaimResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(value string) config.Variables {
		return config.Variables{"name": config.StringVariable(name), "claim_value": config.StringVariable(value)}
	}
	const claim = "terrakube_federated_credential_claim.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_federated_credential_claim", testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
				return "/api/v1/federated/" + rs.Primary.Attributes["federated_credential_id"] + "/claims/" + rs.Primary.ID
			})),
			testAccCheckDestroyed("terrakube_federated_credential", testAccFederatedGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("example-org"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(claim, "id"),
					resource.TestCheckResourceAttrPair(claim, "federated_credential_id", "terrakube_federated_credential.test", "id"),
					resource.TestCheckResourceAttr(claim, "claim_key", "repository_owner"),
					resource.TestCheckResourceAttr(claim, "claim_value", "example-org"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("example-org"),
				ResourceName:      claim,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(claim, "federated_credential_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("another-org"),
				Check:           resource.TestCheckResourceAttr(claim, "claim_value", "another-org"),
			},
		},
	})
}

func TestAccFederatedCredentialDataSource(t *testing.T) {
	testAccDataSource(t, testAccCheckSameAttrs("data.terrakube_federated_credential.test", "terrakube_federated_credential.test",
		"id", "name", "issuer_url", "audience"))
}
