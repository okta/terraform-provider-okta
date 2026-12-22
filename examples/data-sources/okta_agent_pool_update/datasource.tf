# Agent pools can't be created via Terraform; they're provisioned by installing a directory agent.
# Targets the "aditya2.com" AD pool by name; the other AD pool in the test org ("aditya.com")
# returns 404 "Resource not found: AD (Artifact)" from the updates API.
data "okta_agent_pool" "pools" {
}

locals {
  ad_pool_id = [for p in data.okta_agent_pool.pools.items : p.id if p.type == "AD" && p.name == "aditya2.com"][0]
}

resource "okta_agent_pool_update" "test" {
  name          = "testAcc_replace_with_uuid"
  agent_type    = "AD"
  notify_admins = true
  pool_id       = local.ad_pool_id
  agents {
    id      = "a53sm2us5z5Vyg5nb1d7" # EC2AMAZ-EP3O6VQ, the only agent in aditya2.com
    pool_id = local.ad_pool_id
  }

  schedule {
    cron     = "0 3 * * WED"
    timezone = "Asia/Calcutta"
    delay    = 0
    duration = 1020
  }
}

data "okta_agent_pool_update" "example" {
  id      = okta_agent_pool_update.test.id
  pool_id = okta_agent_pool_update.test.pool_id
}
