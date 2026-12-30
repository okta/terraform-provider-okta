---
page_title: "Resource: okta_link_definition"
description: |-
  Manages the creation and removal of Okta linked object definitions.
---

# Resource: okta_link_definition

Manages the creation and removal of [linked object definitions](https://developer.okta.com/docs/api/openapi/okta-management/management/tag/LinkedObject/).

Users have relationships to each other, like manager and subordinate or customer and sales representative. A link
definition describes such a relationship as a `primary` link and an `associated` link. If you remove a link definition,
links based on that definition are unavailable.

~> **Note:** Link definitions are immutable. The Okta API has no update operation, so changing any attribute replaces
the link definition: Terraform deletes it and creates a new one. Links based on the deleted definition are unavailable
until the definition is recreated.

~> **Note:** Okta ignores parallel calls that create or delete link definitions. When you create or destroy several
link definitions in one run, apply with `-parallelism=1`.

~> **Note:** Links reappear if you recreate the definition. However, Okta is likely to change this behavior so that
links don't reappear. Don't rely on this behavior in production environments.

!> **BREAKING CHANGE**: This resource has been migrated to the Terraform Plugin Framework and Okta SDK v9, which introduces schema changes. The resource name is unchanged. Migration guide below.

!> **WARNING — possible data loss when upgrading:** State written by the previous provider version is not upgraded automatically. If you upgrade and run `terraform apply` without following the [migration guide](#migration-guide), Terraform **deletes and recreates** every `okta_link_definition`, and all links (for example manager/subordinate relationships) based on those definitions become unavailable. Complete the state migration steps below before your first apply on the new version.

## Breaking Changes

### 1. Resource Name Unchanged
The resource type remains `okta_link_definition`. No changes are required to your resource addressing (`resource "okta_link_definition" "example" { ... }`).

### 2. Schema Changes
The resource now mirrors the Okta Linked Objects API contract with the following changes:
- `primary_name`, `primary_title` and `primary_description` have moved to the `primary` block as `primary.name`, `primary.title` and `primary.description`
- `associated_name`, `associated_title` and `associated_description` have moved to the `associated` block as `associated.name`, `associated.title` and `associated.description`
- New attributes `primary.type` and `associated.type`. The previous version always sent `USER`; set `type = "USER"` in both blocks
- All attributes are now **optional** in the schema (previously required). The Okta API still requires all of them, so set every attribute in both blocks

### 3. Behavior Changes
- Every attribute still forces a replacement when it changes, as before
- Create and delete calls are no longer serialized inside the provider. Use `-parallelism=1` when creating or destroying several link definitions at once
- The resource ID is unchanged: it is still the API name of the primary link

## Migration Guide

Update your configuration to the new block syntax:

```terraform
# Old schema
resource "okta_link_definition" "example" {
  primary_name           = "emperor"
  primary_title          = "Emperor"
  primary_description    = "Hereditary ruler of the Imperium and the Known Universe"
  associated_name        = "sardaukar"
  associated_title       = "Sardaukar"
  associated_description = "Elite military force member"
}

# New schema
resource "okta_link_definition" "example" {
  primary {
    name        = "emperor"
    title       = "Emperor"
    description = "Hereditary ruler of the Imperium and the Known Universe"
    type        = "USER"
  }
  associated {
    name        = "sardaukar"
    title       = "Sardaukar"
    description = "Elite military force member"
    type        = "USER"
  }
}
```

- Move each `primary_*` attribute into the `primary` block and each `associated_*` attribute into the `associated` block, dropping the prefix
- Add `type = "USER"` to both blocks
- Keep the values exactly as they are. Changing a value replaces the link definition
- Replace references to `okta_link_definition.<name>.primary_name` (for example in `okta_link_value.primary_name`) with `okta_link_definition.<name>.primary.name`, and likewise for the other attributes

### Migrating existing state

The state written by the previous version has no `primary` or `associated` blocks, so without the steps below the plan shows every link definition being **replaced** (deleted and recreated). **Don't apply that plan**: replacing a link definition makes every link based on it unavailable.

For each `okta_link_definition` in your state, replace the old state entry with a fresh import (the import ID is still the primary link's API name):

1. Upgrade the provider and update your configuration to the new block syntax as shown above.
2. Remove the old state entry and import the existing definition:
   ```shell
   terraform state rm okta_link_definition.example
   terraform import okta_link_definition.example <primary_name>
   ```
   For resources created with `count` or `for_each`, use the full address, for example `'okta_link_definition.example["emperor"]'`.
3. Run `terraform plan` and confirm it shows **no changes** for any `okta_link_definition`. If the plan still shows a replacement, check that every value in your configuration (including `type = "USER"`) matches the existing definition before you apply.

On Terraform 1.5 or later you can use an `import` block instead of `terraform import`, after running `terraform state rm`:
```terraform
import {
  to = okta_link_definition.example
  id = "emperor"
}
```

## Example Usage

```terraform
resource "okta_link_definition" "example" {
  primary {
    name        = "emperor"
    title       = "Emperor"
    description = "Hereditary ruler of the Imperium and the Known Universe"
    type        = "USER"
  }
  associated {
    name        = "sardaukar"
    title       = "Sardaukar"
    description = "Elite military force member"
    type        = "USER"
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `associated` (Block, Optional) Associated (see [below for nested schema](#nestedblock--associated))
- `primary` (Block, Optional) Primary (see [below for nested schema](#nestedblock--primary))

### Read-Only

- `id` (String) The unique identifier for the resource.

<a id="nestedblock--associated"></a>
### Nested Schema for `associated`

Optional:

- `description` (String) Description of the `primary` or the `associated` relationship
- `name` (String) API name of the `primary` or the `associated` link.
- `title` (String) Display name of the `primary` or the `associated` link
- `type` (String) The object type for this relationship


<a id="nestedblock--primary"></a>
### Nested Schema for `primary`

Optional:

- `description` (String) Description of the `primary` or the `associated` relationship
- `name` (String) API name of the `primary` or the `associated` link.
- `title` (String) Display name of the `primary` or the `associated` link
- `type` (String) The object type for this relationship

## Import

Import is supported using the following syntax:

```shell
terraform import okta_link_definition.example <primary_name>
```
