# Uses the org's existing MCP server (emsu6mjxY5YyMHF0zao5) and the custom authorization server linked to it.
# Registering an MCP server needs a reachable server, so the test connects to an existing one.
resource "okta_ai_agent" "test" {
  profile {
    name        = "testAcc-connections-replace_with_uuid"
    description = "Terraform acceptance test agent for okta_connection"
  }

  resource_url = "https://testacc-connection-replace_with_uuid.example.com/api"
}

resource "okta_connection" "test" {
  actor {
    wlp_id = okta_ai_agent.test.id
  }

  authorization_server {
    orn = "orn:okta:idp:00otxk5i5T0Rk59Z3ao5:authorization_servers:ausu6ayw5WeizA26Vao5"
  }

  protocol {
    protocol_type   = "IDENTITY_ASSERTION"
    scope_condition = "INCLUDE_ONLY"
    scopes          = ["openid", "profile", "email"]
  }

  resource {
    resource_type = "MCP_SERVER"
    orn           = "orn:okta:directory:00otxk5i5T0Rk59Z3ao5:resource-servers:mcp:emsu6mjxY5YyMHF0zao5"
  }
}

# depends_on: nothing in the arguments references the connection, so order the list reads after it.
data "okta_connections" "all" {
  depends_on = [okta_connection.test]
}

data "okta_connections" "by_actor" {
  search     = "actor.wlpId eq \"${okta_ai_agent.test.id}\""
  depends_on = [okta_connection.test]
}
