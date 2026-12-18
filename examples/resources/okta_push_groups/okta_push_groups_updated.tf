resource "okta_app_swa" "test" {
  app_links_json = jsonencode(
    {
      deelhr_link = true
    }
  )
  label                   = "testAcc_replace_with_uuid"
  preconfigured_app       = "deelhr"
  status                  = "ACTIVE"
  user_name_template_type = "BUILT_IN"
}

resource "okta_group" "one" {
  name = "testAcc_replace_with_uuid_one"
}

resource "okta_group" "two" {
  name = "testAcc_replace_with_uuid_two"
}

resource "okta_group" "three" {
  name = "testAcc_replace_with_uuid_three"
}

resource "okta_push_groups" "test" {
  app_id                         = okta_app_swa.test.id
  source_group_ids               = [okta_group.two.id, okta_group.three.id]
  delete_target_group_on_destroy = false
}

data "okta_push_groups" "test" {
  app_id = okta_app_swa.test.id

  depends_on = [okta_push_groups.test]
}
