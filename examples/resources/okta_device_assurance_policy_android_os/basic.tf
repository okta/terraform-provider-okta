resource "okta_policy_device_assurance_android" "test" {
  name                     = "testAcc_replace_with_uuid"
  platform                 = "ANDROID"
  display_remediation_mode = "SHOW"
  secure_hardware_present  = true

  grace_period {
    type   = "BY_DURATION"
    expiry = "P7D"
  }
}
