package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaAiAgentProviders_read lists AI agent providers unfiltered and searched by
// id. It reads the org's existing provider: an org has one provider per source app, so the test
// cannot create its own.
func TestAccDataSourceOktaAiAgentProviders_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaAiAgentProviders, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string { return fmt.Sprintf("data.%s.%s", resources.OktaAiAgentProviders, n) }

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("all"), "id", "okta_ai_agent_providers_list"),
					resource.TestCheckTypeSetElemNestedAttrs(ds("all"), "items.*", map[string]string{"id": "aipued6hgSvnXYSVPao5"}),
					resource.TestCheckResourceAttr(ds("by_id"), "items.#", "1"),
					resource.TestCheckResourceAttr(ds("by_id"), "items.0.id", "aipued6hgSvnXYSVPao5"),
					resource.TestCheckResourceAttrSet(ds("by_id"), "items.0.source_orn"),
					resource.TestCheckResourceAttrSet(ds("by_id"), "items.0.source_type"),
					resource.TestCheckResourceAttrSet(ds("by_id"), "items.0.status"),
				),
			},
		},
	})
}
