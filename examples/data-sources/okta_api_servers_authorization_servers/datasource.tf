resource "okta_api_server" "test" {
  resource_url = "https://testacc-api-servers-as-replace_with_uuid.example.com"

  metadata {
    display_name     = "testAcc-api-servers-as-replace_with_uuid"
    description      = "Terraform acceptance test API server for okta_api_servers_authorization_servers"
    scopes_supported = ["read:items"]
  }
}

resource "okta_api_servers_authorization_server" "test" {
  api_server_id = okta_api_server.test.id
  orn           = "orn:okta:directory:00otxk5i5T0Rk59Z3ao5:external-authorization-servers:easu7ekmjWxppv5PFao5"
}

# depends_on: nothing in the arguments references the link, so order the list reads after it.
data "okta_api_servers_authorization_servers" "all" {
  api_server_id = okta_api_server.test.id
  depends_on    = [okta_api_servers_authorization_server.test]
}

data "okta_api_servers_authorization_servers" "active" {
  api_server_id = okta_api_server.test.id
  filter        = "status eq \"ACTIVE\""
  depends_on    = [okta_api_servers_authorization_server.test]
}
