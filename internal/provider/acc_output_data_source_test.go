package provider

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// testAccOutputsRawState and testAccOutputsJSONState are a state with one plain and one sensitive
// output, as terraform writes it and as terraform show -json prints it.
const (
	testAccOutputsRawState = `{"version":4,"terraform_version":"1.12.5","serial":1,"lineage":"acc-output","outputs":{` +
		`"vpc_id":{"value":"vpc-123","type":"string"},` +
		`"db_password":{"value":"s3cret","type":"string","sensitive":true}},"resources":[]}`
	testAccOutputsJSONState = `{"format_version":"1.0","terraform_version":"1.12.5","values":{"outputs":{` +
		`"vpc_id":{"sensitive":false,"value":"vpc-123","type":"string"},` +
		`"db_password":{"sensitive":true,"value":"s3cret","type":"string"}},"root_module":{}}}`
)

// testAccUploadState uploads a state version to the workspace in the state, as terraform does at
// the end of a CLI run. Terrakube records it as the workspace's latest run.
func testAccUploadState(workspace string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[workspace]
		if !ok {
			return fmt.Errorf("%s not found in state", workspace)
		}
		body, err := json.Marshal(map[string]any{"data": map[string]any{
			"type": "state-versions",
			"attributes": map[string]any{
				"serial":     1,
				"lineage":    "acc-output",
				"state":      base64.StdEncoding.EncodeToString([]byte(testAccOutputsRawState)),
				"json-state": base64.StdEncoding.EncodeToString([]byte(testAccOutputsJSONState)),
			},
		}})
		if err != nil {
			return err
		}
		status, response, err := testAccAPIPost("/remote/tfe/v2/workspaces/"+rs.Primary.ID+"/state-versions", body)
		if err != nil {
			return err
		}
		if status != http.StatusCreated && status != http.StatusOK {
			return fmt.Errorf("uploading a state version: status %d: %s", status, response)
		}
		return nil
	}
}

// Configuration: testdata/TestAccOutputDataSource/main.tf. The first step creates the workspace
// and uploads a state version with two outputs; the second reads them.
func TestAccOutputDataSource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(read bool) config.Variables {
		return config.Variables{"name": config.StringVariable(name), "read": config.BoolVariable(read)}
	}
	const output = "data.terrakube_output.test[0]"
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
				ConfigVariables: variables(false),
				Check:           testAccUploadState("terrakube_workspace_cli.test"),
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables(true),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(output, tfjsonpath.New("values"), knownvalue.ObjectExact(map[string]knownvalue.Check{
						"vpc_id":      knownvalue.StringExact("vpc-123"),
						"db_password": knownvalue.StringExact("s3cret"),
					})),
					statecheck.ExpectKnownValue(output, tfjsonpath.New("nonsensitive_values"), knownvalue.ObjectExact(map[string]knownvalue.Check{
						"vpc_id": knownvalue.StringExact("vpc-123"),
					})),
				},
			},
		},
	})
}
