resource "okta_user_schema_property" "test" {
  index  = "customAttribute123_replace_with_uuid"
  title  = "terraform acceptance test"
  type   = "string"
  master = "PROFILE_MASTER"
}

resource "okta_user_schema_property" "test2" {
  index      = "customAttribute1234_replace_with_uuid"
  title      = "terraform acceptance test"
  type       = "string"
  master     = "PROFILE_MASTER"
  depends_on = [okta_user_schema_property.test]
}

resource "okta_user" "test" {
  first_name = "TestAcc"
  last_name  = "Smith"
  login      = "testAcc-replace_with_uuid@example.com"
  email      = "testAcc-replace_with_uuid@example.com"

  custom_profile_attributes_to_ignore = ["customAttribute123_replace_with_uuid"]
  custom_profile_attributes           = <<JSON
  {
    "customAttribute1234_replace_with_uuid": "testing-custom-attribute"
  }
JSON

  depends_on = [okta_user_schema_property.test, okta_user_schema_property.test2]
}
