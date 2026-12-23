resource "okta_brand" "test" {
  name   = "testAcc-replace_with_uuid"
  locale = "en"
}

resource "okta_brand_sign_out_page" "test" {
  brand_id = okta_brand.test.id
  type     = "EXTERNALLY_HOSTED"
  url      = "https://example.com/signed-out"
}
