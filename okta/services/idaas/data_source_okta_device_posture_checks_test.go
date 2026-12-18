package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaDevicePostureChecks_read creates a custom device posture check, lists the
// org's checks and checks that the created one is among them, including its nested remediation
// settings (an object attribute of each item).
func TestAccDataSourceOktaDevicePostureChecks_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSDevicePostureChecks, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	dataSourceName := fmt.Sprintf("data.%s.test", resources.OktaIDaaSDevicePostureChecks)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "id", "okta_device_posture_checks_list"),
					resource.TestCheckTypeSetElemAttrPair(dataSourceName, "items.*.id", "okta_device_posture_check.test", "id"),
					resource.TestCheckTypeSetElemNestedAttrs(dataSourceName, "items.*", map[string]string{
						"name":                                 "testAcc_" + mgr.SeedStr(),
						"description":                          "Query macOS devices to check if firewall is enabled",
						"variable_name":                        "testvar",
						"platform":                             "MACOS",
						"type":                                 "CUSTOM",
						"mapping_type":                         "CHECKBOX",
						"remediation_settings.link.custom_url": "https://example.myremediationurl.com/docs",
						"remediation_settings.message.custom_text": "It is our company policy that all devices must have a firewall enabled.",
					}),
				),
			},
		},
	})
}
