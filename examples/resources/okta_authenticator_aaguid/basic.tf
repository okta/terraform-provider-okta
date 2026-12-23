# Custom AAGUIDs are added to the org's WebAuthn authenticator. The AAGUID is
# derived from the test seed so each test run uses its own value.
locals {
  aaguid = format("ac0c0000-0000-4000-8000-%012d", replace_with_uuid)
}

resource "okta_authenticator_aaguid" "test" {
  authenticator_id = "autnkwfhsqrzkCZYL1d7"
  aaguid           = local.aaguid
  name             = "testAcc_replace_with_uuid"

  # Self-signed test root (public certificate only).
  attestation_root_certificates {
    x5c = "MIIBlTCCATugAwIBAgIUfEVYW/9Fb9WdTEUkJw1G9ZJfw6kwCgYIKoZIzj0EAwIwIDEeMBwGA1UEAwwVdGYtYWFndWlkLXRlc3Qtcm9vdC0xMB4XDTI2MTIxNDA0MDczMloXDTI3MTIxNDA0MDczMlowIDEeMBwGA1UEAwwVdGYtYWFndWlkLXRlc3Qtcm9vdC0xMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAE+aIeW7bFoixiTUcakjo2QscSOd6aj8lm3D8kzfgnWpIsQ7uv9y5M0B6ej1P2Acx2JGkObHkARVMtLnBskcCLcaNTMFEwHQYDVR0OBBYEFLgOapwz5aSWeHfGJLCLZuVa4oh7MB8GA1UdIwQYMBaAFLgOapwz5aSWeHfGJLCLZuVa4oh7MA8GA1UdEwEB/wQFMAMBAf8wCgYIKoZIzj0EAwIDSAAwRQIhAL1xA6T7ItR9vnxb0FYjkkbIbZIq4bXhgOfssNCEdVT7AiBM0xqam8Ci7T2s2amH24yFcHiIH4EiooIuoBRtBWqgrA=="
  }

  authenticator_characteristics {
    fips_compliant     = false
    hardware_protected = true
  }
}
