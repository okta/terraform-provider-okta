# Reads the authorization servers linked to the org's existing Atlassian MCP server.
data "okta_mcp_servers_authorization_servers" "all" {
  mcp_server_id = "emsu6mjxY5YyMHF0zao5"
}

data "okta_mcp_servers_authorization_servers" "active" {
  mcp_server_id = "emsu6mjxY5YyMHF0zao5"
  filter        = "status eq \"ACTIVE\""
}
