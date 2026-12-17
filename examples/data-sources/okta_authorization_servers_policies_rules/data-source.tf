# List the rules of an authorization server policy.
data "okta_authorization_servers_policies_rules" "example" {
  auth_server_id = "aus123456789abcdefgh"
  policy_id      = "00p123456789abcdefgh"
}

output "active_rule_names" {
  value = [
    for r in data.okta_authorization_servers_policies_rules.example.items : r.name
    if r.status == "ACTIVE"
  ]
}
