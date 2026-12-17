resource "okta_policy_device_assurance_windows" "test" {
  name                    = "testAcc_replace_with_uuid"
  platform                = "WINDOWS"
  secure_hardware_present = true

  os_version_constraints {
    major_version_constraint = "WINDOWS_11"

    dynamic_version_requirement {
      type                       = "EXACT"
      distance_from_latest_major = 1
      latest_security_patch      = false
    }
  }
}
