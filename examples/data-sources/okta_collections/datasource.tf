resource "okta_collection" "first" {
  name        = "testAcc-ds-collections-a-replace_with_uuid"
  description = "First collection read by the collections data source test"
}

resource "okta_collection" "second" {
  name        = "testAcc-ds-collections-b-replace_with_uuid"
  description = "Second collection read by the collections data source test"
}

# Narrowed to the collections created above, so the test does not depend on the rest of the org.
data "okta_collections" "test" {
  filter         = "name sw \"testAcc-ds-collections-\""
  include_counts = true

  depends_on = [okta_collection.first, okta_collection.second]
}

data "okta_collections" "by_id" {
  filter = "id eq \"${okta_collection.first.id}\""
}
