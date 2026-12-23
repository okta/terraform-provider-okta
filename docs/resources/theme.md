---
page_title: "Resource: okta_theme"
description: |-
  Manages the theme of an Okta brand: colors and the variants used by the sign-in page, End-User Dashboard, error page, email templates and loading page.
---

# Resource: okta_theme

Manages the [Theme](https://developer.okta.com/docs/api/openapi/okta-management/management/tag/Themes/)
of an Okta brand: colors and the variants used by the sign-in page, End-User Dashboard, error page,
email templates and loading page.

Every brand has exactly one theme, created with the brand, so this resource never creates or deletes a theme.
Applying it replaces the theme's settings with the configured values. Destroying it only removes the theme from
Terraform state and leaves its current settings in place. Look up `theme_id` with the `okta_themes` data source.

~> **Note:** `logo`, `favicon` and `background_image` are read-only URLs. This resource does not upload or delete
theme images.

~> **Note:** Hex color attributes accept lowercase letters only, for example `#1662dd`. Okta stores colors in lowercase,
so an uppercase value fails on apply.

!> **BREAKING CHANGE**: This resource has been migrated to the Terraform Plugin Framework and Okta SDK v9, which introduces schema and state changes. The resource name is unchanged. Migration guide below.

## Breaking Changes

### 1. Resource Name Unchanged
The resource type remains `okta_theme`. No changes are required to your resource addressing (`resource "okta_theme" "example" { ... }`).

### 2. Schema Changes
The resource now mirrors the Okta Themes API contract with the following changes:
- `theme_id` is now **required** (previously optional; the theme ID was usually only known through import)
- `primary_color_hex`, `secondary_color_hex`, `sign_in_page_touch_point_variant`, `end_user_dashboard_touch_point_variant`, `error_page_touch_point_variant` and `email_template_touch_point_variant` are now **required** (previously optional)
- `logo`, `favicon` and `background_image` are now **read-only** and hold the image URLs (previously optional paths to local files that were uploaded to, or deleted from, the theme). This resource no longer uploads or deletes theme images
- `logo_url`, `favicon_url` and `background_image_url` have been removed; read `logo`, `favicon` and `background_image` instead
- `links` has been removed
- New optional attribute: `loading_page_touch_point_variant` (`OKTA_DEFAULT` or `NONE`)
- `primary_color_hex`, `primary_color_contrast_hex`, `secondary_color_hex` and `secondary_color_contrast_hex` accept lowercase hex only. The previous version accepted uppercase values but showed a diff on every plan; this version fails the apply instead

### 3. ID and State Changes
- `id` is now `<brand_id>/<theme_id>` (previously the bare theme ID). Anything referencing `okta_theme.<name>.id` gets a different value
- The previous version stored `theme_id` in state only when it was set in the configuration. Themes that were brought under management with `terraform import` have no `theme_id` in state, and this version cannot read them until they are imported again (see below)

### 4. Behavior Changes
- Applying the resource sends all configured settings to the theme straight away. Previously the first apply only read the theme, and settings were applied on the next update
- All required attributes are sent on every update, not only the ones that are set

## Migration Guide

**Before upgrading**, note the theme ID of each `okta_theme` resource. In the previous version it is the resource `id` (for example from `terraform state show okta_theme.example`). You can also look it up with the `okta_themes` data source.

Update your configuration to the new schema:

```terraform
# Old schema
resource "okta_theme" "example" {
  brand_id                               = okta_brand.example.id
  logo                                   = "path/to/logo.png"
  favicon                                = "path/to/favicon.png"
  background_image                       = "path/to/background.png"
  primary_color_hex                      = "#1662dd"
  secondary_color_hex                    = "#ebebed"
  sign_in_page_touch_point_variant       = "OKTA_DEFAULT"
  end_user_dashboard_touch_point_variant = "OKTA_DEFAULT"
  error_page_touch_point_variant         = "OKTA_DEFAULT"
  email_template_touch_point_variant     = "OKTA_DEFAULT"
}

output "logo_url" {
  value = okta_theme.example.logo_url
}

# New schema
data "okta_themes" "example" {
  brand_id = okta_brand.example.id
}

resource "okta_theme" "example" {
  brand_id                               = okta_brand.example.id
  theme_id                               = tolist(data.okta_themes.example.themes)[0].id
  primary_color_hex                      = "#1662dd"
  secondary_color_hex                    = "#ebebed"
  sign_in_page_touch_point_variant       = "OKTA_DEFAULT"
  end_user_dashboard_touch_point_variant = "OKTA_DEFAULT"
  error_page_touch_point_variant         = "OKTA_DEFAULT"
  email_template_touch_point_variant     = "OKTA_DEFAULT"
}

output "logo_url" {
  value = okta_theme.example.logo
}
```

- Add `theme_id`, either from the `okta_themes` data source as above or as the literal ID you noted
- Set all six required attributes. To keep a theme's current values, copy them from `terraform state show okta_theme.example` before upgrading
- Write all hex colors in lowercase, for example `#1662dd` rather than `#1662DD`
- Remove `logo`, `favicon` and `background_image` from your configuration. Theme images are no longer managed by this resource; any images already uploaded stay on the theme
- Replace references to `logo_url`, `favicon_url` and `background_image_url` with `logo`, `favicon` and `background_image`, and remove references to `links`
- Update anything that uses `okta_theme.<name>.id` as a theme ID to use `theme_id` instead

Then run `terraform plan`. If `theme_id` was set in your previous configuration, no state changes are needed: the plan updates `id` to `<brand_id>/<theme_id>` and shows no changes, or an in-place update if your configuration differs from the theme's current settings.

If the theme was originally imported with `terraform import`, the plan fails with `Error reading theme`, because the previous version did not store `theme_id` in state. Replace the old state entry with a fresh import (import uses the same `<brand_id>/<theme_id>` format as before), then run `terraform plan` again:
```shell
terraform state rm okta_theme.example
terraform import okta_theme.example <brand_id>/<theme_id>
```

## Example Usage

```terraform
# Each brand has exactly one theme; look up its ID with the okta_themes data source.
# There is no delete endpoint for a theme: destroying this resource only removes it from
# Terraform state and leaves the theme's current settings in place.
data "okta_themes" "example" {
  brand_id = "<brand_id>"
}

resource "okta_theme" "example" {
  brand_id                               = "<brand_id>"
  theme_id                               = tolist(data.okta_themes.example.themes)[0].id
  primary_color_hex                      = "#1662dd"
  secondary_color_hex                    = "#ebebed"
  sign_in_page_touch_point_variant       = "BACKGROUND_SECONDARY_COLOR"
  end_user_dashboard_touch_point_variant = "FULL_THEME"
  error_page_touch_point_variant         = "BACKGROUND_SECONDARY_COLOR"
  email_template_touch_point_variant     = "FULL_THEME"
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `brand_id` (String) The ID of the brand
- `email_template_touch_point_variant` (String) Variant for email templates.
- `end_user_dashboard_touch_point_variant` (String) Variant for the Okta End-User Dashboard.
- `error_page_touch_point_variant` (String) Variant for the error page.
- `primary_color_hex` (String) Primary color hex code. Use lowercase letters only (for example `#1662dd`). Okta stores colors in lowercase, so an uppercase value fails on apply with `Provider produced inconsistent result after apply`.
- `secondary_color_hex` (String) Secondary color hex code. Use lowercase letters only (for example `#1662dd`). Okta stores colors in lowercase, so an uppercase value fails on apply with `Provider produced inconsistent result after apply`.
- `sign_in_page_touch_point_variant` (String) Variant for the Okta sign-in page.
- `theme_id` (String) The ID of the theme

### Optional

- `loading_page_touch_point_variant` (String) Variant for the Okta loading page.
- `primary_color_contrast_hex` (String) Primary color contrast hex code. Use lowercase letters only (for example `#1662dd`). Okta stores colors in lowercase, so an uppercase value fails on apply with `Provider produced inconsistent result after apply`.
- `secondary_color_contrast_hex` (String) Secondary color contrast hex code. Use lowercase letters only (for example `#1662dd`). Okta stores colors in lowercase, so an uppercase value fails on apply with `Provider produced inconsistent result after apply`.

### Read-Only

- `background_image` (String) BackgroundImage
- `favicon` (String) Favicon
- `id` (String) The unique identifier for the resource.
- `logo` (String) Logo

[Variants for the Okta sign-in page](https://developer.okta.com/docs/api/openapi/okta-management/management/tag/Themes/) (`sign_in_page_touch_point_variant`):

| Enum Value  |  Description  |
| ----------- | ------------- |
| OKTA_DEFAULT | Uses the Okta logo and favicon with no background image. Uses the Okta colors on the Okta sign-in page. |
| BACKGROUND_SECONDARY_COLOR | Uses the logo and favicon from the theme. Uses `secondary_color_hex` as the background color for the Okta sign-in page. |
| BACKGROUND_IMAGE | Uses the logo, favicon, and background image from the theme. |

Variants for the Okta End-User Dashboard (`end_user_dashboard_touch_point_variant`):

| Enum Value  | Description   |
| ----------- | ------------- |
| OKTA_DEFAULT | Uses the Okta logo and favicon with a white background color for the logo and the side navigation bar background color. |
| WHITE_LOGO_BACKGROUND | Uses the logo from the theme with a white background color for the logo, uses the favicon from the theme, and uses `primary_color_hex` for the side navigation bar background color. |
| FULL_THEME | Uses the logo from the theme, `primary_color_hex` for the logo and the side navigation bar background color, and uses the favicon from the theme. |
| LOGO_ON_FULL_WHITE_BACKGROUND | Uses the logo from the theme, a white background color for the logo and the side navigation bar background color, and uses the favicon from the theme. |

Other variants:

| Attribute | Enum Values |
| --------- | ----------- |
| `error_page_touch_point_variant` | `OKTA_DEFAULT`, `BACKGROUND_SECONDARY_COLOR`, `BACKGROUND_IMAGE` |
| `email_template_touch_point_variant` | `OKTA_DEFAULT`, `FULL_THEME` |
| `loading_page_touch_point_variant` | `OKTA_DEFAULT`, `NONE` |

## Import

Import is supported using the following syntax:

```shell
terraform import okta_theme.example <brand_id>/<theme_id>
```
