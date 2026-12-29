resource "okta_api_service_integration" "example" {
  type           = "anzennaapiservice"
  granted_scopes = ["okta.logs.read", "okta.groups.read", "okta.users.read"]
}
