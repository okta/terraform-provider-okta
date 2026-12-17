package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaAuthorizationServersPoliciesRules_read creates an authorization server, a
// policy and a rule, lists the policy's rules and checks that the created rule is among them,
// including its nested conditions (an object attribute of each item).
func TestAccDataSourceOktaAuthorizationServersPoliciesRules_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSAuthorizationServersPoliciesRules, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	dataSourceName := fmt.Sprintf("data.%s.test", resources.OktaIDaaSAuthorizationServersPoliciesRules)
	ruleName := resources.OktaIDaaSAuthServerPolicyRule + ".test"

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "id", "okta_authorization_servers_policies_rules_list"),
					resource.TestCheckTypeSetElemAttrPair(dataSourceName, "items.*.id", ruleName, "id"),
					resource.TestCheckTypeSetElemNestedAttrs(dataSourceName, "items.*", map[string]string{
						"name":                               "test",
						"status":                             "ACTIVE",
						"priority":                           "1",
						"type":                               "RESOURCE_ACCESS",
						"system":                             "false",
						"conditions.grant_types.include.#":   "1",
						"conditions.grant_types.include.0":   "implicit",
						"conditions.people.groups.include.#": "1",
					}),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.created"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.last_updated"),
				),
			},
		},
	})
}
