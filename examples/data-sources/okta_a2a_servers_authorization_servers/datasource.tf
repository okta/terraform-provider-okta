# Links an authorization server to the org's existing A2A server (the provider has no resource to
# register an A2A server), then lists the A2A server's authorization servers.
resource "okta_a2a_servers_authorization_server" "test" {
  a2a_server_id = "wlpu37lfb7LQOikYDao5"
  orn           = "orn:okta:idp:00otxk5i5T0Rk59Z3ao5:authorization_servers:ausu6ayw5WeizA26Vao5"
}

# depends_on: nothing in the arguments references the link, so order the list reads after it.
data "okta_a2a_servers_authorization_servers" "all" {
  a2a_server_id = "wlpu37lfb7LQOikYDao5"
  depends_on    = [okta_a2a_servers_authorization_server.test]
}

data "okta_a2a_servers_authorization_servers" "active" {
  a2a_server_id = "wlpu37lfb7LQOikYDao5"
  filter        = "status eq \"ACTIVE\""
  depends_on    = [okta_a2a_servers_authorization_server.test]
}
