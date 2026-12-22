# List every active API token in the org.
data "okta_api_tokens" "all" {}

# For example, the IDs of tokens that can be used from anywhere.
output "unrestricted_api_token_ids" {
  value = [
    for t in data.okta_api_tokens.all.items : t.id
    if try(t.network.connection, null) == "ANYWHERE"
  ]
}
