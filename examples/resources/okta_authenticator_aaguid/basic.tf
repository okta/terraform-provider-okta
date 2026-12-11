# Custom AAGUIDs are added to the org's WebAuthn authenticator. The AAGUID is
# derived from the test seed so each test run uses its own value.
locals {
  aaguid = format("ac0c0000-0000-4000-8000-%012d", replace_with_uuid)
}

resource "okta_authenticator_aaguid" "test" {
  authenticator_id = "autnkwfhsqrzkCZYL1d7"
  aaguid           = local.aaguid
  name             = "testAcc_replace_with_uuid"

  authenticator_characteristics {
    fips_compliant     = false
    hardware_protected = true
  }
}
