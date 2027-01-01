resource "okta_policy_signon" "test" {
  name        = "testAcc_replace_with_uuid"
  type        = "OKTA_SIGN_ON"
  description = "Terraform Acceptance Test SignOn Policy"
}

data "okta_policy_signon" "test" {
  id = okta_policy_signon.test.id
}
