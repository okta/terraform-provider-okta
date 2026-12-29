resource "okta_api_service_integration" "test" {
  type           = "anzennaapiservice"
  granted_scopes = ["okta.logs.read", "okta.groups.read", "okta.users.read"]
}

data "okta_api_service_integration" "test" {
  id = okta_api_service_integration.test.id
}
