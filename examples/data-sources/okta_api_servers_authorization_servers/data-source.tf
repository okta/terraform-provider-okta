# List the authorization servers linked to an API server.
data "okta_api_servers_authorization_servers" "example" {
  api_server_id = "api123456789abcdefgh"
}

# Only the active ones.
data "okta_api_servers_authorization_servers" "active" {
  api_server_id = "api123456789abcdefgh"
  filter        = "status eq \"ACTIVE\""
}

output "linked_authorization_server_orns" {
  value = [for l in data.okta_api_servers_authorization_servers.example.items : l.authorization_server.orn]
}
