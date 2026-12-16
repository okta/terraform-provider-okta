# Agent pools are provisioned out-of-band (by installing a directory agent), so no okta_* resource
# can create one. Read the org's existing pools and target the "aditya2.com" AD pool by name; update
# settings are not supported for every pool type (e.g. RADIUS/OPP pools are rejected with 400), and
# the other AD pool in the test org ("aditya.com") returns 404 "Resource not found: AD (Artifact)".
data "okta_agent_pool" "test" {
}

locals {
  ad_pool = [for p in data.okta_agent_pool.test.items : p if p.type == "AD" && p.name == "aditya2.com"][0]
}

resource "okta_agent_pools_updates_setting" "test" {
  pool_id           = local.ad_pool.id
  agent_type        = local.ad_pool.type
  continue_on_error = false
}
