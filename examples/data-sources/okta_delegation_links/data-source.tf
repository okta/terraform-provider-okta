# List the delegation links to a resource. A filter is required.
data "okta_delegation_links" "to_agent" {
  filter = "to.resourceOrn eq \"orn:okta:directory:00o123456789abcdefgh:workload-principals:ai-agents:wlp123456789abcdefgh\""
}

output "delegation_link_ids" {
  value = [for l in data.okta_delegation_links.to_agent.items : l.id]
}
