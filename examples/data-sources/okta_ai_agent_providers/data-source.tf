# List every AI agent provider in the org.
data "okta_ai_agent_providers" "all" {}

# Only active providers.
data "okta_ai_agent_providers" "active" {
  search = "status eq \"ACTIVE\""
}

output "active_provider_sources" {
  value = [for p in data.okta_ai_agent_providers.active.items : p.source_name]
}
