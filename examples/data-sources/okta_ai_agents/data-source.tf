# List every AI agent in the org.
data "okta_ai_agents" "all" {}

# Find AI agents by name (supports sw, co and eq) or by status.
data "okta_ai_agents" "orders" {
  search = "profile.name sw \"orders\""
}

output "orders_agent_ids" {
  value = [for a in data.okta_ai_agents.orders.items : a.id]
}
