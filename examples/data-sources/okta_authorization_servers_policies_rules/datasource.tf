data "okta_group" "all" {
  name = "Everyone"
}

resource "okta_auth_server" "test" {
  name        = "testAcc_replace_with_uuid"
  description = "test"
  audiences   = ["whatever.rise.zone"]
}

resource "okta_auth_server_policy" "test" {
  name             = "test"
  description      = "test"
  priority         = 1
  client_whitelist = ["ALL_CLIENTS"]
  auth_server_id   = okta_auth_server.test.id
}

resource "okta_auth_server_policy_rule" "test" {
  auth_server_id       = okta_auth_server.test.id
  policy_id            = okta_auth_server_policy.test.id
  status               = "ACTIVE"
  name                 = "test"
  priority             = 1
  group_whitelist      = [data.okta_group.all.id]
  grant_type_whitelist = ["implicit"]
}

# depends_on: nothing in the arguments references the rule, so order the list read after it.
data "okta_authorization_servers_policies_rules" "test" {
  auth_server_id = okta_auth_server.test.id
  policy_id      = okta_auth_server_policy.test.id
  depends_on     = [okta_auth_server_policy_rule.test]
}
