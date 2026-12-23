# Reads the org's existing A2A servers: the provider has no resource to register one.
data "okta_a2a_servers" "all" {
}

data "okta_a2a_servers" "search" {
  search = "resourceUrl eq \"https://authenctiate.com/token\""
}
