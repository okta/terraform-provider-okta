# List every resource connection in the org.
data "okta_connections" "all" {}

# The connections of one AI agent.
data "okta_connections" "agent" {
  search = "actor.wlpId eq \"wlp123456789abcdefgh\""
}

output "agent_connection_ids" {
  value = [for c in data.okta_connections.agent.items : c.id]
}
