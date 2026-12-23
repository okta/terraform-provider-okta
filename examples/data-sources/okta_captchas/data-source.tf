# List every CAPTCHA instance in the org.
data "okta_captchas" "all" {}

output "captcha_ids" {
  value = [for c in data.okta_captchas.all.items : c.id]
}
