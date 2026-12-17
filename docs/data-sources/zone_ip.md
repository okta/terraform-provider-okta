---
page_title: "Data Source: okta_zone_ip"
description: |-
  Gets an Okta IP Network Zone by ID.
---

# Data Source: okta_zone_ip

Gets an Okta IP [Network Zone](https://developer.okta.com/docs/api/openapi/okta-management/management/tag/NetworkZone/) by ID. Fails if the zone with that ID isn't an `IP` zone.

## Example Usage

```terraform
data "okta_zone_ip" "example" {
  id = "nzowc1U5Jh5xuAK0o0g3"
}

output "zone_ip_status" {
  value = data.okta_zone_ip.example.status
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
- `use_as_exempt_list` (Boolean) Whether the zone's IPs are allowed through the blocklist (only meaningful for `DefaultExemptIpZone`).
- `gateways` (List of String) The gateway IP addresses (range or CIDR form).
- `proxies` (List of String) The trusted proxy IP addresses (range or CIDR form).
- `created` (String) Timestamp when the zone was created (RFC 3339).
- `last_updated` (String) Timestamp when the zone was last modified (RFC 3339).
