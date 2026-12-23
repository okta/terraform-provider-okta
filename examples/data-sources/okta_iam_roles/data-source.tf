# List every custom admin role in the org.
data "okta_iam_roles" "example" {}

output "custom_role_labels" {
  value = [for r in data.okta_iam_roles.example.items : r.label]
}
