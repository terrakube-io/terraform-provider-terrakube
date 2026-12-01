package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccGoneUnder treats an object as gone when GET returns 404 on its path, built from its
// organization, then the given state attributes and path segments in turn, then its id. For
// example ("workspace", "workspace_id", "access") gives
// /api/v1/organization/<org>/workspace/<workspace_id>/access/<id>.
func testAccGoneUnder(collection string, parent ...string) func(rs *terraform.ResourceState) (bool, error) {
	return testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
		path := "/api/v1/organization/" + rs.Primary.Attributes["organization_id"]
		if len(parent) == 2 {
			path += "/" + collection + "/" + rs.Primary.Attributes[parent[0]] + "/" + parent[1]
		} else {
			path += "/" + collection
		}
		return path + "/" + rs.Primary.ID
	})
}

// testAccContains matches a string attribute that contains s.
func testAccContains(s string) *regexp.Regexp {
	return regexp.MustCompile(regexp.QuoteMeta(s))
}

// Configuration: testdata/TestAccTeamResource/main.tf.
func TestAccTeamResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(manageState bool) config.Variables {
		return config.Variables{"name": config.StringVariable(name), "manage_state": config.BoolVariable(manageState)}
	}
	const team = "terrakube_team.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_team", testAccGoneUnder("team")),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(team, "id"),
					resource.TestCheckResourceAttr(team, "name", "developers"),
					resource.TestCheckResourceAttr(team, "manage_workspace", "true"),
					resource.TestCheckResourceAttr(team, "manage_state", "false"),
					resource.TestCheckResourceAttr(team, "manage_job", "false"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables(false),
				ResourceName:      team,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(team, "organization_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(true),
				Check:           resource.TestCheckResourceAttr(team, "manage_state", "true"),
			},
		},
	})
}

// Configuration: testdata/TestAccProjectResource/main.tf.
func TestAccProjectResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(projectName, description string) config.Variables {
		return config.Variables{
			"name":         config.StringVariable(name),
			"project_name": config.StringVariable(projectName),
			"description":  config.StringVariable(description),
		}
	}
	const project = "terrakube_project.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_project", testAccGoneUnder("project")),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("network", "first description"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(project, "id"),
					resource.TestCheckResourceAttr(project, "name", "network"),
					resource.TestCheckResourceAttr(project, "description", "first description"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("network", "first description"),
				ResourceName:      project,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(project, "organization_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("networking", "second description"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(project, "name", "networking"),
					resource.TestCheckResourceAttr(project, "description", "second description"),
				),
			},
		},
	})
}

// Configuration: testdata/TestAccOrganizationTemplateResource/main.tf.
func TestAccOrganizationTemplateResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(description, stepName string) config.Variables {
		return config.Variables{
			"name":        config.StringVariable(name),
			"description": config.StringVariable(description),
			"step_name":   config.StringVariable(stepName),
		}
	}
	const template = "terrakube_organization_template.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_organization_template", testAccGoneUnder("template")),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("first description", "Plan"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(template, "id"),
					resource.TestCheckResourceAttr(template, "name", "acceptance"),
					resource.TestCheckResourceAttr(template, "description", "first description"),
					resource.TestCheckResourceAttr(template, "version", "1.0.0"),
					resource.TestMatchResourceAttr(template, "content", testAccContains(`name: "Plan"`)),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("first description", "Plan"),
				ResourceName:      template,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(template, "organization_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("second description", "Plan only"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(template, "description", "second description"),
					resource.TestMatchResourceAttr(template, "content", testAccContains(`name: "Plan only"`)),
				),
			},
		},
	})
}

// testAccAccessSteps creates a team's access to a workspace or project, imports it, and gives the
// team state management.
func testAccAccessSteps(resourceName, parentAttr string) []resource.TestStep {
	name := "acc-" + acctest.RandString(8)
	variables := func(manageState bool) config.Variables {
		return config.Variables{"name": config.StringVariable(name), "manage_state": config.BoolVariable(manageState)}
	}
	return []resource.TestStep{
		{
			ConfigDirectory: config.TestNameDirectory(),
			ConfigVariables: variables(false),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttrSet(resourceName, parentAttr),
				resource.TestCheckResourceAttr(resourceName, "name", "developers"),
				resource.TestCheckResourceAttr(resourceName, "manage_workspace", "false"),
				resource.TestCheckResourceAttr(resourceName, "manage_state", "false"),
				resource.TestCheckResourceAttr(resourceName, "manage_job", "true"),
			),
		},
		{
			ConfigDirectory:   config.TestNameDirectory(),
			ConfigVariables:   variables(false),
			ResourceName:      resourceName,
			ImportState:       true,
			ImportStateIdFunc: testAccImportID(resourceName, "organization_id", parentAttr),
			ImportStateVerify: true,
		},
		{
			ConfigDirectory: config.TestNameDirectory(),
			ConfigVariables: variables(true),
			Check:           resource.TestCheckResourceAttr(resourceName, "manage_state", "true"),
		},
	}
}

// Configuration: testdata/TestAccWorkspaceAccessResource/main.tf.
func TestAccWorkspaceAccessResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_workspace_access", testAccGoneUnder("workspace", "workspace_id", "access")),
			testAccCheckDestroyed("terrakube_workspace_cli", testAccWorkspaceGone),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: testAccAccessSteps("terrakube_workspace_access.test", "workspace_id"),
	})
}

// Configuration: testdata/TestAccProjectAccessResource/main.tf.
func TestAccProjectAccessResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_project_access", testAccGoneUnder("project", "project_id", "projectAccess")),
			testAccCheckDestroyed("terrakube_project", testAccGoneUnder("project")),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: testAccAccessSteps("terrakube_project_access.test", "project_id"),
	})
}

// Configuration: testdata/TestAccWorkspaceTagResource/main.tf. A workspace tag can't be imported,
// so the steps add a value, change it, and remove it again.
func TestAccWorkspaceTagResource(t *testing.T) {
	// Tag values were added in Terrakube 2.34.0.
	testAccRequireTerrakube(t, "2.34.0")
	name := "acc-" + acctest.RandString(8)
	variables := func(value *string) config.Variables {
		v := config.Variables{"name": config.StringVariable(name)}
		if value != nil {
			v["value"] = config.StringVariable(*value)
		}
		return v
	}
	production, staging := "production", "staging"
	const tag = "terrakube_workspace_tag.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_workspace_tag", testAccGoneUnder("workspace", "workspace_id", "workspaceTag")),
			testAccCheckDestroyed("terrakube_workspace_cli", testAccWorkspaceGone),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(&production),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(tag, "id"),
					resource.TestCheckResourceAttrPair(tag, "tag_id", "terrakube_organization_tag.environment", "id"),
					resource.TestCheckResourceAttr(tag, "value", "production"),
				),
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(&staging),
				Check:           resource.TestCheckResourceAttr(tag, "value", "staging"),
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(nil),
				Check:           resource.TestCheckNoResourceAttr(tag, "value"),
			},
		},
	})
}
