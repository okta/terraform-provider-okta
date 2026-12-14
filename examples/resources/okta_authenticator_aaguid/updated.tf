locals {
  aaguid = format("ac0c0000-0000-4000-8000-%012d", replace_with_uuid)
}

resource "okta_authenticator_aaguid" "test" {
  authenticator_id = "autnkwfhsqrzkCZYL1d7"
  aaguid           = local.aaguid
  name             = "testAcc_replace_with_uuid Updated"

  # Replaced in place.
  attestation_root_certificates {
    x5c = "MIIBlTCCATugAwIBAgIUOLwHeCEpIlRd7bQyTekpsKAir80wCgYIKoZIzj0EAwIwIDEeMBwGA1UEAwwVdGYtYWFndWlkLXRlc3Qtcm9vdC0yMB4XDTI2MTIxNDA0MDczMloXDTI3MTIxNDA0MDczMlowIDEeMBwGA1UEAwwVdGYtYWFndWlkLXRlc3Qtcm9vdC0yMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEyUE2I/4kTISjC2+gO+RANmznhnMhdduu39J7fZdv4kHqd1WiDP/nbiGG2HtLboZjFjOm+6fggve0t7xARTz63KNTMFEwHQYDVR0OBBYEFB2irsYMssLLryE3UtZI0CQoMRiJMB8GA1UdIwQYMBaAFB2irsYMssLLryE3UtZI0CQoMRiJMA8GA1UdEwEB/wQFMAMBAf8wCgYIKoZIzj0EAwIDSAAwRQIgHxNo+0EqEgxIu10YKU7Fdx5z74B4RU/gMsd5zphd7hUCIQDOuC6boZzs8RDyfFwCiPx22iNJhHS19Zn1XWgNpjSXuw=="
  }

  authenticator_characteristics {
    fips_compliant     = true
    hardware_protected = true
  }
}
