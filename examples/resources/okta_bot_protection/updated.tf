resource "okta_bot_protection" "test" {
  level           = "HIGH"
  mode            = "LOG_ONLY"
  supported_flows = ["SIGN_IN", "SSR", "SSPR"]
}
