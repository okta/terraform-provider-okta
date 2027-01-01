data "okta_group" "all" {
  name = "Everyone"
}

resource "okta_user" "test" {
  first_name = "TestAcc"
  last_name  = "Smith"
  email      = "testAcc_replace_with_uuid@gmail.com"
  login      = "testAcc_replace_with_uuid@gmail.com"
}

resource "okta_policy_signon" "test" {
  type        = "OKTA_SIGN_ON"
  name        = "testAcc_replace_with_uuid"
  status      = "ACTIVE"
  description = "Terraform Acceptance Test SignOn Policy"
  conditions {
    people {
      groups {
        include = [data.okta_group.all.id]
      }
    }
  }
}

resource "okta_policy_rule_signon" "test" {
  policy_id          = okta_policy_signon.test.id
  name               = "testAcc_replace_with_uuid"
  status             = "INACTIVE"
  access             = "DENY"
  session_idle       = 240
  session_lifetime   = 240
  session_persistent = false
  users_excluded     = [okta_user.test.id]
}
