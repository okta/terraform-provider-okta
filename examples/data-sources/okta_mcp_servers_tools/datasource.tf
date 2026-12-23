# The org's MCP servers have no discovered tools (tools come from a discovery, which needs working
# credentials for a real MCP server), so this checks the read of a server without any.
data "okta_mcp_servers_tools" "identity_assertion" {
  mcp_server_id = "emsu6mjxY5YyMHF0zao5"
  search        = "credential.authType eq \"IDENTITY_ASSERTION\""
}

data "okta_mcp_servers_tools" "brokered_consent" {
  mcp_server_id = "emsu6mjxY5YyMHF0zao5"
  search        = "credential.authType eq \"BROKERED_CONSENT\""
}
