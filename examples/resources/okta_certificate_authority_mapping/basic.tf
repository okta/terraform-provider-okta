# tcir63esnzDzUEkrb1d7 is the only Trusted Certificate Authority eligible for
# MANAGEMENT_ATTESTATION in the test org. There is no API to create one.
resource "okta_certificate_authority_mapping" "test" {
  scope  = "MANAGEMENT_ATTESTATION"
  ca_ids = ["tcir63esnzDzUEkrb1d7"]
}
