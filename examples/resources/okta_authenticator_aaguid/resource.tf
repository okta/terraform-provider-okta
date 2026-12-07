resource "okta_authenticator_aaguid" "example" {
  authenticator_id = "<webauthn_authenticator_id>"
  aaguid           = "cb69481e-8ff7-4039-93ec-0a2729a154a8"
  name             = "My Security Key"

  authenticator_characteristics {
    fips_compliant     = false
    hardware_protected = true
    platform_attached  = false
  }

  attestation_root_certificates {
    x5c = "<base64_encoded_x509_certificate>"
  }
}
