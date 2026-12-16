# List the signing keys (JWKs) of an authorization server.
data "okta_authorization_servers_credentials_keys" "example" {
  auth_server_id = "aus123456789abcdefgh"
}

# For example, the kid of the key currently used to sign tokens.
output "active_signing_kid" {
  value = one([
    for k in data.okta_authorization_servers_credentials_keys.example.items : k.kid
    if k.status == "ACTIVE"
  ])
}
