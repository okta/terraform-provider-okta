resource "okta_auth_server" "test" {
  name        = "testAcc_replace_with_uuid"
  description = "test"
  audiences   = ["whatever.rise.zone"]
}

data "okta_authorization_servers_credentials_keys" "test" {
  auth_server_id = okta_auth_server.test.id
}
