# Reads the staged agents of the org's existing AI agent provider.
data "okta_ai_agent_providers_stagings" "all" {
  provider_id = "aipued6hgSvnXYSVPao5"
}

data "okta_ai_agent_providers_stagings" "new" {
  provider_id = "aipued6hgSvnXYSVPao5"
  type        = "NEW"
}
