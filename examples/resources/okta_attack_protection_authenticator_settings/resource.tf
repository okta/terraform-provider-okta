# Org-wide singleton (Okta Identity Engine). Destroying it resets
# verify_knowledge_second_when2fa_required to false.
resource "okta_attack_protection_authenticator_settings" "example" {
  verify_knowledge_second_when2fa_required = true
}
