resource "okta_link_definition" "test" {
  primary {
    name        = "testAcc_replace_with_uuid"
    title       = "Manager"
    description = "Manager link property"
    type        = "USER"
  }
  associated {
    name        = "testAcc_subordinate"
    title       = "Subordinate"
    description = "Subordinate link property"
    type        = "USER"
  }
}

resource "okta_user" "test" {
  count      = 5
  first_name = "TestAcc"
  last_name  = "Smith"
  login      = "testAcc_${count.index}@example.com"
  email      = "testAcc_${count.index}@example.com"
}

resource "okta_link_value" "test" {
  primary_name    = okta_link_definition.test.primary.name
  primary_user_id = okta_user.test[0].id
  associated_user_ids = [
    okta_user.test[1].id,
    okta_user.test[2].id,
    okta_user.test[3].id,
    okta_user.test[4].id,
  ]
}