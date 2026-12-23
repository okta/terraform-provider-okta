resource "okta_captcha" "test" {
  name       = "testAcc_replace_with_uuid"
  type       = "HCAPTCHA"
  site_key   = "random_key"
  secret_key = "random_secret_key"
}

# depends_on: the list must be read after the CAPTCHA exists, and nothing else orders it.
data "okta_captchas" "test" {
  depends_on = [okta_captcha.test]
}
