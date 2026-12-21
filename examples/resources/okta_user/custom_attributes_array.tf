resource "okta_user_schema_property" "test" {
  index  = "customAttribute123_replace_with_uuid"
  title  = "terraform acceptance test"
  type   = "string"
  master = "PROFILE_MASTER"
}

resource "okta_user_schema_property" "test_array" {
  index      = "array123_replace_with_uuid"
  title      = "terraform acceptance test"
  type       = "array"
  array_type = "string"
  master     = "PROFILE_MASTER"
  depends_on = [okta_user_schema_property.test_number, okta_user_schema_property.test]
}

resource "okta_user_schema_property" "test_number" {
  index      = "number123_replace_with_uuid"
  title      = "terraform acceptance test"
  type       = "number"
  master     = "PROFILE_MASTER"
  depends_on = [okta_user_schema_property.test]
}

resource "okta_user" "test" {
  first_name = "TestAcc"
  last_name  = "Smith"
  login      = "testAcc-replace_with_uuid@example.com"
  email      = "testAcc-replace_with_uuid@example.com"

  custom_profile_attributes = <<JSON
  {
    "array123_replace_with_uuid": ["test"],
    "number123_replace_with_uuid": 1
  }
JSON

  depends_on = [okta_user_schema_property.test_array, okta_user_schema_property.test_number]
}
