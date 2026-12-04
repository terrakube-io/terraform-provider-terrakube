package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var testAccRegistryProviderDestroyed = resource.ComposeAggregateTestCheckFunc(
	testAccCheckDestroyed("terrakube_registry_provider", testAccGoneUnder("provider")),
	testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
)

// testAccProviderVersionGone treats a provider version as gone when GET on it returns 404.
var testAccProviderVersionGone = testAccGoneUnder("provider", "provider_id", "version")

// Configuration: testdata/TestAccRegistryProviderResource/main.tf.
func TestAccRegistryProviderResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(description string) config.Variables {
		return config.Variables{"name": config.StringVariable(name), "description": config.StringVariable(description)}
	}
	const provider = "terrakube_registry_provider.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccRegistryProviderDestroyed,
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("first description"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(provider, "id"),
					resource.TestCheckResourceAttr(provider, "name", "internal"),
					resource.TestCheckResourceAttr(provider, "description", "first description"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("first description"),
				ResourceName:      provider,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(provider, "organization_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("second description"),
				Check:           resource.TestCheckResourceAttr(provider, "description", "second description"),
			},
		},
	})
}

// Configuration: testdata/TestAccRegistryProviderVersionResource/main.tf.
func TestAccRegistryProviderVersionResource(t *testing.T) {
	// status and deprecation_message were added in Terrakube 2.34.0.
	testAccRequireTerrakube(t, "2.34.0")
	name := "acc-" + acctest.RandString(8)
	variables := func(status string, protocols ...string) config.Variables {
		list := make([]config.Variable, 0, len(protocols))
		for _, p := range protocols {
			list = append(list, config.StringVariable(p))
		}
		return config.Variables{
			"name":      config.StringVariable(name),
			"status":    config.StringVariable(status),
			"protocols": config.ListVariable(list...),
		}
	}
	const version = "terrakube_registry_provider_version.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_registry_provider_version", testAccProviderVersionGone),
			testAccRegistryProviderDestroyed,
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("active", "6.0"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(version, "id"),
					resource.TestCheckResourceAttr(version, "version_number", "1.2.3"),
					resource.TestCheckResourceAttr(version, "protocols.#", "1"),
					resource.TestCheckResourceAttr(version, "protocols.0", "6.0"),
					resource.TestCheckResourceAttr(version, "status", "active"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("active", "6.0"),
				ResourceName:      version,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(version, "organization_id", "provider_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("deprecated", "5.0", "6.0"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(version, "protocols.#", "2"),
					resource.TestCheckResourceAttr(version, "status", "deprecated"),
					resource.TestCheckResourceAttr(version, "deprecation_message", "Upgrade to 2.0.0"),
				),
			},
		},
	})
}

// Configuration: testdata/TestAccRegistryProviderImplementationResource/main.tf.
func TestAccRegistryProviderImplementationResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(shasum string) config.Variables {
		return config.Variables{"name": config.StringVariable(name), "shasum": config.StringVariable(shasum)}
	}
	const (
		implementation = "terrakube_registry_provider_implementation.test"
		firstShasum    = "5d9c0ab18b6e3b7a7c2f1f0d8a3f2c8f3a2b1c0d9e8f7a6b5c4d3e2f1a0b9c8d"
		secondShasum   = "0a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f9"
	)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_registry_provider_implementation", testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
				a := rs.Primary.Attributes
				return "/api/v1/organization/" + a["organization_id"] + "/provider/" + a["provider_id"] +
					"/version/" + a["version_id"] + "/implementation/" + rs.Primary.ID
			})),
			testAccCheckDestroyed("terrakube_registry_provider_version", testAccProviderVersionGone),
			testAccRegistryProviderDestroyed,
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(firstShasum),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(implementation, "id"),
					resource.TestCheckResourceAttrPair(implementation, "version_id", "terrakube_registry_provider_version.test", "id"),
					resource.TestCheckResourceAttr(implementation, "os", "linux"),
					resource.TestCheckResourceAttr(implementation, "arch", "amd64"),
					resource.TestCheckResourceAttr(implementation, "shasum", firstShasum),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables(firstShasum),
				ResourceName:      implementation,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(implementation, "organization_id", "provider_id", "version_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(secondShasum),
				Check:           resource.TestCheckResourceAttr(implementation, "shasum", secondShasum),
			},
		},
	})
}

func TestAccRegistryProviderDataSource(t *testing.T) {
	testAccDataSource(t, testAccCheckSameAttrs("data.terrakube_registry_provider.test", "terrakube_registry_provider.test",
		"id", "organization_id", "name", "description"))
}

// testAccScheduleGone treats a workspace schedule as gone when GET on it returns 404. Schedules
// are addressed by workspace only.
var testAccScheduleGone = testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
	return "/api/v1/workspace/" + rs.Primary.Attributes["workspace_id"] + "/schedule/" + rs.Primary.ID
})

// Configuration: testdata/TestAccWorkspaceScheduleResource/main.tf.
func TestAccWorkspaceScheduleResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(schedule, template string) config.Variables {
		return config.Variables{
			"name":     config.StringVariable(name),
			"schedule": config.StringVariable(schedule),
			"template": config.StringVariable(template),
		}
	}
	const schedule = "terrakube_workspace_schedule.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_workspace_schedule", testAccScheduleGone),
			testAccCheckDestroyed("terrakube_workspace_cli", testAccWorkspaceGone),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("0 0 2 1 1 ?", "Plan"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(schedule, "id"),
					resource.TestCheckResourceAttrPair(schedule, "workspace_id", "terrakube_workspace_cli.test", "id"),
					resource.TestCheckResourceAttrPair(schedule, "template_id", "data.terrakube_organization_template.test", "id"),
					resource.TestCheckResourceAttr(schedule, "schedule", "0 0 2 1 1 ?"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("0 0 2 1 1 ?", "Plan"),
				ResourceName:      schedule,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(schedule, "workspace_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("0 30 3 1 1 ?", "Plan and apply"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(schedule, "schedule", "0 30 3 1 1 ?"),
					resource.TestCheckResourceAttrPair(schedule, "template_id", "data.terrakube_organization_template.test", "id"),
				),
			},
		},
	})
}

func TestAccWorkspaceScheduleDataSource(t *testing.T) {
	testAccDataSource(t, testAccCheckSameAttrs("data.terrakube_workspace_schedule.test", "terrakube_workspace_schedule.test",
		"id", "workspace_id", "template_id", "schedule"))
}
