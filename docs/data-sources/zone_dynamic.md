---
page_title: "Data Source: okta_zone_dynamic"
description: |-
  Gets an Okta Dynamic Network Zone by ID.
---

# Data Source: okta_zone_dynamic

Gets an Okta Dynamic [Network Zone](https://developer.okta.com/docs/api/openapi/okta-management/management/tag/NetworkZone/) by ID. Fails if the zone with that ID isn't a `DYNAMIC` zone.

## Example Usage

```terraform
data "okta_zone_dynamic" "example" {
  id = "nzowc1U5Jh5xuAK0o0g3"
}

output "zone_dynamic_name" {
  value = data.okta_zone_dynamic.example.name
}
```

## Schema

### Required

- `id` (String) The ID of the Network Zone.

### Read-Only

- `name` (String) Unique name for this Network Zone.
- `status` (String) Network Zone status: `ACTIVE` or `INACTIVE`.
- `usage` (String) The usage of the Network Zone: `POLICY` or `BLOCKLIST`.
- `system` (Boolean) `true` for a system Network Zone, `false` for a custom zone.
- `proxy_type` (String) The proxy type used for the zone: `Any`, `Tor`, `NotTorAnonymizer`, or empty.
- `asns` (List of String) The ASNs for the zone.
- `locations` (List of String) The geolocations for the zone.
- `created` (String) Timestamp when the zone was created (RFC 3339).
- `last_updated` (String) Timestamp when the zone was last modified (RFC 3339).
