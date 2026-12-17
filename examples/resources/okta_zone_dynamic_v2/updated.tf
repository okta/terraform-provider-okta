resource "okta_zone_dynamic_v2" "test" {
  type   = "DYNAMIC_V2"
  name   = "testAcc_replace_with_uuid_updated"
  status = "INACTIVE"
  usage  = "POLICY"

  asns {
    include = ["2232"]
  }

  ip_service_categories {
    include = ["ALL_ANONYMIZERS"]
  }

  locations {
    include {
      country = "AF"
      region  = "AF-BGL"
    }
  }
}
