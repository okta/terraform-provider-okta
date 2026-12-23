package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaMcpServersAuthorizationServers_read lists the authorization servers linked to
// the org's existing Atlassian MCP server, unfiltered and with filter = status eq "ACTIVE". A link
// has no id of its own (each item's id is its list position), so the linked server is matched on
// authorization_server.id.
func TestAccDataSourceOktaMcpServersAuthorizationServers_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaMcpServersAuthorizationServers, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string {
		return fmt.Sprintf("data.%s.%s", resources.OktaMcpServersAuthorizationServers, n)
	}

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("all"), "id", "okta_mcp_servers_authorization_servers_list"),
					resource.TestCheckResourceAttr(ds("all"), "mcp_server_id", "emsu6mjxY5YyMHF0zao5"),
					resource.TestCheckTypeSetElemNestedAttrs(ds("all"), "items.*", map[string]string{
						"authorization_server.id":     "ausu6ayw5WeizA26Vao5",
						"authorization_server.orn":    "orn:okta:idp:00otxk5i5T0Rk59Z3ao5:authorization_servers:ausu6ayw5WeizA26Vao5",
						"authorization_server.status": "ACTIVE",
					}),
					resource.TestCheckResourceAttrSet(ds("all"), "items.0.created"),
					resource.TestCheckResourceAttrSet(ds("all"), "items.0.authorization_server.issuer"),
					resource.TestCheckTypeSetElemNestedAttrs(ds("active"), "items.*", map[string]string{"authorization_server.id": "ausu6ayw5WeizA26Vao5"}),
				),
			},
		},
	})
}
