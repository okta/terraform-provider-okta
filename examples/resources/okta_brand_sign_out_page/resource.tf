# Send users to your own page after they sign out of this brand. Destroying the
# resource restores Okta's hosted sign-out page (type OKTA_DEFAULT).
resource "okta_brand_sign_out_page" "example" {
  brand_id = "<brand_id>"
  type     = "EXTERNALLY_HOSTED"
  url      = "https://example.com/signed-out"
}
