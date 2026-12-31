# List every profile mapping in the org.
data "okta_mappings" "all" {}

# List only the mappings whose source is a given user type or app instance.
data "okta_mappings" "from_source" {
  source_id = "0oa1234567890abcdefg"
}
