data "okta_api_tokens" "test" {
}

# Cross-check the list against the single-token read: the first listed token must exist and match.
data "okta_api_token" "first" {
  id = data.okta_api_tokens.test.items[0].id
}
