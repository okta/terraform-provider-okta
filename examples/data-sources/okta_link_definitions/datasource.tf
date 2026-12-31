resource "okta_link_definition" "test" {
  primary {
    name  = "testAcc_manager_replace_with_uuid"
    title = "Manager"
    type  = "USER"
  }
  associated {
    name  = "testAcc_subordinate_replace_with_uuid"
    title = "Subordinate"
    type  = "USER"
  }
}

data "okta_link_definitions" "test" {
  depends_on = [okta_link_definition.test]
}
