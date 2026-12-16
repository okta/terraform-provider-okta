package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

// TestAccDataSourceOktaCaptchas_read creates a CAPTCHA and checks that the list contains it. It
// matches the created instance by value rather than by position: items are sorted by id, and the
// org may already hold other CAPTCHA instances, so items.0 is not necessarily the one created here.
func TestAccDataSourceOktaCaptchas_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaIDaaSCaptchas, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	dataSourceName := fmt.Sprintf("data.%s.test", resources.OktaIDaaSCaptchas)

	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactoriesForTestAcc(t),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "id", "okta_captchas_list"),
					resource.TestCheckTypeSetElemNestedAttrs(dataSourceName, "items.*", map[string]string{
						"name":     "testAcc_" + mgr.SeedStr(),
						"type":     "HCAPTCHA",
						"site_key": "random_key",
					}),
					resource.TestCheckTypeSetElemAttrPair(dataSourceName, "items.*.id", resources.OktaIDaaSCaptcha+".test", "id"),
				),
			},
		},
	})
}
