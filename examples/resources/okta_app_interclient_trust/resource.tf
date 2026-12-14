# Allow the "allowed" app to request interclient tokens for the "target" app.
resource "okta_app_interclient_trust" "example" {
  app_id         = "<target_app_id>"
  allowed_app_id = "<allowed_app_id>"
}
