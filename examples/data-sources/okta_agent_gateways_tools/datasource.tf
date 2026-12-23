# A new agent gateway has no tools yet (tools come from the MCP servers routed through the gateway,
# and the org has none with tools), so this checks the list read on an empty gateway.
resource "okta_agent_gateway" "test" {
  resource_path = "testacc-tools-replace_with_uuid"

  profile {
    display_name = "testAcc-agent-gateway-tools-replace_with_uuid"
    description  = "Terraform acceptance test agent gateway for okta_agent_gateways_tools"
  }
}

data "okta_agent_gateways_tools" "test" {
  agent_gateway_id = okta_agent_gateway.test.id
}
