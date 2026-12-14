# Org-wide singleton (requires Identity Threat Protection). Destroying it resets
# the detection method to STANDARD.
resource "okta_breached_credential_protection" "example" {
  detection_method = "ENHANCED"
}
