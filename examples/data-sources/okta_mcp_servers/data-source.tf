# List every MCP server registered in the org.
data "okta_mcp_servers" "all" {}

# Find MCP servers by display name (supports sw, co and eq) or by status.
data "okta_mcp_servers" "active" {
  search = "status eq \"ACTIVE\""
}

output "active_mcp_server_urls" {
  value = [for s in data.okta_mcp_servers.active.items : s.resource_url]
}
