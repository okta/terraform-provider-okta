package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaDelegationLinks_read creates a delegation link, then lists delegation links
// filtered by target resource and by source client (the filter is required). Every filtered
// item must match the filter.
func TestAccDataSourceOktaDelegationLinks_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaDelegationLinks, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string { return fmt.Sprintf("data.%s.%s", resources.OktaDelegationLinks, n) }

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("to_resource"), "id", "okta_delegation_links_list"),
					resource.TestCheckTypeSetElemAttrPair(ds("to_resource"), "items.*.id", "okta_delegation_link.test", "id"),
					checkEveryListItem(ds("to_resource"), "to.resource_orn", "orn:okta:directory:00otxk5i5T0Rk59Z3ao5:workload-principals:mcp:wlputxd97zgaV8w5Rao5"),
					resource.TestCheckTypeSetElemAttrPair(ds("from_client"), "items.*.id", "okta_delegation_link.test", "id"),
				),
			},
		},
	})
}
