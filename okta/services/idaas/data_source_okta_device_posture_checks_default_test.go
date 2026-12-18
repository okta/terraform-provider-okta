package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaDevicePostureChecksDefault_read lists the default device posture checks.
// They are provided by Okta on every org and cannot be created or changed, so the test checks for
// one of them (the Android OS version check) by value.
func TestAccDataSourceOktaDevicePostureChecksDefault_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSDevicePostureChecksDefault, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	dataSourceName := fmt.Sprintf("data.%s.test", resources.OktaIDaaSDevicePostureChecksDefault)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "id", "okta_device_posture_checks_default_list"),
					// Every default check is identified by its variable name (the API returns no id).
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.id", dataSourceName, "items.0.variable_name"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.name"),
					resource.TestCheckResourceAttrSet(dataSourceName, "items.0.platform"),
					// A built-in check Okta provides on every org.
					resource.TestCheckTypeSetElemNestedAttrs(dataSourceName, "items.*", map[string]string{
						"id":            "ANDROID.Okta:DeviceAssurance.OsVersion",
						"variable_name": "ANDROID.Okta:DeviceAssurance.OsVersion",
						"platform":      "ANDROID",
						"type":          "BUILTIN",
						"mapping_type":  "CHECKBOX",
						"remediation_settings.message.default_i18n_key": "device_assurance.remediation.android.upgrade_os_version.default.remediation",
					}),
				),
			},
		},
	})
}
