package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaPolicyDeviceAssurances_read creates an Android device assurance policy,
// lists the org's device assurance policies (of every platform) and checks that the created one is
// among them. List items are polymorphic — one SDK type per platform — so this also checks that
// item fields are read through the concrete variant (they were null before that read existed).
func TestAccDataSourceOktaPolicyDeviceAssurances_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSPolicyDeviceAssurances, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	dataSourceName := fmt.Sprintf("data.%s.test", resources.OktaIDaaSPolicyDeviceAssurances)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "id", "okta_policy_device_assurances_list"),
					resource.TestCheckTypeSetElemAttrPair(dataSourceName, "items.*.id", "okta_policy_device_assurance_android.test", "id"),
					resource.TestCheckTypeSetElemNestedAttrs(dataSourceName, "items.*", map[string]string{
						"name":                     "testAcc_" + mgr.SeedStr(),
						"platform":                 "ANDROID",
						"display_remediation_mode": "SHOW",
						"secure_hardware_present":  "true",
					}),
				),
			},
		},
	})
}
