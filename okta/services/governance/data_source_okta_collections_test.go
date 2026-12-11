package governance_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

func TestAccDataSourceOktaCollections_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaGovernanceCollections, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	all := fmt.Sprintf("data.%s.test", resources.OktaGovernanceCollections)
	byID := fmt.Sprintf("data.%s.by_id", resources.OktaGovernanceCollections)
	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactoriesForTestAcc(t),
		CheckDestroy:             testAccCheckCollectionDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(all, "id", "okta_collections"),
					resource.TestCheckResourceAttr(all, "collections.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(all, "collections.*", map[string]string{
						"name":        fmt.Sprintf("testAcc-ds-collections-a-%d", mgr.Seed),
						"description": "First collection read by the collections data source test",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(all, "collections.*", map[string]string{
						"name": fmt.Sprintf("testAcc-ds-collections-b-%d", mgr.Seed),
					}),
					resource.TestCheckResourceAttrSet(all, "collections.0.id"),
					resource.TestCheckResourceAttrSet(all, "collections.0.orn"),
					resource.TestCheckResourceAttrSet(all, "collections.0.created"),
					resource.TestCheckResourceAttrSet(all, "collections.0.created_by"),
					resource.TestCheckResourceAttrSet(all, "collections.0.last_updated"),
					resource.TestCheckResourceAttr(all, "collections.0.counts.resource_count", "0"),
					resource.TestCheckResourceAttr(all, "collections.0.counts.principal_assignment_count", "0"),

					resource.TestCheckResourceAttr(byID, "collections.#", "1"),
					resource.TestCheckResourceAttrPair(byID, "collections.0.id", "okta_collection.first", "id"),
					resource.TestCheckResourceAttrPair(byID, "collections.0.name", "okta_collection.first", "name"),
					resource.TestCheckNoResourceAttr(byID, "collections.0.counts.resource_count"),
				),
			},
		},
	})
}
