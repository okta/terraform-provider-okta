resource "okta_link_definition" "example" {
  primary {
    name        = "emperor"
    title       = "Emperor"
    description = "Hereditary ruler of the Imperium and the Known Universe"
    type        = "USER"
  }
  associated {
    name        = "sardaukar"
    title       = "Sardaukar"
    description = "Elite military force member"
    type        = "USER"
  }
}
