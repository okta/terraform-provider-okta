# List the agents an AI agent provider has staged for import.
data "okta_ai_agent_providers_stagings" "example" {
  provider_id = "aip123456789abcdefgh"
}

# Only agents that do not exist in Okta yet.
data "okta_ai_agent_providers_stagings" "new" {
  provider_id = "aip123456789abcdefgh"
  type        = "NEW"
}

output "new_agent_names" {
  value = [for s in data.okta_ai_agent_providers_stagings.new.items : s.incoming_agent.profile.name]
}
