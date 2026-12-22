resource "okta_iam_role" "test" {
  label       = "testAcc_replace_with_uuid"
  description = "terraform acceptance test"
  permissions = ["okta.users.read"]
}

data "okta_iam_role" "test" {
  id = okta_iam_role.test.id
}
