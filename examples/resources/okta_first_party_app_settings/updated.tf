resource "okta_first_party_app_settings" "test" {
  app_name                     = "admin-console"
  session_idle_timeout_minutes = 60
  session_max_lifetime_minutes = 1440
}
