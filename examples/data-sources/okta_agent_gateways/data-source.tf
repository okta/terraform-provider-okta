# List every agent gateway in the org.
data "okta_agent_gateways" "all" {}

# Find agent gateways by display name (supports sw, co and eq), or by status (eq).
data "okta_agent_gateways" "production" {
  filter = "profile.displayName sw \"Production\""
}

output "production_gateway_ids" {
  value = [for g in data.okta_agent_gateways.production.items : g.id]
}
