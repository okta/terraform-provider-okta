---
page_title: "Resource: okta_ai_agent"
description: |-
  Manages an Okta AI Agent resource.
---

# Resource: okta_ai_agent

Manages an Okta AI Agent. AI agents are registered principals that represent external AI systems within Okta's identity and access management infrastructure.

## Example Usage

```hcl
resource "okta_ai_agent" "example" {
  profile {
    name        = "my-ai-agent"
    description = "External AI system agent"
    platform    = "AWS"
  }

  oauth_client {
    client_id_match_pattern = "https://example.com/.well-known/agent-metadata"
    type                    = "SERVICE_APP"
  }
}
```

## Schema

### Required

- `profile` (Block) AI agent profile. (see [below for nested schema](#nestedblock--profile))

### Optional

- `oauth_client` (Block) Registers the AI agent as a CIMD OAuth client, using a hosted metadata URL as the client identity. (see [below for nested schema](#nestedblock--oauth_client))
- `resource_url` (String, Sensitive) The resource URL for the agent-to-agent (A2A) server associated with this AI agent.
- `sign_on_provider` (Block) Sign-on provider to bind to the workload principal. (see [below for nested schema](#nestedblock--sign_on_provider))

### Read-Only

- `id` (String) The unique identifier for the resource.
- `oauth_client_id` (String) The workload principal's OAuth `clientId`.
- `source` (String) How the AI agent was added to Okta.
- `status` (String) Lifecycle status of the AI agent. A new AI agent is in the `STAGED` status.

<a id="nestedblock--profile"></a>
### Nested Schema for `profile`

Required:

- `name` (String) Unique name of the AI agent.

Optional:

- `description` (String) Description of the AI agent.
- `external_id` (String) Unique external ID for an AI agent.
- `platform` (String) The hosting platform of the AI agent.

<a id="nestedblock--oauth_client"></a>
### Nested Schema for `oauth_client`

Optional:

- `client_id_match_pattern` (String) The HTTPS URL of the agent's Client ID Metadata Document (CIMD).
- `type` (String) OAuth client type. Okta sets a default when omitted.

<a id="nestedblock--sign_on_provider"></a>
### Nested Schema for `sign_on_provider`

Optional:

- `app_instance_id` (String) ID of the app instance to bind the workload principal to.
- `type` (String) Sign-on provider type.

## Import

Import using `{id}`:

```shell
terraform import okta_ai_agent.example aia_abc123def456
```

> **Note**: Fields not returned by the API `GET` endpoint (such as `resource_url`) will not be restored after import.
> Add them back manually or use `lifecycle { ignore_changes = [...] }`.

## Notes

- AI agents are created in `STAGED` status
- The `oauth_client_id` is automatically generated upon creation and represents the workload principal's OAuth client
- External systems use the agent's identity to authenticate and authorize within Okta