package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var testAccCollectionDestroyed = resource.ComposeAggregateTestCheckFunc(
	testAccCheckDestroyed("terrakube_collection_item", testAccGoneUnder("collection", "collection_id", "item")),
	testAccCheckDestroyed("terrakube_collection", testAccGoneUnder("collection")),
	testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
)

// Configuration: testdata/TestAccCollectionResource/main.tf.
func TestAccCollectionResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(collectionName, description string) config.Variables {
		return config.Variables{
			"name":            config.StringVariable(name),
			"collection_name": config.StringVariable(collectionName),
			"description":     config.StringVariable(description),
		}
	}
	const collection = "terrakube_collection.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCollectionDestroyed,
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("shared-settings", "first description"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(collection, "id"),
					resource.TestCheckResourceAttr(collection, "name", "shared-settings"),
					resource.TestCheckResourceAttr(collection, "description", "first description"),
					resource.TestCheckResourceAttr(collection, "priority", "10"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("shared-settings", "first description"),
				ResourceName:      collection,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(collection, "organization_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("common-settings", "second description"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(collection, "name", "common-settings"),
					resource.TestCheckResourceAttr(collection, "description", "second description"),
				),
			},
		},
	})
}

// Configuration: testdata/TestAccCollectionItemResource/main.tf. A collection item has the same
// schema as a variable, so it reuses the variable steps: a plain and a sensitive item.
func TestAccCollectionItemResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCollectionDestroyed,
		Steps:                    testAccVariableSteps("terrakube_collection_item", "organization_id", "collection_id"),
	})
}

// Configuration: testdata/TestAccCollectionItemResource_writeOnly/main.tf.
func TestAccCollectionItemResource_writeOnly(t *testing.T) {
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   testAccWriteOnlyVersionChecks,
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCollectionDestroyed,
		Steps:                    testAccWriteOnlyVariableSteps("terrakube_collection_item.test"),
	})
}

// Configuration: testdata/TestAccCollectionReferenceResource/main.tf.
func TestAccCollectionReferenceResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(description string) config.Variables {
		return config.Variables{"name": config.StringVariable(name), "description": config.StringVariable(description)}
	}
	const reference = "terrakube_collection_reference.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_collection_reference", testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
				return "/api/v1/reference/" + rs.Primary.ID
			})),
			testAccCheckDestroyed("terrakube_workspace_cli", testAccWorkspaceGone),
			testAccCollectionDestroyed,
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("first description"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(reference, "id"),
					resource.TestCheckResourceAttrPair(reference, "collection_id", "terrakube_collection.test", "id"),
					resource.TestCheckResourceAttrPair(reference, "workspace_id", "terrakube_workspace_cli.test", "id"),
					resource.TestCheckResourceAttr(reference, "description", "first description"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("first description"),
				ResourceName:      reference,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(reference, "organization_id", "collection_id", "workspace_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("second description"),
				Check:           resource.TestCheckResourceAttr(reference, "description", "second description"),
			},
		},
	})
}

func TestAccCollectionDataSource(t *testing.T) {
	testAccDataSource(t, testAccCheckSameAttrs("data.terrakube_collection.test", "terrakube_collection.test",
		"id", "organization_id", "name", "description", "priority"))
}

func TestAccCollectionItemDataSource(t *testing.T) {
	testAccDataSource(t, testAccCheckSameAttrs("data.terrakube_collection_item.test", "terrakube_collection_item.test",
		"id", "organization_id", "collection_id", "key", "value", "description", "category", "sensitive", "hcl"))
}
