---
page_title: "Resource: okta_principal_rate_limits"
description: |-
  Manages an okta_principal_rate_limits resource.
---

# Resource: okta_principal_rate_limits

Manages an okta_principal_rate_limits resource.



## Argument Reference

The following arguments are supported:
- `principal_id` - (Required) The unique identifier of the principal.
- `principal_type` - (Required) The type of principal, either an API token or an OAuth 2.

## Attribute Reference

In addition to the arguments above, the following attributes are exported:

- `id` - The ID of the resource.
- `created_by` - The Okta user ID of the user who created the principle rate limit entity
- `default_concurrency_percentage` - The default percentage of a given concurrency limit threshold that the owning principal can consume
- `default_percentage` - The default percentage of a given rate limit threshold that the owning principal can consume
- `last_updated_by` - The Okta user ID of the user who last updated the principle rate limit entity
- `org_id` - The unique identifier of the Okta org

## Import

Import is supported using the following syntax:

```shell
terraform import okta_principal_rate_limits.example <principal_rate_limits_id>
```
