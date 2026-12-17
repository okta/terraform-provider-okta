package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaClientAuthSettings_read creates a client authentication setting, then lists
// settings unfiltered and searched by resource ORN and purpose, and checks that the created
// setting is in both and that every searched item matches the search.
func TestAccDataSourceOktaClientAuthSettings_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaClientAuthSettings, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string { return fmt.Sprintf("data.%s.%s", resources.OktaClientAuthSettings, n) }

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("all"), "id", "okta_client_auth_settings_list"),
					resource.TestCheckTypeSetElemAttrPair(ds("all"), "items.*.id", "okta_client_auth_setting.test", "id"),
					resource.TestCheckTypeSetElemAttrPair(ds("by_resource"), "items.*.id", "okta_client_auth_setting.test", "id"),
					resource.TestCheckTypeSetElemNestedAttrs(ds("by_resource"), "items.*", map[string]string{
						"name":                     "testAcc-cas-list-" + mgr.SeedStr(),
						"protocol":                 "OAUTH2",
						"authorization_server_orn": "orn:okta:directory:00otxk5i5T0Rk59Z3ao5:external-authorization-servers:easu6mjzHxpNlehMAao5",
					}),
					checkEveryListItem(ds("by_resource"), "resource_orn", "orn:okta:directory:00otxk5i5T0Rk59Z3ao5:resource-servers:mcp:emsu6mjxY5YyMHF0zao5"),
				),
			},
		},
	})
}
