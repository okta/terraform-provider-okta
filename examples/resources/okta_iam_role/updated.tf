resource "okta_iam_role" "test" {
  label       = "testAcc_replace_with_uuid"
  description = "terraform acceptance test updated"
  permissions = ["okta.users.read"]
}
