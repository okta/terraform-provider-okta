package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaApiServersAuthorizationServers_read creates an API server, links an
// external authorization server to it, and lists the links unfiltered and with filter =
// status eq "ACTIVE". A link has no id of its own (each item's id is its list position), so the
// linked server is matched on authorization_server.orn.
func TestAccDataSourceOktaApiServersAuthorizationServers_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaApiServersAuthorizationServers, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string {
		return fmt.Sprintf("data.%s.%s", resources.OktaApiServersAuthorizationServers, n)
	}

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("all"), "id", "okta_api_servers_authorization_servers_list"),
					resource.TestCheckResourceAttrPair(ds("all"), "api_server_id", "okta_api_server.test", "id"),
					resource.TestCheckResourceAttr(ds("all"), "items.#", "1"),
					resource.TestCheckResourceAttr(ds("all"), "items.0.authorization_server.orn", "orn:okta:directory:00otxk5i5T0Rk59Z3ao5:external-authorization-servers:easu7ekmjWxppv5PFao5"),
					resource.TestCheckResourceAttrSet(ds("all"), "items.0.authorization_server.id"),
					resource.TestCheckResourceAttrSet(ds("all"), "items.0.created"),
					resource.TestCheckTypeSetElemNestedAttrs(ds("active"), "items.*", map[string]string{
						"authorization_server.orn": "orn:okta:directory:00otxk5i5T0Rk59Z3ao5:external-authorization-servers:easu7ekmjWxppv5PFao5",
					}),
				),
			},
		},
	})
}
