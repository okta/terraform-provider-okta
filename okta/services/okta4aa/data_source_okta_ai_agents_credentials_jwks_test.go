package okta4aa_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaAiAgentsCredentialsJwks_read creates an AI agent with one RSA and one EC
// key and lists its keys. Items are polymorphic (one SDK type per key type), so this also checks
// that each key's fields are read through its concrete type.
func TestAccDataSourceOktaAiAgentsCredentialsJwks_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaAiAgentsCredentialsJwks, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	ds := func(n string) string { return fmt.Sprintf("data.%s.%s", resources.OktaAiAgentsCredentialsJwks, n) }

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds("test"), "id", "okta_ai_agents_credentials_jwks_list"),
					resource.TestCheckResourceAttrPair(ds("test"), "agent_id", "okta_ai_agent.test", "id"),
					resource.TestCheckResourceAttr(ds("test"), "items.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(ds("test"), "items.*.id", "okta_ai_agents_credentials_jwk_rsa.test", "id"),
					resource.TestCheckTypeSetElemAttrPair(ds("test"), "items.*.id", "okta_ai_agents_credentials_jwk_ec.test", "id"),
					resource.TestCheckTypeSetElemNestedAttrs(ds("test"), "items.*", map[string]string{
						"kid": "testacc-rsa-" + mgr.SeedStr(), "kty": "RSA", "alg": "RS256", "use": "sig", "status": "ACTIVE", "e": "AQAB",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(ds("test"), "items.*", map[string]string{
						"kid": "testacc-ec-" + mgr.SeedStr(), "kty": "EC", "alg": "ES256", "crv": "P-256", "use": "sig", "status": "ACTIVE",
						"x": "WKn-ZIGevcwGIyyrzFoZNBdaq9_TsqzGl96oc0CWuis", "y": "y77t-RvAHRKTsSGdIYUfweuOvwrvDD-Q3Hv5J0fSKQE",
					}),
				),
			},
			{
				// Okta won't deactivate an agent's last active key, so the keys can't all be destroyed:
				// forget them (removed, destroy = false); the post-test destroy deletes the agent, which
				// removes them.
				Config: mgr.GetFixtures("datasource_removed.tf", t),
			},
		},
	})
}
