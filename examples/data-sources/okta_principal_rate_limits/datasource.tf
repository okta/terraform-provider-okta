resource "okta_app_oauth" "test" {
  label          = "testAcc_replace_with_uuid"
  type           = "web"
  grant_types    = ["authorization_code"]
  response_types = ["code"]
  redirect_uris  = ["http://d.com/"]
}

resource "okta_principal_rate_limits" "test" {
  principal_id   = okta_app_oauth.test.client_id
  principal_type = "OAUTH_CLIENT"
}

data "okta_principal_rate_limits" "test" {
  id = okta_principal_rate_limits.test.id
}
