---
page_title: "Resource: okta_zone_ip"
description: |-
  Manages an Okta IP Network Zone.
---

# Resource: okta_zone_ip

Manages an Okta IP [Network Zone](https://developer.okta.com/docs/api/openapi/okta-management/management/tag/NetworkZone/). An IP zone is a list of gateway IP addresses (and optional trusted proxy IP addresses) that you can reference from policies, or use as a blocklist.

## Example Usage

```terraform
resource "okta_zone_ip" "example" {
  type   = "IP"
  name   = "Office network"
  status = "ACTIVE"
  usage  = "POLICY"

  gateways {
    type  = "CIDR"
    value = "1.2.3.4/24"
  }

  gateways {
    type  = "RANGE"
    value = "5.6.7.8-5.6.7.20"
  }

  proxies {
    type  = "RANGE"
    value = "2.3.4.5-2.3.4.15"
  }
}
```

## Schema

### Required

- `type` (String) The Network Zone type. Must be `IP`. Changing this forces a new resource.
- `name` (String) Unique name for this Network Zone.

### Optional

- `status` (String) Network Zone status: `ACTIVE` or `INACTIVE`. When set, Okta activates or deactivates the zone after create and whenever the value changes.
- `usage` (String) The usage of the Network Zone: `POLICY` or `BLOCKLIST`.
- `use_as_exempt_list` (Boolean) Set to `true` when updating the `DefaultExemptIpZone` system zone to allow its IPs through the blocklist. Only accepted by the replace (update) endpoint.
- `gateways` (Block List) The IP addresses (range or CIDR form) for the zone. Up to 150 entries for admin-created zones, 1000 for blocklist zones and 5000 for the default system IP zone. (see [below for nested schema](#nestedblock--gateways))
- `proxies` (Block List) The IP addresses (range or CIDR form) allowed to forward a request from gateway addresses. Up to 150 entries for admin-created zones and 5000 for the default system IP zone. (see [below for nested schema](#nestedblock--proxies))

### Read-Only

- `id` (String) The ID of the Network Zone.
- `system` (Boolean) `true` for a system Network Zone (`LegacyIpZone`, `BlockedIpZone`, `DefaultEnhancedDynamicZone`, `DefaultExemptIpZone`), `false` for a custom zone.

<a id="nestedblock--gateways"></a>
### Nested Schema for `gateways`

Optional:

- `type` (String) Format of the IP address: `CIDR` or `RANGE`.
- `value` (String) The address in CIDR form (for example `1.2.3.4/24`) or range form (for example `1.2.3.4-1.2.3.10`), matching `type`.

<a id="nestedblock--proxies"></a>
### Nested Schema for `proxies`

Optional:

- `type` (String) Format of the IP address: `CIDR` or `RANGE`.
- `value` (String) The address in CIDR or range form, matching `type`.

## Import

Import is supported using the following syntax:

```shell
terraform import okta_zone_ip.example <zone_id>
```

~> **Note:** Okta deactivates the zone before deleting it. A zone that is referenced by a policy can't be deleted.
