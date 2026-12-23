package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaA2aServers_read lists the org's A2A servers unfiltered and with a search on
// the resource URL. The provider has no resource to register an A2A server, so the test reads the
// org's existing one (wlpu37lfb7LQOikYDao5), matched by value: the org holds other A2A servers.
func TestAccDataSourceOktaA2aServers_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaA2aServers, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	all := fmt.Sprintf("data.%s.all", resources.OktaA2aServers)
	search := fmt.Sprintf("data.%s.search", resources.OktaA2aServers)
	known := map[string]string{
		"id":            "wlpu37lfb7LQOikYDao5",
		"a2a_server_id": "wlpu37lfb7LQOikYDao5",
		"orn":           "orn:okta:directory:00otxk5i5T0Rk59Z3ao5:resource-servers:a2a:wlpu37lfb7LQOikYDao5",
		"resource_url":  "https://authenctiate.com/token",
	}

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(all, "id", "okta_a2a_servers_list"),
					resource.TestCheckTypeSetElemNestedAttrs(all, "items.*", known),
					resource.TestCheckResourceAttrSet(all, "items.0.created"),
					resource.TestCheckResourceAttrSet(all, "items.0.last_updated"),
					// search: resourceUrl eq <its URL> returns exactly that server.
					resource.TestCheckResourceAttr(search, "items.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(search, "items.*", known),
				),
			},
		},
	})
}
