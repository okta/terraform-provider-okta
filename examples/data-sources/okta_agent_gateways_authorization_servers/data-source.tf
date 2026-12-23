# List the authorization servers linked to an agent gateway.
data "okta_agent_gateways_authorization_servers" "example" {
  agent_gateway_id = "wlp123456789abcdefgh"
}

# Only the active ones.
data "okta_agent_gateways_authorization_servers" "active" {
  agent_gateway_id = "wlp123456789abcdefgh"
  filter           = "status eq \"ACTIVE\""
}

output "linked_authorization_server_ids" {
  value = [for l in data.okta_agent_gateways_authorization_servers.example.items : l.authorization_server.id]
}
