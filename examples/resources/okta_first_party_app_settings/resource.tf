# One settings object per Okta first-party app; admin-console is the only
# supported app. Destroying it resets the timeouts to the defaults
# (idle 15 minutes, lifetime 720 minutes).
resource "okta_first_party_app_settings" "example" {
  app_name                     = "admin-console"
  session_idle_timeout_minutes = 30
  session_max_lifetime_minutes = 720
}
