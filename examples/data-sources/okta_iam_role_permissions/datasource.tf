resource "okta_iam_role" "test" {
  label       = "testAcc_replace_with_uuid"
  description = "terraform acceptance test"
  permissions = ["okta.users.read"]

  lifecycle {
    ignore_changes = [permissions]
  }
}

resource "okta_iam_role_permission" "test" {
  role_id_or_label = okta_iam_role.test.id
  permission_type  = "okta.users.userprofile.manage"

  conditions {
    include = {
      "okta:ResourceAttribute/User/Profile" = ["city", "state"]
    }
  }
}

data "okta_iam_role_permissions" "test" {
  role_id_or_label = okta_iam_role.test.id

  depends_on = [okta_iam_role_permission.test]
}
