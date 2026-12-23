resource "okta_iam_role" "test" {
  label       = "testAcc_replace_with_uuid"
  description = "terraform acceptance test"
  permissions = ["okta.users.read"]

  # Permissions are managed with okta_iam_role_permission after the role is created.
  lifecycle {
    ignore_changes = [permissions]
  }
}

resource "okta_iam_role_permission" "test" {
  role_id_or_label = okta_iam_role.test.id
  permission_type  = "okta.groups.read"
}
