# Look up a global session (Okta sign-on) policy by its ID.
data "okta_policy_signon" "example" {
  id = "00p1a2b3c4d5e6f7g8h9"
}
