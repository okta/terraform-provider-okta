data "okta_group" "everyone" {
  name = "Everyone"
}

resource "okta_policy_signon" "example" {
  name        = "example"
  type        = "OKTA_SIGN_ON"
  status      = "ACTIVE"
  description = "Example"

  conditions {
    people {
      groups {
        include = [data.okta_group.everyone.id]
      }
    }
  }
}
