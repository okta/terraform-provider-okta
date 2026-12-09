resource "okta_inline_hook" "example" {
  name    = "example"
  version = "1.0.0"
  type    = "com.okta.oauth2.tokens.transform"

  channel {
    version = "1.0.0"

    config {
      uri    = "https://example.com/test"
      method = "POST"

      auth_scheme {
        key   = "Authorization"
        type  = "HEADER"
        value = "secret"
      }
    }
  }
}
