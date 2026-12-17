resource "okta_user_lockout_settings" "test" {
  prevent_brute_force_lockout_from_unknown_devices = false
}
