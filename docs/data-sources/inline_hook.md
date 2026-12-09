---
page_title: "okta_inline_hook Data Source - terraform-provider-okta"
description: |-
  Retrieves an Okta inline hook by ID.
---

# okta_inline_hook (Data Source)

Retrieves an Okta inline hook by `id`.

## Example Usage

```terraform
data "okta_inline_hook" "example" {
  id = "<inline-hook-id>"
}

output "inline_hook_uri" {
  value = data.okta_inline_hook.example.channel.config.uri
}
```

## Schema

### Required

- `id` (String) Unique identifier of the inline hook.

### Read-Only

- `channel` (Block) Channel. (see [below for nested schema](#nestedblock--channel))
- `created` (String) Date of the inline hook creation.
- `last_updated` (String) Date of the last inline hook update.
- `name` (String) The display name of the inline hook.
- `status` (String) Status of the inline hook (`ACTIVE` or `INACTIVE`).
- `type` (String) One of the inline hook types.
- `version` (String) Version of the inline hook type.

<a id="nestedblock--channel"></a>
### Nested Schema for `channel`

Read-Only:

- `config` (Block) Config. (see [below for nested schema](#nestedblock--channel--config))
- `type` (String) Channel type (`HTTP` or `OAUTH`).
- `version` (String) Version of the channel.

<a id="nestedblock--channel--config"></a>
### Nested Schema for `channel.config`

Read-Only:

- `auth_scheme` (Block) The authentication scheme to use for this request. (see [below for nested schema](#nestedblock--channel--config--auth_scheme))
- `auth_type` (String) The authentication method for the token endpoint.
- `client_id` (String) A publicly exposed string provided by the service that's used to identify the OAuth app and build authorization URLs.
- `headers` (List of String) An optional list of key/value pairs for headers that you can send with the request to the external service.
- `hook_key_id` (String) An ID value of the hook key pair generated from the Hook Keys API.
- `method` (String) The method of the Okta inline hook request.
- `scope` (String) Include the scopes that allow you to perform the actions on the hook endpoint that you want to access.
- `token_url` (String) The URI where inline hooks can exchange an authorization code for access and refresh tokens.
- `uri` (String) The external service endpoint that executes the inline hook handler.

<a id="nestedblock--channel--config--auth_scheme"></a>
### Nested Schema for `channel.config.auth_scheme`

Read-Only:

- `key` (String) The header name for the authorization server.
- `type` (String) The authentication scheme type.

~> **Note:** The auth scheme `value` and OAuth `client_secret` are never returned by the Okta API, so they are not exposed by this data source.
