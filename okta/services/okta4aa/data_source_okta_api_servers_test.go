package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaApiServers_read creates an API server, then lists API servers unfiltered
// and searched by metadata.displayName, which must return only it.
func TestAccDataSourceOktaApiServers_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaApiServers, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string { return fmt.Sprintf("data.%s.%s", resources.OktaApiServers, n) }

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("all"), "id", "okta_api_servers_list"),
					resource.TestCheckTypeSetElemAttrPair(ds("all"), "items.*.id", "okta_api_server.test", "id"),
					resource.TestCheckResourceAttr(ds("by_name"), "items.#", "1"),
					resource.TestCheckResourceAttrPair(ds("by_name"), "items.0.id", "okta_api_server.test", "id"),
					resource.TestCheckResourceAttrPair(ds("by_name"), "items.0.orn", "okta_api_server.test", "orn"),
					resource.TestCheckResourceAttr(ds("by_name"), "items.0.resource_url", "https://testacc-api-servers-"+mgr.SeedStr()+".example.com"),
					resource.TestCheckResourceAttr(ds("by_name"), "items.0.metadata.display_name", "testAcc-api-servers-"+mgr.SeedStr()),
					resource.TestCheckResourceAttr(ds("by_name"), "items.0.metadata.scopes_supported.0", "read:items"),
					resource.TestCheckResourceAttrSet(ds("by_name"), "items.0.status"),
				),
			},
		},
	})
}
