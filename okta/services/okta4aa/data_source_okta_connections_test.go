package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaConnections_read creates an AI agent and a connection from it to the
// org's existing MCP server (emsu6mjxY5YyMHF0zao5), then lists connections unfiltered and searched by
// actor, which must return only that connection.
func TestAccDataSourceOktaConnections_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaConnections, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string { return fmt.Sprintf("data.%s.%s", resources.OktaConnections, n) }

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("all"), "id", "okta_connections_list"),
					resource.TestCheckTypeSetElemAttrPair(ds("all"), "items.*.id", "okta_connection.test", "id"),
					resource.TestCheckResourceAttr(ds("by_actor"), "items.#", "1"),
					resource.TestCheckResourceAttrPair(ds("by_actor"), "items.0.id", "okta_connection.test", "id"),
					resource.TestCheckResourceAttrPair(ds("by_actor"), "items.0.actor.wlp_id", "okta_ai_agent.test", "id"),
					resource.TestCheckResourceAttr(ds("by_actor"), "items.0.authorization_server.orn", "orn:okta:idp:00otxk5i5T0Rk59Z3ao5:authorization_servers:ausu6ayw5WeizA26Vao5"),
					resource.TestCheckResourceAttrSet(ds("by_actor"), "items.0.orn"),
					resource.TestCheckResourceAttrSet(ds("by_actor"), "items.0.status"),
				),
			},
		},
	})
}
