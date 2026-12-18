resource "okta_policy_device_assurance_android" "test" {
  name                     = "testAcc_replace_with_uuid"
  platform                 = "ANDROID"
  display_remediation_mode = "SHOW"
  secure_hardware_present  = true

  grace_period {
    type   = "BY_DURATION"
    expiry = "P7D"
  }

  os_version {
    dynamic_version_requirement {
      type                       = "MINIMUM"
      distance_from_latest_major = 1
      latest_security_patch      = true
    }
  }
}

resource "okta_policy_device_assurance_windows" "test" {
  name                    = "testAcc_windows_replace_with_uuid"
  platform                = "WINDOWS"
  secure_hardware_present = true

  os_version_constraints {
    major_version_constraint = "WINDOWS_11"

    dynamic_version_requirement {
      type                       = "EXACT"
      distance_from_latest_major = 0
      latest_security_patch      = true
    }
  }
}

# depends_on: nothing in the arguments references the policies, so order the list read after them.
data "okta_policy_device_assurances" "test" {
  depends_on = [
    okta_policy_device_assurance_android.test,
    okta_policy_device_assurance_windows.test,
  ]
}
