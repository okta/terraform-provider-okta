---
page_title: "Data Source: okta_zone_dynamic_v2"
description: |-
  Gets an Okta Enhanced Dynamic Network Zone by ID.
---

# Data Source: okta_zone_dynamic_v2

Gets an Okta Enhanced Dynamic [Network Zone](https://developer.okta.com/docs/api/openapi/okta-management/management/tag/NetworkZone/) (`DYNAMIC_V2`) by ID. Fails if the zone with that ID isn't a `DYNAMIC_V2` zone.

## Example Usage

```terraform
data "okta_zone_dynamic_v2" "example" {
  id = "nzowc1U5Jh5xuAK0o0g3"
}

output "zone_included_ip_services" {
  value = data.okta_zone_dynamic_v2.example.ip_service_categories.include
}
```

## Schema

### Required

- `id` (String) The ID of the Network Zone.

### Read-Only

- `name` (String) Unique name for this Network Zone.
- `status` (String) Network Zone status: `ACTIVE` or `INACTIVE`.
- `usage` (String) The usage of the Network Zone: `POLICY` or `BLOCKLIST`.
- `system` (Boolean) `true` for a system Network Zone (for example `DefaultEnhancedDynamicZone`), `false` for a custom zone.
- `created` (String) Timestamp when the zone was created (RFC 3339).
- `last_updated` (String) Timestamp when the zone was last modified (RFC 3339).
- `asns` (Object) The ASNs included or excluded. (see [below for nested schema](#nestedatt--asns))
- `ip_service_categories` (Object) The IP service categories included or excluded. (see [below for nested schema](#nestedatt--ip_service_categories))
- `locations` (Object) The geolocations included or excluded. (see [below for nested schema](#nestedatt--locations))

<a id="nestedatt--asns"></a>
### Nested Schema for `asns`

- `include` (List of String) ASNs included.
- `exclude` (List of String) ASNs excluded.

<a id="nestedatt--ip_service_categories"></a>
### Nested Schema for `ip_service_categories`

- `include` (List of String) IP service categories included.
- `exclude` (List of String) IP service categories excluded.

<a id="nestedatt--locations"></a>
### Nested Schema for `locations`

- `include` (List of String) Geolocations included, each a JSON-encoded object such as `{"country":"AF","region":"AF-BGL"}`.
- `exclude` (List of String) Geolocations excluded, in the same JSON-encoded form.
