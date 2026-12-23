# The org's MCP servers have no discovery records (a discovery needs working credentials for a
# real MCP server), so this checks the read of a server without any.
data "okta_mcp_servers_metadata_discoveries" "all" {
  mcp_server_id = "emsu6mjxY5YyMHF0zao5"
}

data "okta_mcp_servers_metadata_discoveries" "identity_assertion" {
  mcp_server_id = "emsu6mjxY5YyMHF0zao5"
  search        = "credential.authType eq \"IDENTITY_ASSERTION\""
}
