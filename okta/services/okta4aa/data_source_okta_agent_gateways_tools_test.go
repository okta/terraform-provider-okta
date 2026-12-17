package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaAgentGatewaysTools_read lists the tools of a new agent gateway. A gateway's
// tools come from the MCP servers routed through it and no gateway in the test org has any, so
// the read of a gateway without tools is checked: an empty, known list.
func TestAccDataSourceOktaAgentGatewaysTools_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaAgentGatewaysTools, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string { return fmt.Sprintf("data.%s.%s", resources.OktaAgentGatewaysTools, n) }

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("test"), "id", "okta_agent_gateways_tools_list"),
					resource.TestCheckResourceAttrPair(ds("test"), "agent_gateway_id", "okta_agent_gateway.test", "id"),
					resource.TestCheckResourceAttr(ds("test"), "items.#", "0"),
				),
			},
		},
	})
}
