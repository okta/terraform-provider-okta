locals {
  aaguid = format("ac0c0000-0000-4000-8000-%012d", replace_with_uuid)
}

# Removing every certificate recreates the AAGUID: Okta keeps them when sent an empty list.
resource "okta_authenticator_aaguid" "test" {
  authenticator_id = "autnkwfhsqrzkCZYL1d7"
  aaguid           = local.aaguid
  name             = "testAcc_replace_with_uuid Updated"

  authenticator_characteristics {
    fips_compliant     = true
    hardware_protected = true
  }
}
