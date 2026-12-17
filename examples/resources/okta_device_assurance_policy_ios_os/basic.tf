resource "okta_policy_device_assurance_ios" "test" {
  name                     = "testAcc_replace_with_uuid"
  platform                 = "IOS"
  display_remediation_mode = "SHOW"
  jailbreak                = false

  grace_period {
    type   = "BY_DURATION"
    expiry = "P7D"
  }
}
