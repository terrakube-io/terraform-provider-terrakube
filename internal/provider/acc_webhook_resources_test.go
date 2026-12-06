package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Webhooks and their events are read by id alone, at /api/v1/webhook/<id> and
// /api/v1/webhook_event/<id>.
var (
	testAccWebhookGone = testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
		return "/api/v1/webhook/" + rs.Primary.ID
	})
	testAccWebhookEventGone = testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
		return "/api/v1/webhook_event/" + rs.Primary.ID
	})
)

// Configuration: testdata/TestAccWorkspaceWebhookResource/main.tf. The webhook uses the shared v2
// path, so Terrakube doesn't call GitHub while the test runs. terrakube_workspace_webhook, the v1
// resource, always calls the VCS API when it is created, so it isn't covered here.
//
// For a v2 webhook, a Terrakube background job keeps a repository webhook row that refers to the
// VCS connection, and removes it once no workspace has a v2 webhook for the repository. Until it
// does, deleting the connection fails with 409 Conflict. Terrakube drops a sync while another for
// the same repository is pending, so the steps leave time between changes: the second-to-last
// step removes the event, the last removes the webhook, and the destroy removes the connection.
func TestAccWorkspaceWebhookResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(branch string, priority int) config.Variables {
		return config.Variables{
			"name":     config.StringVariable(name),
			"branch":   config.StringVariable(branch),
			"priority": config.IntegerVariable(priority),
		}
	}
	withoutEvent := variables("release", 50)
	withoutEvent["event"] = config.BoolVariable(false)
	withoutWebhook := variables("release", 50)
	withoutWebhook["webhook"] = config.BoolVariable(false)
	// The webhook and event have count, so the state knows them as .0 and import as [0].
	const (
		webhook       = "terrakube_workspace_webhook_v2.test.0"
		event         = "terrakube_workspace_webhook_event.test.0"
		webhookImport = "terrakube_workspace_webhook_v2.test[0]"
		eventImport   = "terrakube_workspace_webhook_event.test[0]"
	)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_workspace_webhook_event", testAccWebhookEventGone),
			testAccCheckDestroyed("terrakube_workspace_webhook_v2", testAccWebhookGone),
			testAccCheckDestroyed("terrakube_workspace_vcs", testAccWorkspaceGone),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("main", 100),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(webhook, "id"),
					resource.TestCheckResourceAttrPair(webhook, "workspace_id", "terrakube_workspace_vcs.test", "id"),
					resource.TestCheckResourceAttr(webhook, "migrated_v2", "true"),
					// Terrakube sets up and shares the repository hook later, so there is no hook id yet.
					resource.TestCheckResourceAttr(webhook, "remote_hook_id", ""),
					resource.TestCheckResourceAttrSet(event, "id"),
					resource.TestCheckResourceAttrPair(event, "webhook_id", webhook, "id"),
					resource.TestCheckResourceAttr(event, "event", "PUSH"),
					resource.TestCheckResourceAttr(event, "branch.#", "1"),
					resource.TestCheckResourceAttr(event, "branch.0", "main"),
					resource.TestCheckResourceAttr(event, "path.0", "terraform/*"),
					resource.TestCheckResourceAttr(event, "path_type", "PATTERN"),
					resource.TestCheckResourceAttr(event, "priority", "100"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("main", 100),
				ResourceName:      webhookImport,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(webhook, "organization_id", "workspace_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("main", 100),
				ResourceName:      eventImport,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(event, "webhook_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("release", 50),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(event, "branch.0", "release"),
					resource.TestCheckResourceAttr(event, "priority", "50"),
				),
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: withoutEvent,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(eventImport, plancheck.ResourceActionDestroy)},
				},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: withoutWebhook,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(webhookImport, plancheck.ResourceActionDestroy)},
				},
			},
		},
	})
}
