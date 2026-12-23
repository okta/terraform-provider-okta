# Reads the org's existing AI agent provider (an org can have one provider per source app, so the
# test cannot create its own).
data "okta_ai_agent_providers" "all" {
}

data "okta_ai_agent_providers" "by_id" {
  search = "id eq \"aipued6hgSvnXYSVPao5\""
}
