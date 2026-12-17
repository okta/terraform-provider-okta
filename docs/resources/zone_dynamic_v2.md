---
page_title: "Resource: okta_zone_dynamic_v2"
description: |-
  Manages an Okta Enhanced Dynamic Network Zone.
---

# Resource: okta_zone_dynamic_v2

Manages an Okta Enhanced Dynamic [Network Zone](https://developer.okta.com/docs/api/openapi/okta-management/management/tag/NetworkZone/) (`DYNAMIC_V2`). An enhanced dynamic zone includes or excludes requests by geolocation, ASN and IP service category (for example a proxy or VPN provider).

## Example Usage

```terraform
resource "okta_zone_dynamic_v2" "example" {
  type   = "DYNAMIC_V2"
  name   = "Block anonymizers"
  status = "ACTIVE"
  usage  = "BLOCKLIST"

  asns {
    include = ["2232"]
  }

  ip_service_categories {
    include = ["ALL_ANONYMIZERS"]
    exclude = ["GOOGLE_VPN"]
  }

  locations {
    include {
      country = "AF"
      region  = "AF-BGL"
    }

    exclude {
      country = "BE"
      region  = "BE-VAN"
    }
  }
}
```

## Schema

### Required

- `type` (String) The Network Zone type. Must be `DYNAMIC_V2`. Changing this forces a new resource.
- `name` (String) Unique name for this Network Zone.

### Optional

- `status` (String) Network Zone status: `ACTIVE` or `INACTIVE`. When set, Okta activates or deactivates the zone after create and whenever the value changes.
- `usage` (String) The usage of the Network Zone: `POLICY` or `BLOCKLIST`.
- `asns` (Block) The ASNs to include or exclude. (see [below for nested schema](#nestedblock--asns))
- `ip_service_categories` (Block) IP services, such as a proxy or VPN, to include or exclude. (see [below for nested schema](#nestedblock--ip_service_categories))
- `locations` (Block) The geolocations to include or exclude. (see [below for nested schema](#nestedblock--locations))

### Read-Only

- `id` (String) The ID of the Network Zone.
- `system` (Boolean) `true` for a system Network Zone (for example `DefaultEnhancedDynamicZone`), `false` for a custom zone.

<a id="nestedblock--asns"></a>
### Nested Schema for `asns`

Optional:

- `include` (List of String) ASNs to include.
- `exclude` (List of String) ASNs to exclude.

<a id="nestedblock--ip_service_categories"></a>
### Nested Schema for `ip_service_categories`

Optional:

- `include` (List of String) IP service categories to include, for example `ALL_ANONYMIZERS`, `ALL_IP_SERVICES`, `ANONYMIZER_TOR` or a specific provider such as `GOOGLE_VPN`.
- `exclude` (List of String) IP service categories to exclude.

<a id="nestedblock--locations"></a>
### Nested Schema for `locations`

Optional:

- `include` (Block List) Geolocations to include. (see [below for nested schema](#nestedblock--locations--include))
- `exclude` (Block List) Geolocations to exclude. (see [below for nested schema](#nestedblock--locations--exclude))

<a id="nestedblock--locations--include"></a>
### Nested Schema for `locations.include`

Optional:

- `country` (String) The two-character ISO 3166-1 country code, for example `US`.
- `region` (String) The ISO 3166-2 region code (`countryCode-regionCode`), for example `US-CA`.

<a id="nestedblock--locations--exclude"></a>
### Nested Schema for `locations.exclude`

Optional:

- `country` (String) The two-character ISO 3166-1 country code.
- `region` (String) The ISO 3166-2 region code (`countryCode-regionCode`).

## Import

Import is supported using the following syntax:

```shell
terraform import okta_zone_dynamic_v2.example <zone_id>
```

~> **Note:** Okta deactivates the zone before deleting it. A zone that is referenced by a policy can't be deleted.
