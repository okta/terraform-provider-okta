resource "okta_hook_key" "test" {
  name = "testAcc_replace_with_uuid"
}

# Second key so the update step rotates hook_key_id to a different key.
resource "okta_hook_key" "rotated" {
  name = "testAcc_replace_with_uuid_rotated"
}

resource "okta_inline_hook" "test" {
  name    = "testAcc_replace_with_uuid_updated"
  version = "1.0.0"
  type    = "com.okta.oauth2.tokens.transform"

  channel {
    type    = "OAUTH"
    version = "1.0.0"

    config {
      uri         = "https://example.com/testAcc_replace_with_uuid"
      method      = "POST"
      auth_type   = "private_key_jwt"
      client_id   = "testAcc_replace_with_uuid"
      token_url   = "https://example.com/oauth2/token"
      scope       = "okta.inlinehooks.manage"
      hook_key_id = okta_hook_key.rotated.id
    }
  }
}
