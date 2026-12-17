resource "okta_zone_ip" "test" {
  type   = "IP"
  name   = "testAcc_replace_with_uuid"
  status = "ACTIVE"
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

data "okta_zone_ip" "test" {
  id = okta_zone_ip.test.id
}
