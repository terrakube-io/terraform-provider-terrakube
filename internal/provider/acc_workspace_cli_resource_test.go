package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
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
			testAccCheckDestroyed("terrakube_workspace_cli", testAccWorkspaceGone),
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
				ImportStateIdFunc: testAccImportID(shared, "organization_id"),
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

// Configuration: testdata/TestAccWorkspaceCliResource/main.tf.
func TestAccWorkspaceCliResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(description, iacVersion, executionMode, folder string) config.Variables {
		vars := config.Variables{
			"name":           config.StringVariable(name),
			"description":    config.StringVariable(description),
			"iac_version":    config.StringVariable(iacVersion),
			"execution_mode": config.StringVariable(executionMode),
		}
		// An empty folder leaves the attribute unset.
		if folder != "" {
			vars["folder"] = config.StringVariable(folder)
		}
		return vars
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_workspace_cli", testAccWorkspaceGone),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("first description", "1.12.5", "local", "/services/payments-api"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("terrakube_workspace_cli.test", "id"),
					resource.TestCheckResourceAttrPair("terrakube_workspace_cli.test", "organization_id", "terrakube_organization.test", "id"),
					resource.TestCheckResourceAttr("terrakube_workspace_cli.test", "name", name),
					resource.TestCheckResourceAttr("terrakube_workspace_cli.test", "description", "first description"),
					resource.TestCheckResourceAttr("terrakube_workspace_cli.test", "execution_mode", "local"),
					resource.TestCheckResourceAttr("terrakube_workspace_cli.test", "iac_type", "tofu"),
					resource.TestCheckResourceAttr("terrakube_workspace_cli.test", "iac_version", "1.12.5"),
					resource.TestCheckResourceAttr("terrakube_workspace_cli.test", "folder", "/services/payments-api"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("first description", "1.12.5", "local", ""),
				ResourceName:      "terrakube_workspace_cli.test",
				ImportState:       true,
				ImportStateIdFunc: testAccImportID("terrakube_workspace_cli.test", "organization_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("first description", "1.12.5", "local", ""),
				PlanOnly:        true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("second description", "1.12.5", "local", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("terrakube_workspace_cli.test", "description", "second description"),
					resource.TestCheckResourceAttr("terrakube_workspace_cli.test", "folder", "/services/payments-api"),
				),
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("second description", "1.11.6", "remote", "/"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("terrakube_workspace_cli.test", "iac_version", "1.11.6"),
					resource.TestCheckResourceAttr("terrakube_workspace_cli.test", "execution_mode", "remote"),
					resource.TestCheckResourceAttr("terrakube_workspace_cli.test", "folder", "/"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("second description", "1.11.6", "remote", ""),
				ResourceName:      "terrakube_workspace_cli.test",
				ImportState:       true,
				ImportStateIdFunc: testAccImportID("terrakube_workspace_cli.test", "organization_id"),
				ImportStateVerify: true,
			},
		},
	})
}
