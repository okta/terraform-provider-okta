resource "okta_zone_dynamic" "test" {
  type   = "DYNAMIC"
  name   = "testAcc_replace_with_uuid"
  status = "ACTIVE"
  usage  = "POLICY"
  asns   = ["2232"]

  locations {
    country = "AF"
    region  = "AF-BGL"
  }
}

data "okta_zone_dynamic" "test" {
  id = okta_zone_dynamic.test.id
}
