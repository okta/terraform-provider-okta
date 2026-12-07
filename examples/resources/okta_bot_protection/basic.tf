resource "okta_bot_protection" "test" {
  level           = "MEDIUM"
  mode            = "LOG_ONLY"
  supported_flows = ["SIGN_IN", "SSR", "SSPR"]
}
