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

# One RSA and one EC key: list items are polymorphic (one SDK type per key type). Two active keys
# also let either be deleted, as Okta won't deactivate an agent's last active key.
resource "okta_ai_agents_credentials_jwk_rsa" "test" {
  agent_id = okta_ai_agent.test.id

  kty    = "RSA"
  alg    = "RS256"
  kid    = "testacc-rsa-replace_with_uuid"
  use    = "sig"
  status = "ACTIVE"

  n = "0vx7agoebGcQSuuPiLJXZptN9nndrQmbXEps2aiAFbWhM78LhWx4cbbfAAtVT86zwu1RK7aPFFxuhDR1L6tSoc_BJECPebWKRXjBZCiFV4n3oknjhMstn64tZ_2W-5JsGY4Hc5n9yBXArwl93lqt7_RN5w6Cf0h4QyQ5v-65YGjQR0_FDW2QvzqY368QQMicAtaSqzs8KJZgnYb9c7d0zgdAZHzu6qMQvRL5hajrn1n91CbOpbISD08qNLyrdkt-bFTWhAI4vMQFh6WeZu0fM4lFd2NcRwr3XPksINHaQ-G_xBniIqbw0Ls1jF44-csFCur-kEgU8awapJzKnqDKgw"
  e = "AQAB"
}

resource "okta_ai_agents_credentials_jwk_ec" "test" {
  agent_id = okta_ai_agent.test.id

  kty    = "EC"
  alg    = "ES256"
  kid    = "testacc-ec-replace_with_uuid"
  crv    = "P-256"
  use    = "sig"
  status = "ACTIVE"

  x = "WKn-ZIGevcwGIyyrzFoZNBdaq9_TsqzGl96oc0CWuis"
  y = "y77t-RvAHRKTsSGdIYUfweuOvwrvDD-Q3Hv5J0fSKQE"
}

# depends_on: nothing in the arguments references the keys, so order the list read after them.
data "okta_ai_agents_credentials_jwks" "test" {
  agent_id   = okta_ai_agent.test.id
  depends_on = [okta_ai_agents_credentials_jwk_rsa.test, okta_ai_agents_credentials_jwk_ec.test]
}
