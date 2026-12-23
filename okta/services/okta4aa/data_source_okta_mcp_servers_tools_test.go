package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaMcpServersTools_read lists the tools of the org's existing Atlassian MCP
// server for both credential types (search is required). No MCP server in the test org has
// discovered tools (tools come from a discovery, which needs working credentials for a real MCP
// server), so the read of a server without any is checked: an empty, known list.
func TestAccDataSourceOktaMcpServersTools_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaMcpServersTools, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string { return fmt.Sprintf("data.%s.%s", resources.OktaMcpServersTools, n) }

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("identity_assertion"), "id", "okta_mcp_servers_tools_list"),
					resource.TestCheckResourceAttr(ds("identity_assertion"), "mcp_server_id", "emsu6mjxY5YyMHF0zao5"),
					resource.TestCheckResourceAttr(ds("identity_assertion"), "items.#", "0"),
					resource.TestCheckResourceAttr(ds("brokered_consent"), "search", "credential.authType eq \"BROKERED_CONSENT\""),
					resource.TestCheckResourceAttr(ds("brokered_consent"), "items.#", "0"),
				),
			},
		},
	})
}
