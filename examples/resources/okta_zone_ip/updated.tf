resource "okta_zone_ip" "test" {
  type   = "IP"
  name   = "testAcc_replace_with_uuid_updated"
  status = "INACTIVE"
  usage  = "POLICY"

  gateways {
    type  = "CIDR"
    value = "1.2.3.4/24"
  }

  proxies {
    type  = "RANGE"
    value = "2.3.4.5-2.3.4.15"
  }
}
