package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccTeamTokenGone treats a team token as gone when the list of the caller's team tokens no
// longer has it.
func testAccTeamTokenGone(rs *terraform.ResourceState) (bool, error) {
	status, body, err := testAccAPIGet("/access-token/v1/teams")
	if err != nil {
		return false, err
	}
	// Terrakube answers this list with 202 Accepted.
	if status != http.StatusOK && status != http.StatusAccepted {
		return false, fmt.Errorf("listing team tokens: status %d", status)
	}
	var tokens []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &tokens); err != nil {
		return false, err
	}
	for _, token := range tokens {
		if token.ID == rs.Primary.ID {
			return false, nil
		}
	}
	return true, nil
}

// testAccCheckTeamTokenWorks checks that the API accepts the token's value.
func testAccCheckTeamTokenWorks(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("%s not found in state", resourceName)
		}
		request, err := http.NewRequest(http.MethodGet, os.Getenv("TERRAKUBE_ENDPOINT")+"/api/v1/organization", nil)
		if err != nil {
			return err
		}
		request.Header.Set("Authorization", "Bearer "+rs.Primary.Attributes["value"])
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("the API rejected the team token: status %d", response.StatusCode)
		}
		return nil
	}
}

// Configuration: testdata/TestAccTeamTokenResource/main.tf. Every attribute forces a new token, so
// the last step replaces it. The API never returns a token's value again, so the import can't
// check it.
func TestAccTeamTokenResource(t *testing.T) {
	// Since 2.34.0, a personal access token can create team tokens only with TokenAllowPatIssuance,
	// which scripts/acceptance/compose.yaml sets.
	testAccRequireTerrakube(t, "2.34.0")
	description := func(d string) config.Variables {
		return config.Variables{"description": config.StringVariable(d)}
	}
	first := "acc-" + acctest.RandString(8)
	second := "acc-" + acctest.RandString(8)
	const token = "terrakube_team_token.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckDestroyed("terrakube_team_token", testAccTeamTokenGone),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: description(first),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(token, "id"),
					resource.TestCheckResourceAttr(token, "team_name", "TERRAKUBE_ADMIN"),
					resource.TestCheckResourceAttr(token, "description", first),
					resource.TestCheckResourceAttr(token, "hours", "1"),
					resource.TestCheckResourceAttrSet(token, "value"),
					testAccCheckTeamTokenWorks(token),
				),
			},
			{
				ConfigDirectory:         config.TestNameDirectory(),
				ConfigVariables:         description(first),
				ResourceName:            token,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value"},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: description(second),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(token, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(token, "description", second),
					testAccCheckTeamTokenWorks(token),
				),
			},
		},
	})
}
