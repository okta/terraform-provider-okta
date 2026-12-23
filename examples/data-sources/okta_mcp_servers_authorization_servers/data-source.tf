# List the authorization servers linked to an MCP server.
data "okta_mcp_servers_authorization_servers" "example" {
  mcp_server_id = "ems123456789abcdefgh"
}

# Only the active ones.
data "okta_mcp_servers_authorization_servers" "active" {
  mcp_server_id = "ems123456789abcdefgh"
  filter        = "status eq \"ACTIVE\""
}

output "linked_authorization_server_ids" {
  value = [for l in data.okta_mcp_servers_authorization_servers.example.items : l.authorization_server.id]
}
