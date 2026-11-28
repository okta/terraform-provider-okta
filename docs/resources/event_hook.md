---
page_title: "Resource: okta_event_hook"
description: |-
  Manages an Okta event hook.
---

# Resource: okta_event_hook

Manages an Okta [event hook](https://developer.okta.com/docs/api/openapi/okta-management/management/tag/EventHook/). An event hook sends an HTTP POST to an external service when any of the subscribed event types occur in your org.

New event hooks are created `ACTIVE` and `UNVERIFIED`. An `UNVERIFIED` event hook does not receive any events until it is verified; see `okta_event_hook_verification`.

## Example Usage

```terraform
resource "okta_event_hook" "example" {
  name        = "example"
  description = "Notifies an external service of user lifecycle events"

  channel {
    type    = "HTTP"
    version = "1.0.0"
    config {
      uri = "https://example.com/test"

      auth_scheme {
        type  = "HEADER"
        key   = "Authorization"
        value = "my-shared-secret"
      }

      headers {
        key   = "X-Other-Header"
        value = "my-header-value"
      }
    }
  }

  events {
    type = "EVENT_TYPE"
    items = [
      "user.lifecycle.create",
      "user.lifecycle.delete.initiated",
    ]
  }
}
```

## Schema

### Required

- `name` (String) Display name for the event hook.
- `channel` (Block) The channel that the event hook sends requests through. (see [below for nested schema](#nestedblock--channel))
- `events` (Block) The event types the hook subscribes to. (see [below for nested schema](#nestedblock--events))

### Optional

- `description` (String) Description of the event hook.

### Read-Only

- `id` (String) The ID of the event hook.
- `created_by` (String) The ID of the user who created the event hook.
- `status` (String) Status of the event hook: `ACTIVE` or `INACTIVE`.
- `verification_status` (String) Verification status of the event hook: `UNVERIFIED` or `VERIFIED`. `UNVERIFIED` event hooks don't receive any events.

<a id="nestedblock--channel"></a>
### Nested Schema for `channel`

Required:

- `type` (String) The channel type. Currently supports `HTTP`.
- `version` (String) Version of the channel. Currently the only supported version is `1.0.0`.
- `config` (Block) Endpoint configuration. (see [below for nested schema](#nestedblock--channel--config))

<a id="nestedblock--channel--config"></a>
### Nested Schema for `channel.config`

Required:

- `uri` (String) The external service endpoint called to execute the event hook handler. Must use HTTPS.

Optional:

- `auth_scheme` (Block) The authentication scheme used for this request. (see [below for nested schema](#nestedblock--channel--config--auth_scheme))
- `headers` (Block List) Optional list of key/value pairs for headers that can be sent with the request to the external service. (see [below for nested schema](#nestedblock--channel--config--headers))

Read-Only:

- `method` (String) The HTTP method of the Okta event hook request (`POST`).

<a id="nestedblock--channel--config--auth_scheme"></a>
### Nested Schema for `channel.config.auth_scheme`

Optional:

- `key` (String) The name for the authorization header, for example `Authorization`.
- `type` (String) The authentication scheme type. Currently supports `HEADER`.
- `value` (String) The header value. Okta never returns this value from the API.

<a id="nestedblock--channel--config--headers"></a>
### Nested Schema for `channel.config.headers`

Optional:

- `key` (String) The header name.
- `value` (String) The header value.

<a id="nestedblock--events"></a>
### Nested Schema for `events`

Required:

- `type` (String) The events object type. Currently supports `EVENT_TYPE`.
- `items` (List of String) The subscribed event types that trigger the event hook. For the eligible types, search the [Event Types catalog](https://developer.okta.com/docs/reference/api/event-types/#catalog) for `event-hook-eligible`.

Optional:

- `filter` (Block) An optional filter on specific event types. Event hook filters are a self-service Early Access feature. (see [below for nested schema](#nestedblock--events--filter))

<a id="nestedblock--events--filter"></a>
### Nested Schema for `events.filter`

Optional:

- `event_filter_map` (Block List) Maps a filter to an event type. (see [below for nested schema](#nestedblock--events--filter--event_filter_map))

Read-Only:

- `type` (String) The type of filter. Currently only supports `EXPRESSION_LANGUAGE`.

<a id="nestedblock--events--filter--event_filter_map"></a>
### Nested Schema for `events.filter.event_filter_map`

Optional:

- `event` (String) The filtered event type.
- `condition` (Block) The filter condition. (see [below for nested schema](#nestedblock--events--filter--event_filter_map--condition))

<a id="nestedblock--events--filter--event_filter_map--condition"></a>
### Nested Schema for `events.filter.event_filter_map.condition`

Optional:

- `expression` (String) The Okta Expression Language statement that filters the event type.

Read-Only:

- `version` (String) Internal field.

## Migrating from the previous schema

Versions 8.0.0 and earlier implemented `okta_event_hook` with a different schema. The resource name is the same, but the provider **does not migrate existing state automatically**. If your state was written by an earlier version, the first `terraform plan` or `terraform apply` fails with:

```text
Error: Unable to Read Previously Saved State for UpgradeResourceState
...
AttributeName("events"): invalid JSON, expected "{", got "["
```

To fix this, remove the event hook from state and import it again, as described below. Neither step changes the event hook in Okta.

### Attribute mapping

| Previous attribute | New location | Notes |
|--------------------|--------------|-------|
| `name` | `name` | Unchanged. |
| `events` (Set of String) | `events.items` | `events` is now a block. Set `type = "EVENT_TYPE"` and move the event types into `items`. |
| `channel.type` | `channel.type` | `channel` is now a block, not a map. |
| `channel.version` | `channel.version` | Now Required. |
| `channel.uri` | `channel.config.uri` | Moved into the nested `config` block. |
| `auth` (Map of String) | `channel.config.auth_scheme` | Now a block with `type`, `key` and `value`. |
| `headers` (Block Set) | `channel.config.headers` (Block List) | Moved into `channel.config`. |
| `status` (Optional) | `status` (Read-Only) | Can no longer be set. |
| — | `description`, `events.filter`, `created_by`, `verification_status`, `channel.config.method` | New. See [Schema](#schema). |

### Migration steps

1. **Back up your state.**

   ```shell
   terraform state pull > backup.tfstate
   ```

2. **Record each event hook's ID.** Run this with the earlier provider version still installed:

   ```shell
   terraform state show okta_event_hook.<name>
   ```

   Note the `id`. You can also find it in the Admin Console under **Workflow** > **Event Hooks**.

3. **Rewrite the configuration** using the [attribute mapping](#attribute-mapping). For example:

   Before:

   ```terraform
   resource "okta_event_hook" "example" {
     name = "example"
     events = [
       "user.lifecycle.create",
       "user.lifecycle.delete.initiated",
     ]

     channel = {
       type    = "HTTP"
       version = "1.0.0"
       uri     = "https://example.com/test"
     }

     auth = {
       type  = "HEADER"
       key   = "Authorization"
       value = "123"
     }

     headers {
       key   = "X-Other-Header"
       value = "my-header-value"
     }
   }
   ```

   After:

   ```terraform
   resource "okta_event_hook" "example" {
     name = "example"

     channel {
       type    = "HTTP"
       version = "1.0.0"
       config {
         uri = "https://example.com/test"

         auth_scheme {
           type  = "HEADER"
           key   = "Authorization"
           value = "123"
         }

         headers {
           key   = "X-Other-Header"
           value = "my-header-value"
         }
       }
     }

     events {
       type = "EVENT_TYPE"
       items = [
         "user.lifecycle.create",
         "user.lifecycle.delete.initiated",
       ]
     }
   }
   ```

4. **Upgrade the provider**, then remove the old state entry and import the event hook:

   ```shell
   terraform state rm okta_event_hook.<name>
   terraform import okta_event_hook.<name> <event_hook_id>
   ```

   `terraform state rm` only removes the entry from state. It doesn't delete the event hook in Okta.

5. **Review the plan.**

   ```shell
   terraform plan
   ```

   Okta never returns `channel.config.auth_scheme.value` or header values, so the first plan after import may show an in-place update for them. Applying that update re-sends the configured values and doesn't recreate the hook.

## Import

Import is supported using the following syntax:

```shell
terraform import okta_event_hook.example <event_hook_id>
```
