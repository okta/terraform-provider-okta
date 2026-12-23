resource "okta_ai_agent" "test" {
  profile {
    name        = "testAcc-agents-replace_with_uuid"
    description = "Terraform acceptance test agent for okta_ai_agents"
  }
  resource_url = "https://testacc-agents-replace_with_uuid.example.com/api"
}

data "okta_ai_agents" "all" {
  depends_on = [okta_ai_agent.test]
}

data "okta_ai_agents" "by_id" {
  search = "id eq \"${okta_ai_agent.test.id}\""
}

data "okta_ai_agents" "by_name" {
  search     = "profile.name eq \"testAcc-agents-replace_with_uuid\""
  depends_on = [okta_ai_agent.test]
}
