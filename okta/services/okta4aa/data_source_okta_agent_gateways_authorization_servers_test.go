package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaAgentGatewaysAuthorizationServers_read lists the authorization servers
// linked to the org's existing "Production MCP Servers" agent gateway, unfiltered and with
// filter = status eq "ACTIVE". The provider has no resource to link an authorization server to an
// agent gateway, so the test reads the existing link (the one okta_agent_gateways_authorization_server
// reads). Items are matched on authorization_server.id: a link has no id of its own, so each
// item's id is its list position.
func TestAccDataSourceOktaAgentGatewaysAuthorizationServers_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaAgentGatewaysAuthorizationServers, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	all := fmt.Sprintf("data.%s.all", resources.OktaAgentGatewaysAuthorizationServers)
	active := fmt.Sprintf("data.%s.active", resources.OktaAgentGatewaysAuthorizationServers)
	linked := map[string]string{
		"authorization_server.id":     "ausv9w2engBehiZ9tao5",
		"authorization_server.status": "ACTIVE",
	}

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(all, "id", "okta_agent_gateways_authorization_servers_list"),
					resource.TestCheckResourceAttr(all, "agent_gateway_id", "wlpv9w2b57iZgZrnMao5"),
					resource.TestCheckTypeSetElemNestedAttrs(all, "items.*", linked),
					resource.TestCheckResourceAttrSet(all, "items.0.created"),
					resource.TestCheckResourceAttrSet(all, "items.0.authorization_server.issuer"),
					resource.TestCheckResourceAttrSet(all, "items.0.authorization_server.orn"),
					resource.TestCheckTypeSetElemNestedAttrs(active, "items.*", linked),
				),
			},
		},
	})
}
