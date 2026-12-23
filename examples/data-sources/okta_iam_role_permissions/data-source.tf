# List the permissions of a custom admin role, by role id or label.
data "okta_iam_role_permissions" "example" {
  role_id_or_label = "cr0123456789abcdefgh"
}

output "permission_labels" {
  value = [for p in data.okta_iam_role_permissions.example.items : p.label]
}
