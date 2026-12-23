resource "okta_api_server" "test" {
  resource_url = "https://testacc-api-servers-replace_with_uuid.example.com"

  metadata {
    display_name     = "testAcc-api-servers-replace_with_uuid"
    description      = "Terraform acceptance test API server for okta_api_servers"
    scopes_supported = ["read:items"]
  }
}

data "okta_api_servers" "all" {
  depends_on = [okta_api_server.test]
}

data "okta_api_servers" "by_name" {
  search     = "metadata.displayName eq \"testAcc-api-servers-replace_with_uuid\""
  depends_on = [okta_api_server.test]
}
