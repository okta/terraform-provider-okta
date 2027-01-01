resource "okta_policy_signon" "test" {
  name        = "testAcc_replace_with_uuid"
  type        = "OKTA_SIGN_ON"
  status      = "INACTIVE"
  description = "Terraform Acceptance Test SignOn Policy Updated"
}
