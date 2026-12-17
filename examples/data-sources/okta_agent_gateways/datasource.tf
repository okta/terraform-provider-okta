resource "okta_agent_gateway" "test" {
  resource_path = "testacc-replace_with_uuid"

  profile {
    display_name = "testAcc-agent-gateway-replace_with_uuid"
    description  = "Terraform acceptance test agent gateway"
  }
}

# depends_on: nothing in the arguments references the gateway, so order the list reads after it.
data "okta_agent_gateways" "all" {
  depends_on = [okta_agent_gateway.test]
}

data "okta_agent_gateways" "by_name" {
  filter     = "profile.displayName eq \"testAcc-agent-gateway-replace_with_uuid\""
  depends_on = [okta_agent_gateway.test]
}
