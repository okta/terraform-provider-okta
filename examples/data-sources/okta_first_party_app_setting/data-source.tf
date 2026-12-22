# The only supported app name is "admin-console".
data "okta_first_party_app_setting" "example" {
  id = "admin-console"
}
