resource "okta_delegation_link" "test" {
  from {
    type       = "OKTA_AUTHORIZATION_SERVER"
    client_orn = "orn:okta:idp:00otxk5i5T0Rk59Z3ao5:apps:office365:0oautxdhNWOdr5J9qao5"
    token_type = "ACCESS_TOKEN"
  }

  to {
    resource_orn = "orn:okta:directory:00otxk5i5T0Rk59Z3ao5:workload-principals:mcp:wlputxd97zgaV8w5Rao5"
  }
}

# filter is required: at least one of to.resourceOrn, from.clientOrn or from.clientType.
data "okta_delegation_links" "to_resource" {
  filter     = "to.resourceOrn eq \"orn:okta:directory:00otxk5i5T0Rk59Z3ao5:workload-principals:mcp:wlputxd97zgaV8w5Rao5\""
  depends_on = [okta_delegation_link.test]
}

data "okta_delegation_links" "from_client" {
  filter     = "from.clientOrn eq \"orn:okta:idp:00otxk5i5T0Rk59Z3ao5:apps:office365:0oautxdhNWOdr5J9qao5\""
  depends_on = [okta_delegation_link.test]
}
