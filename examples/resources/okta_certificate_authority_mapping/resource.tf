# Owns every mapping for the scope: Certificate Authorities not listed in
# ca_ids are unmapped, and destroying the resource unmaps all of them.
resource "okta_certificate_authority_mapping" "example" {
  scope  = "DEVICE_REGISTRATION"
  ca_ids = ["tcis1234567890abcdef"]
}
