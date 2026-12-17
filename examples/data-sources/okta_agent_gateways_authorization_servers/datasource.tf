# Reads the authorization servers linked to the org's existing "Production MCP Servers" agent
# gateway: the provider has no resource to link an authorization server to an agent gateway.
data "okta_agent_gateways_authorization_servers" "all" {
  agent_gateway_id = "wlpv9w2b57iZgZrnMao5"
}

data "okta_agent_gateways_authorization_servers" "active" {
  agent_gateway_id = "wlpv9w2b57iZgZrnMao5"
  filter           = "status eq \"ACTIVE\""
}
