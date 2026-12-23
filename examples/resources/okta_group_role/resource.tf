resource "okta_group_role" "example" {
  group_id  = "<group id>"
  role_type = "READ_ONLY_ADMIN"
}

// Example for CUSTOM role
resource "okta_group" "test" {
  name        = "testAcc_replace_with_uuid"
  description = "testing"
}

resource "okta_resource_set" "test" {
  label       = "test"
  description = "testing, testing"
  resources = [
    format("%s/api/v1/users", "https://tien-oie-2023-26-26.oktapreview.com"),
  ]
}

resource "okta_iam_role" "test" {
  label       = "testt"
  description = "testing, testing"
  permissions = ["okta.apps.assignment.manage", "okta.users.manage", "okta.apps.manage"]

  # Permissions are only set when the role is created.
  lifecycle {
    ignore_changes = [permissions]
  }
}

resource "okta_group_role" "test" {
  group_id        = okta_group.test.id
  role_id         = okta_iam_role.test.id
  resource_set_id = okta_resource_set.test.id
  role_type       = "CUSTOM"
}
