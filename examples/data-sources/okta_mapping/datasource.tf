resource "okta_idp_social" "test" {
  type          = "GOOGLE"
  protocol_type = "OIDC"
  name          = "testAcc_google_replace_with_uuid"

  scopes = [
    "profile",
    "email",
    "openid",
  ]

  client_id         = "abcd123"
  client_secret     = "abcd123"
  username_template = "idpuser.email"

  # Okta masks the client secret on read, which would otherwise show as drift.
  lifecycle {
    ignore_changes = [client_secret]
  }
}

# Okta creates a profile mapping for the identity provider; look it up by its source.
data "okta_mappings" "test" {
  source_id = okta_idp_social.test.id
}
