package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaAgentGateways_read creates an agent gateway, then lists agent gateways
// unfiltered, which must contain it, and filtered on its display name, which must return only it.
// The created gateway is matched by value: the org holds other agent gateways.
func TestAccDataSourceOktaAgentGateways_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaAgentGateways, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	all := fmt.Sprintf("data.%s.all", resources.OktaAgentGateways)
	byName := fmt.Sprintf("data.%s.by_name", resources.OktaAgentGateways)
	gateway := "okta_agent_gateway.test"
	created := map[string]string{
		"profile.display_name": "testAcc-agent-gateway-" + mgr.SeedStr(),
		"profile.description":  "Terraform acceptance test agent gateway",
	}

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(all, "id", "okta_agent_gateways_list"),
					resource.TestCheckTypeSetElemAttrPair(all, "items.*.id", gateway, "id"),
					resource.TestCheckTypeSetElemNestedAttrs(all, "items.*", created),
					resource.TestCheckResourceAttrSet(all, "items.0.orn"),
					resource.TestCheckResourceAttrSet(all, "items.0.status"),
					resource.TestCheckResourceAttrSet(all, "items.0.created"),
					// filter on the display name returns exactly the created gateway.
					resource.TestCheckResourceAttr(byName, "items.#", "1"),
					resource.TestCheckResourceAttrPair(byName, "items.0.id", gateway, "id"),
					resource.TestCheckResourceAttrPair(byName, "items.0.orn", gateway, "orn"),
					resource.TestCheckResourceAttr(byName, "items.0.profile.display_name", "testAcc-agent-gateway-"+mgr.SeedStr()),
				),
			},
		},
	})
}
