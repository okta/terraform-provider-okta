# List the org's device posture checks.
data "okta_device_posture_checks" "all" {}

output "macos_custom_check_names" {
  value = [
    for c in data.okta_device_posture_checks.all.items : c.name
    if c.platform == "MACOS" && c.type == "CUSTOM"
  ]
}
