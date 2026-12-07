# Org-wide singleton. Destroying it resets bot protection to Okta's default
# (level LOW, mode LOG_ONLY, all supported flows).
resource "okta_bot_protection" "example" {
  level            = "MEDIUM"
  mode             = "ENFORCED"
  enforcement_type = "OKTA_CHALLENGE"
  supported_flows  = ["SIGN_IN", "SSR", "SSPR"]
}
