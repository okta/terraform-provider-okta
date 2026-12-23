# List the JSON Web Keys of an AI agent.
data "okta_ai_agents_credentials_jwks" "example" {
  agent_id = "wlp123456789abcdefgh"
}

output "active_kids" {
  value = [for k in data.okta_ai_agents_credentials_jwks.example.items : k.kid if k.status == "ACTIVE"]
}
