resource "okta_ai_agent" "test" {
  profile {
    name        = "testAcc-jwks-replace_with_uuid"
    description = "Terraform acceptance test agent for okta_ai_agents_credentials_jwks"
  }

  resource_url = "https://testacc-jwks-replace_with_uuid.example.com/api"

  sign_on_provider {
    type = "NEW_OIDC_APP"
  }
}

# Okta refuses to deactivate an agent's last active key, and only deletes inactive keys, so the
# keys cannot all be destroyed on their own. Forget them without destroying them; deleting the agent
# at test cleanup removes them.
removed {
  from = okta_ai_agents_credentials_jwk_rsa.test

  lifecycle {
    destroy = false
  }
}

removed {
  from = okta_ai_agents_credentials_jwk_ec.test

  lifecycle {
    destroy = false
  }
}
