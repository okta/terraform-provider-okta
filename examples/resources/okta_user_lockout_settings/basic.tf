# Leaves prevent_brute_force_lockout_from_unknown_devices unset: creating the resource keeps the org's current value.
resource "okta_user_lockout_settings" "test" {}
