---
page_title: "Resource: okta_inline_hook"
description: |-
  Manages an Okta inline hook.
---

# Resource: okta_inline_hook

Manages an Okta [inline hook](https://developer.okta.com/docs/api/openapi/okta-management/management/tag/InlineHook/). An inline hook lets Okta call an external service during a process flow (for example token issuance, SAML assertion, registration or user import) and use the service's response in that flow.

!> **BREAKING CHANGE**: This resource has been migrated to the Terraform Plugin Framework and Okta SDK v9, which introduces schema changes. The resource name is unchanged. Migration guide below.

## Breaking Changes

### 1. Resource Name Unchanged
The resource type remains `okta_inline_hook`. No changes are required to your resource addressing (`resource "okta_inline_hook" "example" { ... }`).

### 2. Schema Changes
The resource now mirrors the Okta Inline Hook API contract with the following changes:
- `channel` is now a nested **block** (`channel { ... }`) with `type`, `version` and a nested `config` block (previously a map of strings: `channel = { ... }`)
- `channel.uri` and `channel.method` have moved to `channel.config.uri` and `channel.config.method`
- `auth` has been removed; its `key`, `type` and `value` now live in the `channel.config.auth_scheme` block
- `headers` has moved from the top level of the resource to `channel.config.headers` (now a list block instead of a set)
- `channel_json` has been removed; OAuth channels are configured with `channel.config` attributes (`auth_type`, `client_id`, `client_secret`, `token_url`, `scope`)
- `status` is now **read-only** (previously optional, defaulting to `ACTIVE`). New hooks are activated on create
- New optional attribute: `channel.config.hook_key_id`, for `OAUTH` channels using `private_key_jwt` with a key pair from the Hook Keys API

## Migration Guide

Update any configuration using the old map, `auth`, `headers` or `channel_json` syntax to the new nested block syntax.

HTTP channel with header auth:

```terraform
# Old schema
resource "okta_inline_hook" "example" {
  name    = "example"
  version = "1.0.0"
  type    = "com.okta.oauth2.tokens.transform"
  status  = "ACTIVE"

  channel = {
    type    = "HTTP"
    version = "1.0.0"
    uri     = "https://example.com/hook"
    method  = "POST"
  }

  auth = {
    key   = "Authorization"
    type  = "HEADER"
    value = "my-shared-secret"
  }

  headers {
    key   = "x-custom-header"
    value = "custom-value"
  }
}

# New schema
resource "okta_inline_hook" "example" {
  name    = "example"
  version = "1.0.0"
  type    = "com.okta.oauth2.tokens.transform"

  channel {
    type    = "HTTP"
    version = "1.0.0"

    config {
      uri    = "https://example.com/hook"
      method = "POST"

      auth_scheme {
        key   = "Authorization"
        type  = "HEADER"
        value = "my-shared-secret"
      }

      headers {
        key   = "x-custom-header"
        value = "custom-value"
      }
    }
  }
}
```

OAuth channel previously configured with `channel_json`:

```terraform
# Old schema
resource "okta_inline_hook" "example" {
  name    = "example"
  version = "1.0.0"
  type    = "com.okta.saml.tokens.transform"

  channel_json = <<JSON
{
  "type": "OAUTH",
  "version": "1.0.0",
  "config": {
    "method": "POST",
    "authType": "client_secret_post",
    "uri": "https://example.com/hook",
    "clientId": "abc123",
    "clientSecret": "fake-secret",
    "tokenUrl": "https://example.com/oauth2/token",
    "scope": "api"
  }
}
JSON
}

# New schema
resource "okta_inline_hook" "example" {
  name    = "example"
  version = "1.0.0"
  type    = "com.okta.saml.tokens.transform"

  channel {
    type    = "OAUTH"
    version = "1.0.0"

    config {
      uri           = "https://example.com/hook"
      method        = "POST"
      auth_type     = "client_secret_post"
      client_id     = "abc123"
      client_secret = "fake-secret"
      token_url     = "https://example.com/oauth2/token"
      scope         = "api"
    }
  }
}
```

Remove any `status` argument from your configuration; it is now read-only.

No changes to import are required:
```shell
terraform import okta_inline_hook.example <inline_hook_id>
```

## Example Usage

### HTTP header auth

```terraform
resource "okta_inline_hook" "example" {
  name    = "example"
  version = "1.0.0"
  type    = "com.okta.oauth2.tokens.transform"

  channel {
    type    = "HTTP"
    version = "1.0.0"

    config {
      uri    = "https://example.com/hook"
      method = "POST"

      auth_scheme {
        key   = "Authorization"
        type  = "HEADER"
        value = "my-shared-secret"
      }

      headers {
        key   = "x-custom-header"
        value = "custom-value"
      }
    }
  }
}
```

### OAuth 2.0 client secret auth

```terraform
resource "okta_inline_hook" "example" {
  name    = "example"
  version = "1.0.0"
  type    = "com.okta.saml.tokens.transform"

  channel {
    type    = "OAUTH"
    version = "1.0.0"

    config {
      uri           = "https://example.com/hook"
      method        = "POST"
      auth_type     = "client_secret_post"
      client_id     = "abc123"
      client_secret = "fake-secret"
      token_url     = "https://example.com/oauth2/token"
      scope         = "api"
    }
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `name` (String) The display name of the inline hook.
- `type` (String) One of the inline hook types, for example `com.okta.oauth2.tokens.transform`, `com.okta.saml.tokens.transform`, `com.okta.import.transform`, `com.okta.user.pre-registration`, `com.okta.user.credential.password.import` or `com.okta.telephony.provider`.
- `version` (String) Version of the inline hook type. Currently the only supported version is `1.0.0`.
- `channel` (Block) The channel Okta uses to call the external service. (see [below for nested schema](#nestedblock--channel))

### Read-Only

- `id` (String) The ID of the inline hook.
- `status` (String) Status of the inline hook: `ACTIVE` or `INACTIVE`.

<a id="nestedblock--channel"></a>
### Nested Schema for `channel`

Optional:

- `type` (String) The channel type: `HTTP` or `OAUTH`.
- `version` (String) Version of the channel. Currently the only supported version is `1.0.0`.
- `config` (Block) Endpoint configuration. (see [below for nested schema](#nestedblock--channel--config))

<a id="nestedblock--channel--config"></a>
### Nested Schema for `channel.config`

Optional:

- `uri` (String) The external service endpoint that runs the inline hook handler. Must use HTTPS.
- `method` (String) The HTTP method of the Okta inline hook request (`POST`).
- `auth_type` (String) The authentication method for the token endpoint (`OAUTH` channels): `client_secret_post` or `private_key_jwt`.
- `client_id` (String) The client ID of the OAuth app (`OAUTH` channels).
- `client_secret` (String) The client secret of the OAuth app (`OAUTH` channels with `client_secret_post`).
- `hook_key_id` (String) The ID of a hook key pair from the Hook Keys API (`OAUTH` channels with `private_key_jwt`).
- `scope` (String) The scopes that allow the hook to perform actions on the endpoint (`OAUTH` channels).
- `token_url` (String) The URI where the inline hook exchanges an authorization code for access and refresh tokens (`OAUTH` channels).
- `auth_scheme` (Block) The authentication scheme for the request (`HTTP` channels). (see [below for nested schema](#nestedblock--channel--config--auth_scheme))
- `headers` (Block List) Optional key/value pairs for headers sent with the request to the external service. (see [below for nested schema](#nestedblock--channel--config--headers))

<a id="nestedblock--channel--config--auth_scheme"></a>
### Nested Schema for `channel.config.auth_scheme`

Optional:

- `key` (String) The name of the authorization header, for example `Authorization`.
- `type` (String) The authentication scheme type. Currently supports `HEADER`.
- `value` (String) The header value. Okta never returns this value from the API.

<a id="nestedblock--channel--config--headers"></a>
### Nested Schema for `channel.config.headers`

Optional:

- `key` (String) The header name.
- `value` (String) The header value.

## Import

Import is supported using the following syntax:

```shell
terraform import okta_inline_hook.example <inline_hook_id>
```

~> **Note:** `channel.config.auth_scheme.value` and `channel.config.client_secret` are not returned by the API, so they aren't populated on import.
