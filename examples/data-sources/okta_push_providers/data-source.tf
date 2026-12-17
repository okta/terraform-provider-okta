# List every push provider in the org.
data "okta_push_providers" "all" {}

# List only Firebase Cloud Messaging providers.
data "okta_push_providers" "fcm" {
  type = "FCM"
}

output "fcm_push_provider_ids" {
  value = [for p in data.okta_push_providers.fcm.items : p.id]
}
