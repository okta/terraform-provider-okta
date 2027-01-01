data "okta_group" "all" {
  name = "Everyone"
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

resource "okta_policy_rule_signon" "test_NEITHER" {
  policy_id = okta_policy_signon.test.id
  name      = "test_policy_NEITHER"
  status    = "ACTIVE"
}
