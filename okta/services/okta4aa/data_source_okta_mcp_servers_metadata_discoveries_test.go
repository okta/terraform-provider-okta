package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaMcpServersMetadataDiscoveries_read lists the metadata discovery records of the
// org's existing Atlassian MCP server, unfiltered and searched by credential type. No MCP server in
// the test org has discovery records (a discovery needs working credentials for a real MCP
// server), so the read of a server without any is checked: an empty, known list.
func TestAccDataSourceOktaMcpServersMetadataDiscoveries_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaMcpServersMetadataDiscoveries, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string {
		return fmt.Sprintf("data.%s.%s", resources.OktaMcpServersMetadataDiscoveries, n)
	}

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("all"), "id", "okta_mcp_servers_metadata_discoveries_list"),
					resource.TestCheckResourceAttr(ds("all"), "mcp_server_id", "emsu6mjxY5YyMHF0zao5"),
					resource.TestCheckResourceAttr(ds("all"), "items.#", "0"),
					resource.TestCheckResourceAttr(ds("identity_assertion"), "search", "credential.authType eq \"IDENTITY_ASSERTION\""),
					resource.TestCheckResourceAttr(ds("identity_assertion"), "items.#", "0"),
				),
			},
		},
	})
}
