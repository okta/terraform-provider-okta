package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaAPITokens_read lists the org's API tokens and cross-checks the first one
// against okta_api_token (GET by id). API tokens cannot be created through the API and are
// personal and rotated, so the test pins no specific token: the org always has at least the one
// the tests run with.
func TestAccDataSourceOktaAPITokens_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSAPITokens, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	dataSourceName := fmt.Sprintf("data.%s.test", resources.OktaIDaaSAPITokens)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "id", "okta_api_tokens_list"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.id"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.name"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.created"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.user_id"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.network.connection"),
					// The list item and the single-token read describe the same token.
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.id", "data.okta_api_token.first", "id"),
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.name", "data.okta_api_token.first", "name"),
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.user_id", "data.okta_api_token.first", "user_id"),
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.client_name", "data.okta_api_token.first", "client_name"),
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.network.connection", "data.okta_api_token.first", "network.connection"),
				),
			},
		},
	})
}
