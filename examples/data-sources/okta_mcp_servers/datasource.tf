# The MCP server must be reachable for Okta to activate it, so this uses a real MCP endpoint (the
# same one okta_mcp_server's test uses; a resource URL can be registered only once per org).
resource "okta_mcp_server" "test" {
  resource_url = "https://workspacemcp.googleapis.com/mcp/v1"

  metadata {
    display_name = "testAcc-mcp-servers-replace_with_uuid"
    description  = "Terraform acceptance test MCP server for okta_mcp_servers"
  }
}

data "okta_mcp_servers" "all" {
  depends_on = [okta_mcp_server.test]
}

data "okta_mcp_servers" "by_name" {
  search     = "metadata.displayName eq \"testAcc-mcp-servers-replace_with_uuid\""
  depends_on = [okta_mcp_server.test]
}
