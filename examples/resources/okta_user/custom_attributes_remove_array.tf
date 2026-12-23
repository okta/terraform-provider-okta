resource "okta_user_schema_property" "test" {
  index  = "customAttribute123_replace_with_uuid"
  title  = "terraform acceptance test"
  type   = "string"
  master = "PROFILE_MASTER"
}

resource "okta_user" "test" {
  first_name = "TestAcc"
  last_name  = "Smith"
  login      = "testAcc-replace_with_uuid@example.com"
  email      = "testAcc-replace_with_uuid@example.com"

  depends_on = [okta_user_schema_property.test]
}
