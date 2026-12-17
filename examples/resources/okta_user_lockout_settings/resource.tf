# Org-wide singleton. Destroying it resets
# prevent_brute_force_lockout_from_unknown_devices to false.
resource "okta_user_lockout_settings" "example" {
  prevent_brute_force_lockout_from_unknown_devices = true
}
