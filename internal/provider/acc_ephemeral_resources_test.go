package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/echoprovider"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// Ephemeral values never reach the state, so these tests copy them into the state of the echo
// provider's echo resource to check them.
var testAccEphemeralProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"terrakube": providerserver.NewProtocol6WithError(New("test")()),
	"echo":      echoprovider.NewProviderServer(),
}

// Configuration: testdata/TestAccOutputEphemeralResource/main.tf. A workspace without runs has
// no outputs. Terraform opens an ephemeral resource while it plans, so the first step creates the
// workspace and the second reads its outputs. The test proves the ephemeral resource is
// registered, gets the client and finds the organization and workspace through the real API; a
// null result is also what an Open that read nothing would return. Reading the state file and
// splitting sensitive outputs are covered by the httptest unit tests.
func TestAccOutputEphemeralResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	resource.Test(t, resource.TestCase{
		PreCheck:               func() { testAccPreCheck(t) },
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_10_0)},
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_workspace_cli", testAccGoneWhenNotFound(func(rs *terraform.ResourceState) string {
				return "/api/v1/organization/" + rs.Primary.Attributes["organization_id"] + "/workspace/" + rs.Primary.ID
			})),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				// The configuration has a provider block, so the providers are set on the step.
				ProtoV6ProviderFactories: testAccEphemeralProviderFactories,
				ConfigDirectory:          config.TestNameDirectory(),
				ConfigVariables:          config.Variables{"name": config.StringVariable(name), "read": config.BoolVariable(false)},
			},
			{
				ProtoV6ProviderFactories: testAccEphemeralProviderFactories,
				ConfigDirectory:          config.TestNameDirectory(),
				ConfigVariables:          config.Variables{"name": config.StringVariable(name), "read": config.BoolVariable(true)},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("echo.outputs[0]", tfjsonpath.New("data"), knownvalue.Null()),
				},
			},
		},
	})
}
