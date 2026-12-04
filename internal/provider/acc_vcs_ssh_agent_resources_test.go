package provider

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Configuration: testdata/TestAccVcsResource/main.tf. Terrakube never returns the client secret,
// so the import can't verify it.
func TestAccVcsResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(description, clientID string) config.Variables {
		return config.Variables{
			"name":        config.StringVariable(name),
			"description": config.StringVariable(description),
			"client_id":   config.StringVariable(clientID),
		}
	}
	const vcs = "terrakube_vcs.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_vcs", testAccGoneUnder("vcs")),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("first description", "first-client-id"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(vcs, "id"),
					resource.TestCheckResourceAttr(vcs, "name", "github"),
					resource.TestCheckResourceAttr(vcs, "description", "first description"),
					resource.TestCheckResourceAttr(vcs, "client_id", "first-client-id"),
					resource.TestCheckResourceAttr(vcs, "status", "PENDING"),
					resource.TestCheckResourceAttrSet(vcs, "connect_url"),
					testAccCheckSameAttrs("data.terrakube_vcs.test", vcs,
						"id", "organization_id", "name", "description", "client_id", "endpoint", "api_url", "status"),
				),
			},
			{
				ConfigDirectory:         config.TestNameDirectory(),
				ConfigVariables:         variables("first description", "first-client-id"),
				ResourceName:            vcs,
				ImportState:             true,
				ImportStateIdFunc:       testAccImportID(vcs, "organization_id"),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"client_secret"},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("second description", "second-client-id"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(vcs, "description", "second description"),
					resource.TestCheckResourceAttr(vcs, "client_id", "second-client-id"),
				),
			},
		},
	})
}

// testAccRSAPrivateKey returns a new PEM-encoded RSA private key, so no key is checked in.
func testAccRSAPrivateKey(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generating an RSA key: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
}

// Configuration: testdata/TestAccSshResource/main.tf. Terrakube never returns the private key, so
// the import can't verify it.
func TestAccSshResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	privateKey := testAccRSAPrivateKey(t)
	variables := func(description string) config.Variables {
		return config.Variables{
			"name":        config.StringVariable(name),
			"description": config.StringVariable(description),
			"private_key": config.StringVariable(privateKey),
		}
	}
	const ssh = "terrakube_ssh.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_ssh", testAccGoneUnder("ssh")),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("first description"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(ssh, "id"),
					resource.TestCheckResourceAttr(ssh, "name", "deploy-key"),
					resource.TestCheckResourceAttr(ssh, "description", "first description"),
					resource.TestCheckResourceAttr(ssh, "ssh_type", "rsa"),
					testAccCheckSameAttrs("data.terrakube_ssh.test", ssh, "id", "organization_id", "name", "description"),
				),
			},
			{
				ConfigDirectory:         config.TestNameDirectory(),
				ConfigVariables:         variables("first description"),
				ResourceName:            ssh,
				ImportState:             true,
				ImportStateIdFunc:       testAccImportID(ssh, "organization_id"),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"private_key"},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("second description"),
				Check:           resource.TestCheckResourceAttr(ssh, "description", "second description"),
			},
		},
	})
}

// Configuration: testdata/TestAccSelfHostedAgentResource/main.tf.
func TestAccSelfHostedAgentResource(t *testing.T) {
	name := "acc-" + acctest.RandString(8)
	variables := func(description, url string) config.Variables {
		return config.Variables{
			"name":        config.StringVariable(name),
			"description": config.StringVariable(description),
			"url":         config.StringVariable(url),
		}
	}
	const agent = "terrakube_self_hosted_agent.test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckDestroyed("terrakube_self_hosted_agent", testAccGoneUnder("agent")),
			testAccCheckDestroyed("terrakube_organization", testAccOrganizationGone),
		),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("first description", "http://agent-1.example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(agent, "id"),
					resource.TestCheckResourceAttr(agent, "name", "build-agent"),
					resource.TestCheckResourceAttr(agent, "url", "http://agent-1.example.com"),
					testAccCheckSameAttrs("data.terrakube_self_hosted_agent.test", agent, "id", "organization_id", "name", "description", "url"),
				),
			},
			{
				ConfigDirectory:   config.TestNameDirectory(),
				ConfigVariables:   variables("first description", "http://agent-1.example.com"),
				ResourceName:      agent,
				ImportState:       true,
				ImportStateIdFunc: testAccImportID(agent, "organization_id"),
				ImportStateVerify: true,
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: variables("second description", "http://agent-2.example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(agent, "description", "second description"),
					resource.TestCheckResourceAttr(agent, "url", "http://agent-2.example.com"),
				),
			},
		},
	})
}
