# List the tools discovered on an MCP server with identity assertion. search is required.
data "okta_mcp_servers_tools" "example" {
  mcp_server_id = "ems123456789abcdefgh"
  search        = "credential.authType eq \"IDENTITY_ASSERTION\""
}

output "tool_names" {
  value = [for t in data.okta_mcp_servers_tools.example.items : t.name]
}
