# List every client authentication setting in the org.
data "okta_client_auth_settings" "all" {}

# The settings used for STS to one resource.
data "okta_client_auth_settings" "sts" {
  search = "resourceOrn eq \"orn:okta:directory:00o123456789abcdefgh:resource-servers:mcp:ems123456789abcdefgh\" and purposes eq \"STS\""
}

output "sts_setting_names" {
  value = [for s in data.okta_client_auth_settings.sts.items : s.name]
}
