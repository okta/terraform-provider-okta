# List the org's device assurance policies (all platforms).
data "okta_policy_device_assurances" "all" {}

output "android_policy_ids" {
  value = [
    for p in data.okta_policy_device_assurances.all.items : p.id
    if p.platform == "ANDROID"
  ]
}
