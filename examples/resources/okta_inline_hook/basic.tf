resource "okta_inline_hook" "test" {
  name    = "testAcc_replace_with_uuid"
  version = "1.0.0"
  type    = "com.okta.oauth2.tokens.transform"

  channel {
    type    = "HTTP"
    version = "1.0.0"

    config {
      uri    = "https://example.com/testAcc_replace_with_uuid"
      method = "POST"

      auth_scheme {
        key   = "Authorization"
        type  = "HEADER"
        value = "secret"
      }

      headers {
        key   = "x-test-header"
        value = "test"
      }
    }
  }
}
