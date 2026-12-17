# List every A2A server registered in the org.
data "okta_a2a_servers" "all" {}

# Find A2A servers by resource URL (supports sw, co and eq).
data "okta_a2a_servers" "by_url" {
  search = "resourceUrl sw \"https://agents.example.com\""
}

output "a2a_server_orns" {
  value = [for s in data.okta_a2a_servers.by_url.items : s.orn]
}
