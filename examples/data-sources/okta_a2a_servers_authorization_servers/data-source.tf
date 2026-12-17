# List the authorization servers linked to an A2A server.
data "okta_a2a_servers_authorization_servers" "example" {
  a2a_server_id = "wlp123456789abcdefgh"
}

# Only the active ones.
data "okta_a2a_servers_authorization_servers" "active" {
  a2a_server_id = "wlp123456789abcdefgh"
  filter        = "status eq \"ACTIVE\""
}

output "linked_authorization_server_ids" {
  value = [for l in data.okta_a2a_servers_authorization_servers.example.items : l.authorization_server.id]
}
