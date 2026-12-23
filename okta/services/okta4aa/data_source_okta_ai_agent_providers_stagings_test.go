package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaAiAgentProvidersStagings_read lists the staged agents of the org's
// existing AI agent provider, unfiltered and with type = "NEW".
func TestAccDataSourceOktaAiAgentProvidersStagings_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaAiAgentProvidersStagings, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string { return fmt.Sprintf("data.%s.%s", resources.OktaAiAgentProvidersStagings, n) }

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("all"), "id", "okta_ai_agent_providers_stagings_list"),
					resource.TestCheckResourceAttr(ds("all"), "provider_id", "aipued6hgSvnXYSVPao5"),
					resource.TestCheckTypeSetElemNestedAttrs(ds("all"), "items.*", map[string]string{"id": "aicufjl5wp7W2cZl5ao5", "type": "NEW"}),
					resource.TestCheckResourceAttrSet(ds("all"), "items.0.incoming_agent.profile.name"),
					resource.TestCheckTypeSetElemNestedAttrs(ds("new"), "items.*", map[string]string{"id": "aicufjl5wp7W2cZl5ao5"}),
					checkEveryListItem(ds("new"), "type", "NEW"),
				),
			},
		},
	})
}
