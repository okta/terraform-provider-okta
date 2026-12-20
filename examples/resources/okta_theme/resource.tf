# Each brand has exactly one theme; look up its ID with the okta_themes data source.
# There is no delete endpoint for a theme: destroying this resource only removes it from
# Terraform state and leaves the theme's current settings in place.
data "okta_themes" "example" {
  brand_id = "<brand_id>"
}

resource "okta_theme" "example" {
  brand_id                               = "<brand_id>"
  theme_id                               = tolist(data.okta_themes.example.themes)[0].id
  primary_color_hex                      = "#1662dd"
  secondary_color_hex                    = "#ebebed"
  sign_in_page_touch_point_variant       = "BACKGROUND_SECONDARY_COLOR"
  end_user_dashboard_touch_point_variant = "FULL_THEME"
  error_page_touch_point_variant         = "BACKGROUND_SECONDARY_COLOR"
  email_template_touch_point_variant     = "FULL_THEME"
}
