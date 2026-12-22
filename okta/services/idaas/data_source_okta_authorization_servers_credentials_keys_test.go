package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaAuthorizationServersCredentialsKeys_read creates an authorization server,
// whose signing keys Okta generates, lists them, and cross-checks the first one against
// okta_auth_server_keys (GET by kid). Keys are matched by value: the server can hold an ACTIVE and
// a NEXT key, and items are not ordered by status. The cross-check is a second step, see
// datasource_crosscheck.tf.
func TestAccDataSourceOktaAuthorizationServersCredentialsKeys_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSAuthorizationServersCredentialsKeys, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	crossCheck := mgr.GetFixtures("datasource_crosscheck.tf", t)
	dataSourceName := fmt.Sprintf("data.%s.test", resources.OktaIDaaSAuthorizationServersCredentialsKeys)
	firstKey := fmt.Sprintf("data.%s.first", resources.OktaIDaaSAuthServerKeys)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "id", "okta_authorization_servers_credentials_keys_list"),
					resource.TestCheckResourceAttrPair(dataSourceName, "auth_server_id", resources.OktaIDaaSAuthServer+".test", "id"),
					// Okta signs with an RSA key; there is always one ACTIVE.
					resource.TestCheckTypeSetElemNestedAttrs(dataSourceName, "items.*", map[string]string{
						"status": "ACTIVE",
						"kty":    "RSA",
						"alg":    "RS256",
						"use":    "sig",
					}),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.kid"),
					// A key has no id of its own: the item id is its kid (id_field: Kid).
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.id", dataSourceName, "items.0.kid"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.n"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.e"),
				),
			},
			{
				Config: crossCheck,
				Check: resource.ComposeTestCheckFunc(
					// The list item and the single-key read describe the same key.
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.kid", firstKey, "kid"),
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.status", firstKey, "status"),
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.alg", firstKey, "alg"),
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.use", firstKey, "use"),
				),
			},
		},
	})
}
