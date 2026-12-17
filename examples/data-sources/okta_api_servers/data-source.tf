# List every API server in the org.
data "okta_api_servers" "all" {}

# Find API servers by display name (supports sw, co and eq) or by status.
data "okta_api_servers" "orders" {
  search = "metadata.displayName sw \"Orders\""
}

output "orders_api_server_urls" {
  value = [for s in data.okta_api_servers.orders.items : s.resource_url]
}
