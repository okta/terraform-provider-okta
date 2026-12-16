resource "okta_auth_server" "test" {
  name        = "testAcc_replace_with_uuid"
  description = "test"
  audiences   = ["whatever.rise.zone"]
}

data "okta_authorization_servers_credentials_keys" "test" {
  auth_server_id = okta_auth_server.test.id
}

# Cross-check the list against the single-key read. A separate step: items is a block list, which
# Terraform plans as empty (not unknown) while the server does not exist yet, so items[0] can only
# be indexed once the server is in state.
data "okta_auth_server_keys" "first" {
  auth_server_id = okta_auth_server.test.id
  key_id         = data.okta_authorization_servers_credentials_keys.test.items[0].kid
}
