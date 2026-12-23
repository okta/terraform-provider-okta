package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaMcpServers_read registers an MCP server, then lists MCP servers unfiltered
// and searched by metadata.displayName, which must return only it. The server is matched by
// value: the org holds other MCP servers.
func TestAccDataSourceOktaMcpServers_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaMcpServers, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string { return fmt.Sprintf("data.%s.%s", resources.OktaMcpServers, n) }

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("all"), "id", "okta_mcp_servers_list"),
					resource.TestCheckTypeSetElemAttrPair(ds("all"), "items.*.id", "okta_mcp_server.test", "id"),
					resource.TestCheckResourceAttr(ds("by_name"), "items.#", "1"),
					resource.TestCheckResourceAttrPair(ds("by_name"), "items.0.id", "okta_mcp_server.test", "id"),
					resource.TestCheckResourceAttrPair(ds("by_name"), "items.0.orn", "okta_mcp_server.test", "orn"),
					resource.TestCheckResourceAttr(ds("by_name"), "items.0.resource_url", "https://workspacemcp.googleapis.com/mcp/v1"),
					resource.TestCheckResourceAttr(ds("by_name"), "items.0.metadata.display_name", "testAcc-mcp-servers-"+mgr.SeedStr()),
					resource.TestCheckResourceAttr(ds("by_name"), "items.0.metadata.description", "Terraform acceptance test MCP server for okta_mcp_servers"),
					resource.TestCheckResourceAttrSet(ds("by_name"), "items.0.status"),
					resource.TestCheckResourceAttrSet(ds("by_name"), "items.0.created"),
				),
			},
		},
	})
}
