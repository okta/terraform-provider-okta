# List the metadata discovery records of an MCP server.
data "okta_mcp_servers_metadata_discoveries" "example" {
  mcp_server_id = "ems123456789abcdefgh"
}

# Only the discoveries made with identity assertion.
data "okta_mcp_servers_metadata_discoveries" "identity_assertion" {
  mcp_server_id = "ems123456789abcdefgh"
  search        = "credential.authType eq \"IDENTITY_ASSERTION\""
}

output "discovery_statuses" {
  value = { for d in data.okta_mcp_servers_metadata_discoveries.example.items : d.id => d.status }
}
