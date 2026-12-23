# A dedicated brand keeps the test off the org's default brand. Every brand is created with
# exactly one theme, which okta_themes returns.
resource "okta_brand" "test" {
  name   = "testAcc-replace_with_uuid"
  locale = "en"
}

data "okta_themes" "test" {
  brand_id = okta_brand.test.id
}

resource "okta_theme" "test" {
  brand_id                               = okta_brand.test.id
  theme_id                               = tolist(data.okta_themes.test.themes)[0].id
  primary_color_hex                      = "#1662ff"
  primary_color_contrast_hex             = "#ffffff"
  secondary_color_hex                    = "#fbfbfd"
  secondary_color_contrast_hex           = "#000000"
  sign_in_page_touch_point_variant       = "BACKGROUND_SECONDARY_COLOR"
  end_user_dashboard_touch_point_variant = "FULL_THEME"
  error_page_touch_point_variant         = "BACKGROUND_SECONDARY_COLOR"
  email_template_touch_point_variant     = "FULL_THEME"
  loading_page_touch_point_variant       = "NONE"
}
