# List the tools selected on an agent gateway.
data "okta_agent_gateways_tools" "example" {
  agent_gateway_id = "wlp123456789abcdefgh"
}

output "tool_names" {
  value = [for t in data.okta_agent_gateways_tools.example.items : t.profile.name]
}
