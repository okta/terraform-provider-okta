---
page_title: "Resource: okta_zone_dynamic"
description: |-
  Manages an Okta Dynamic Network Zone.
---

# Resource: okta_zone_dynamic

Manages an Okta Dynamic [Network Zone](https://developer.okta.com/docs/api/openapi/okta-management/management/tag/NetworkZone/). A dynamic zone matches requests by geolocation, ASN or proxy type instead of by IP address.

## Example Usage

```terraform
resource "okta_zone_dynamic" "example" {
  type       = "DYNAMIC"
  name       = "Restricted locations"
  status     = "ACTIVE"
  usage      = "BLOCKLIST"
  asns       = ["2232"]
  proxy_type = "Tor"

  locations {
    country = "US"
  }

  locations {
    country = "AF"
    region  = "AF-BGL"
  }
}
```

## Schema

### Required

- `type` (String) The Network Zone type. Must be `DYNAMIC`. Changing this forces a new resource.
- `name` (String) Unique name for this Network Zone.

### Optional

- `asns` (List of String) An array of ASNs for the zone.
- `proxy_type` (String) The proxy type used for the zone: `Any`, `Tor` or `NotTorAnonymizer`.
- `status` (String) Network Zone status: `ACTIVE` or `INACTIVE`. When set, Okta activates or deactivates the zone after create and whenever the value changes.
- `usage` (String) The usage of the Network Zone: `POLICY` or `BLOCKLIST`.
- `locations` (Block List) An array of geolocations for the zone. (see [below for nested schema](#nestedblock--locations))

### Read-Only

- `id` (String) The ID of the Network Zone.
- `system` (Boolean) `true` for a system Network Zone, `false` for a custom zone.

<a id="nestedblock--locations"></a>
### Nested Schema for `locations`

Optional:

- `country` (String) The two-character ISO 3166-1 country code, for example `US`.
- `region` (String) The ISO 3166-2 region code appended to the country code (`countryCode-regionCode`), for example `US-CA`, or omitted for the whole country.

## Import

Import is supported using the following syntax:

```shell
terraform import okta_zone_dynamic.example <zone_id>
```

~> **Note:** Okta deactivates the zone before deleting it. A zone that is referenced by a policy can't be deleted.
