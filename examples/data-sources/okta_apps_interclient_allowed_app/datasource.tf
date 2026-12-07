resource "okta_app_oauth" "target" {
  label                      = "testAcc_replace_with_uuid_target"
  type                       = "web"
  grant_types                = ["authorization_code"]
  redirect_uris              = ["https://example.com/callback"]
  response_types             = ["code"]
  token_endpoint_auth_method = "client_secret_basic"
}

resource "okta_app_oauth" "allowed" {
  label                      = "testAcc_replace_with_uuid_allowed"
  type                       = "web"
  grant_types                = ["authorization_code"]
  redirect_uris              = ["https://example.com/callback"]
  response_types             = ["code"]
  token_endpoint_auth_method = "client_secret_basic"
}
resource "okta_app_interclient_trust" "test" {
  app_id         = okta_app_oauth.target.id
  allowed_app_id = okta_app_oauth.allowed.id
}

data "okta_apps_interclient_allowed_app" "test" {
  app_id     = okta_app_oauth.target.id
  depends_on = [okta_app_interclient_trust.test]
}
