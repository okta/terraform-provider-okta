package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaA2aServersAuthorizationServers_read links an authorization server to the
// org's existing A2A server, then lists the A2A server's authorization servers unfiltered and with
// filter = status eq "ACTIVE", and checks that the linked server is in both. Items are matched on
// authorization_server.id: a link has no id of its own, so each item's id is its list position.
func TestAccDataSourceOktaA2aServersAuthorizationServers_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaA2aServersAuthorizationServers, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	all := fmt.Sprintf("data.%s.all", resources.OktaA2aServersAuthorizationServers)
	active := fmt.Sprintf("data.%s.active", resources.OktaA2aServersAuthorizationServers)
	linked := map[string]string{
		"authorization_server.id":     "ausu6ayw5WeizA26Vao5",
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
					resource.TestCheckResourceAttr(all, "id", "okta_a2a_servers_authorization_servers_list"),
					resource.TestCheckResourceAttr(all, "a2a_server_id", "wlpu37lfb7LQOikYDao5"),
					resource.TestCheckTypeSetElemNestedAttrs(all, "items.*", linked),
					resource.TestCheckResourceAttrSet(all, "items.0.created"),
					resource.TestCheckResourceAttrSet(all, "items.0.authorization_server.issuer"),
					resource.TestCheckTypeSetElemNestedAttrs(active, "items.*", linked),
				),
			},
		},
	})
}
