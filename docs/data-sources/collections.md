---
page_title: "Data Source: okta_collections"
description: |-
  Lists Okta Identity Governance resource collections.
---

# Data Source: okta_collections

Lists [collections](https://developer.okta.com/docs/api/iga/openapi/governance.api/tag/Collections/), optionally narrowed by a filter. The provider reads every page, so `collections` holds all matching collections.

## Example Usage

```terraform
# Every collection in the org.
data "okta_collections" "all" {}

# Collections whose name starts with "Sales", with their counts.
data "okta_collections" "sales" {
  filter         = "name sw \"Sales\""
  include_counts = true
}

# Collections that contain a given app.
data "okta_collections" "with_app" {
  filter = "resourceOrn eq \"orn:okta:idp:00o1example:apps:oidc_client:0oa1example\""
}

# Map collection names to IDs.
locals {
  collection_ids = { for c in data.okta_collections.all.collections : c.name => c.id }
}
```

## Schema

### Optional

- `filter` (String) A [filter](https://developer.okta.com/docs/api/#filter) expression passed to the API as is. `sw` and `co` are supported for `name`, and `eq` for `id`, `resourceOrn` and `principalOrn`, for example `name sw "Sales"`. Omit it to list every collection.
- `include_counts` (Boolean) Return `counts` for each collection. Defaults to `false`.

### Read-Only

- `collections` (List of Object) The collections, in the order the API returns them (see [below for nested schema](#nestedatt--collections)).
- `id` (String) Always `okta_collections`.

<a id="nestedatt--collections"></a>
### Nested Schema for `collections`

Read-Only:

- `counts` (Object) Resource and assignment counts. Set only when `include_counts` is `true` (see [below for nested schema](#nestedatt--collections--counts)).
- `created` (String) When the collection was created (RFC 3339).
- `created_by` (String) The ID of the user who created the collection.
- `description` (String) The collection description.
- `id` (String) The collection ID.
- `last_updated` (String) When the collection was last updated (RFC 3339).
- `last_updated_by` (String) The ID of the user who last updated the collection.
- `name` (String) The collection name.
- `orn` (String) The collection ORN.
- `principal_assignment` (Object) How the collection is assigned to the filtered principal. Set only when `filter` uses `principalOrn` (see [below for nested schema](#nestedatt--collections--principal_assignment)).
- `resource_relationship` (Object) How the filtered resource relates to the collection. Set only when `filter` uses `resourceOrn` (see [below for nested schema](#nestedatt--collections--resource_relationship)).

<a id="nestedatt--collections--counts"></a>
### Nested Schema for `collections.counts`

Read-Only:

- `principal_assignment_count` (Number) The number of principals the collection is assigned to.
- `resource_count` (Number) The number of resources in the collection.

<a id="nestedatt--collections--principal_assignment"></a>
### Nested Schema for `collections.principal_assignment`

Read-Only:

- `actor` (String) The flow that created the assignment, for example `API`.
- `assignment_type` (String) The assignment type, for example `INDIVIDUAL`.
- `expiration_time` (String) When the assignment expires (RFC 3339). Unset for indefinite access.
- `principal_orn` (String) The ORN of the filtered principal.

<a id="nestedatt--collections--resource_relationship"></a>
### Nested Schema for `collections.resource_relationship`

Read-Only:

- `added_to_collection_date` (String) When the resource was added to the collection (RFC 3339).
- `resource_orn` (String) The ORN of the filtered resource.
