package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaPushProviders_read creates an FCM push provider, then lists push providers
// twice: unfiltered, which must contain it, and with type = "FCM", which must contain it and only
// FCM providers. List items are polymorphic (APNSPushProvider / FCMPushProvider), so this also
// checks that item fields are read through the concrete variant. There is no APNS provider: Okta
// parses the APNS token signing key, which would need a real Apple key in the fixture.
func TestAccDataSourceOktaPushProviders_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSPushProviders, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	all := fmt.Sprintf("data.%s.all", resources.OktaIDaaSPushProviders)
	fcm := fmt.Sprintf("data.%s.fcm", resources.OktaIDaaSPushProviders)
	fcmProvider := resources.OktaIDaaSPushProvider + ".fcm"

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(all, "id", "okta_push_providers_list"),
					// Unfiltered: the provider, with its fields read from the concrete type.
					resource.TestCheckTypeSetElemAttrPair(all, "items.*.id", fcmProvider, "id"),
					resource.TestCheckTypeSetElemNestedAttrs(all, "items.*", map[string]string{
						"name":          "testAcc_" + mgr.SeedStr() + "_fcm",
						"provider_type": "FCM",
					}),
					resource.TestCheckResourceAttrSet(all, "items.0.last_updated_date"),
					// Filtered: the FCM provider is there, and nothing but FCM providers.
					resource.TestCheckResourceAttr(fcm, "type", "FCM"),
					resource.TestCheckTypeSetElemAttrPair(fcm, "items.*.id", fcmProvider, "id"),
					checkPushProvidersAllOfType(fcm, "FCM"),
				),
			},
		},
	})
}

// checkPushProvidersAllOfType checks that every item of a push provider list has the given type,
// i.e. that the type filter was applied by the API rather than ignored.
func checkPushProvidersAllOfType(name, providerType string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("%s not found in state", name)
		}
		var n int
		if _, err := fmt.Sscanf(rs.Primary.Attributes["items.#"], "%d", &n); err != nil {
			return fmt.Errorf("%s: items.# = %q", name, rs.Primary.Attributes["items.#"])
		}
		if n == 0 {
			return fmt.Errorf("%s: no items", name)
		}
		for i := 0; i < n; i++ {
			if got := rs.Primary.Attributes[fmt.Sprintf("items.%d.provider_type", i)]; got != providerType {
				return fmt.Errorf("%s: items.%d.provider_type = %q, want %q", name, i, got, providerType)
			}
		}
		return nil
	}
}
