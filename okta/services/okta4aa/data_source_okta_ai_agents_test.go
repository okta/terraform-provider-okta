package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaAiAgents_read creates an AI agent, then lists AI agents unfiltered and
// searched by id and by profile.name. The agent is matched by value: the org holds other agents.
func TestAccDataSourceOktaAiAgents_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaAiAgents, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string { return fmt.Sprintf("data.%s.%s", resources.OktaAiAgents, n) }

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("all"), "id", "okta_ai_agents_list"),
					resource.TestCheckTypeSetElemAttrPair(ds("all"), "items.*.id", "okta_ai_agent.test", "id"),
					resource.TestCheckResourceAttr(ds("by_id"), "items.#", "1"),
					resource.TestCheckResourceAttrPair(ds("by_id"), "items.0.id", "okta_ai_agent.test", "id"),
					resource.TestCheckResourceAttr(ds("by_id"), "items.0.profile.name", "testAcc-agents-"+mgr.SeedStr()),
					resource.TestCheckResourceAttr(ds("by_id"), "items.0.profile.description", "Terraform acceptance test agent for okta_ai_agents"),
					resource.TestCheckResourceAttrSet(ds("by_id"), "items.0.status"),
					resource.TestCheckResourceAttrSet(ds("by_id"), "items.0.created"),
					resource.TestCheckResourceAttr(ds("by_name"), "items.#", "1"),
					resource.TestCheckResourceAttrPair(ds("by_name"), "items.0.id", "okta_ai_agent.test", "id"),
				),
			},
		},
	})
}
