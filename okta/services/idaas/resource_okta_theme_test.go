// Copyright 2025 - Present Okta, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package idaas_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/okta/terraform-provider-okta/okta/acctest"
)

func TestAccTheme_basic(t *testing.T) {
	mgr := newFixtureManager("resources", "okta_theme", t.Name())
	config := mgr.GetFixtures("basic.tf", t)
	updated := mgr.GetFixtures("updated.tf", t)
	resourceName := fmt.Sprintf("%s.test", "okta_theme")
	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactoriesForTestAcc(t),
		// Destroy is a no-op on the API (themes have no delete endpoint); the theme goes away
		// with the okta_brand created by the fixture.
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, "brand_id", "okta_brand.test", "id"),
					resource.TestCheckResourceAttrSet(resourceName, "theme_id"),
					testAccCheckThemeID(resourceName),
					resource.TestCheckResourceAttr(resourceName, "primary_color_hex", "#1662dd"),
					resource.TestCheckResourceAttr(resourceName, "primary_color_contrast_hex", "#ffffff"),
					resource.TestCheckResourceAttr(resourceName, "secondary_color_hex", "#ebebed"),
					resource.TestCheckResourceAttr(resourceName, "secondary_color_contrast_hex", "#000000"),
					resource.TestCheckResourceAttr(resourceName, "sign_in_page_touch_point_variant", "OKTA_DEFAULT"),
					resource.TestCheckResourceAttr(resourceName, "end_user_dashboard_touch_point_variant", "OKTA_DEFAULT"),
					resource.TestCheckResourceAttr(resourceName, "error_page_touch_point_variant", "OKTA_DEFAULT"),
					resource.TestCheckResourceAttr(resourceName, "email_template_touch_point_variant", "OKTA_DEFAULT"),
					resource.TestCheckResourceAttr(resourceName, "loading_page_touch_point_variant", "OKTA_DEFAULT"),
					resource.TestCheckResourceAttrSet(resourceName, "logo"),
					resource.TestCheckResourceAttrSet(resourceName, "favicon"),
				),
			},
			{
				// R5: re-plan after apply must be empty (idempotency / no perpetual diff).
				Config:   config,
				PlanOnly: true,
			},
			{
				// Update path: colors and variants change in place (brand_id/theme_id unchanged,
				// so no replace). The id must stay "<brand_id>/<theme_id>" after the PUT.
				Config: updated,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThemeID(resourceName),
					resource.TestCheckResourceAttr(resourceName, "primary_color_hex", "#1662ff"),
					resource.TestCheckResourceAttr(resourceName, "secondary_color_hex", "#fbfbfd"),
					resource.TestCheckResourceAttr(resourceName, "sign_in_page_touch_point_variant", "BACKGROUND_SECONDARY_COLOR"),
					resource.TestCheckResourceAttr(resourceName, "end_user_dashboard_touch_point_variant", "FULL_THEME"),
					resource.TestCheckResourceAttr(resourceName, "error_page_touch_point_variant", "BACKGROUND_SECONDARY_COLOR"),
					resource.TestCheckResourceAttr(resourceName, "email_template_touch_point_variant", "FULL_THEME"),
					resource.TestCheckResourceAttr(resourceName, "loading_page_touch_point_variant", "NONE"),
				),
			},
			{
				Config:   updated,
				PlanOnly: true,
			},
			{
				// Import ID format: brand_id/theme_id (equal to the resource id).
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// testAccCheckThemeID asserts that id is the composite "<brand_id>/<theme_id>".
func testAccCheckThemeID(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("not found: %s", resourceName)
		}
		want := rs.Primary.Attributes["brand_id"] + "/" + rs.Primary.Attributes["theme_id"]
		if got := rs.Primary.Attributes["id"]; got != want {
			return fmt.Errorf("%s: id = %q, want %q", resourceName, got, want)
		}
		return nil
	}
}
