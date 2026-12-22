package idaas_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

func TestAccDataSourceOktaAgentPoolUpdate_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSAgentPoolUpdate, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.okta_agent_pool_update.example", "id"),
					resource.TestCheckResourceAttrSet("data.okta_agent_pool_update.example", "pool_id"),
					resource.TestCheckResourceAttr("data.okta_agent_pool_update.example", "name", acctest.BuildResourceName(mgr.Seed)),
					resource.TestCheckResourceAttr("data.okta_agent_pool_update.example", "agent_type", "AD"),
					resource.TestCheckResourceAttr("data.okta_agent_pool_update.example", "enabled", "false"),
					resource.TestCheckResourceAttr("data.okta_agent_pool_update.example", "notify_admin", "true"),
					resource.TestCheckResourceAttr("data.okta_agent_pool_update.example", "status", "Scheduled"),
					resource.TestCheckTypeSetElemNestedAttrs(
						"data.okta_agent_pool_update.example",
						"agents.*",
						map[string]string{
							// operational_status reflects the live agent's health (e.g. DISRUPTED when the
							// agent host is offline), which the test doesn't control, so don't assert on it.
							"id":   "a53sm2us5z5Vyg5nb1d7",
							"type": "AD",
						},
					),
				),
			},
		},
	})
}
