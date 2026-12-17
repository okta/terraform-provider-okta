resource "okta_zone_dynamic" "test" {
  type   = "DYNAMIC"
  name   = "testAcc_replace_with_uuid_updated"
  status = "INACTIVE"
  usage  = "POLICY"
  asns   = ["2232"]

  locations {
    country = "AF"
    region  = "AF-BGL"
  }
}
