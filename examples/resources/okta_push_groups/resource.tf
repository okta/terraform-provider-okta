resource "okta_app_swa" "example" {
  app_links_json = jsonencode(
    {
      deelhr_link = true
    }
  )
  label                   = "Deel HR"
  preconfigured_app       = "deelhr"
  status                  = "ACTIVE"
  user_name_template_type = "BUILT_IN"
}

resource "okta_group" "engineering" {
  name = "Engineering"
}

resource "okta_group" "sales" {
  name = "Sales"
}

resource "okta_push_groups" "example" {
  app_id           = okta_app_swa.example.id
  source_group_ids = [okta_group.engineering.id, okta_group.sales.id]
}
