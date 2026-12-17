resource "okta_zone_dynamic_v2" "test" {
  type   = "DYNAMIC_V2"
  name   = "testAcc_replace_with_uuid"
  status = "ACTIVE"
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

data "okta_zone_dynamic_v2" "test" {
  id = okta_zone_dynamic_v2.test.id
}
