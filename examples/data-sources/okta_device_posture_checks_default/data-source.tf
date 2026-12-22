# List the default (built-in) device posture checks Okta provides.
data "okta_device_posture_checks_default" "all" {}

output "default_check_variable_names" {
  value = [for c in data.okta_device_posture_checks_default.all.items : c.variable_name]
}
