resource "okta_authenticator" "email" {
  name   = "Email"
  key    = "okta_email"
  status = "ACTIVE"
  settings = jsonencode({
    allowedFor             = "any"
    tokenLifetimeInMinutes = 20
  })
}
