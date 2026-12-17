---
page_title: "Resource: okta_idp_saml_key"
description: |-
  Manages an okta_idp_saml_key resource.
---

# Resource: okta_idp_saml_key

This resource allows you to create and configure a SAML Identity Provider Signing Key.

Changing `x5c` replaces the certificate of the existing key in place. The key keeps its `kid`, and therefore its `id`, so every Identity Provider that references the key, including ones not managed by Terraform, keeps referencing it and uses the new certificate from then on. The provider doesn't modify any Identity Provider. `e`, `n`, `x5t_s256` and `expires_at` are recomputed from the new certificate, so the plan shows them as `(known after apply)`.

A key can't be deleted while an Identity Provider uses it. Point the Identity Provider at another key before you destroy this resource.

Versions 8.2.0 and earlier updated keys differently. See [Migrating from version 8.2.0 and earlier](#migrating-from-version-820-and-earlier).

## Example Usage

```terraform
resource "okta_idp_saml_key" "example_1" {
  x5c = ["${okta_app_saml.example.certificate}"]
}

resource "okta_idp_saml_key" "example_2" {
  x5c = ["MIIDnjCCAoagAwIBAgIGAVG3MN+PMA0GCSqGSIb3DQEBBQUAMIGPMQswCQYDVQQGEwJVUzETMBEGA1UECAwKQ2FsaWZvcm5p\nYTEWMBQGA1UEBwwNU2FuIEZyYW5jaXNjbzENMAsGA1UECgwET2t0YTEUMBIGA1UECwwLU1NPUHJvdmlkZXIxEDAOBgNVBAMM\nB2V4YW1wbGUxHDAaBgkqhkiG9w0BCQEWDWluZm9Ab2t0YS5jb20wHhcNMTUxMjE4MjIyMjMyWhcNMjUxMjE4MjIyMzMyWjCB\njzELMAkGA1UEBhMCVVMxEzARBgNVBAgMCkNhbGlmb3JuaWExFjAUBgNVBAcMDVNhbiBGcmFuY2lzY28xDTALBgNVBAoMBE9r\ndGExFDASBgNVBAsMC1NTT1Byb3ZpZGVyMRAwDgYDVQQDDAdleGFtcGxlMRwwGgYJKoZIhvcNAQkBFg1pbmZvQG9rdGEuY29t\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAtcnyvuVCrsFEKCwHDenS3Ocjed8eWDv3zLtD2K/iZfE8BMj2wpTf\nn6Ry8zCYey3mWlKdxIybnV9amrujGRnE0ab6Q16v9D6RlFQLOG6dwqoRKuZy33Uyg8PGdEudZjGbWuKCqqXEp+UKALJHV+k4\nwWeVH8g5d1n3KyR2TVajVJpCrPhLFmq1Il4G/IUnPe4MvjXqB6CpKkog1+ThWsItPRJPAM+RweFHXq7KfChXsYE7Mmfuly8s\nDQlvBmQyxZnFHVuiPfCvGHJjpvHy11YlHdOjfgqHRvZbmo30+y0X/oY/yV4YEJ00LL6eJWU4wi7ViY3HP6/VCdRjHoRdr5L/\nDwIDAQABMA0GCSqGSIb3DQEBBQUAA4IBAQCzzhOFkvyYLNFj2WDcq1YqD4sBy1iCia9QpRH3rjQvMKDwQDYWbi6EdOX0TQ/I\nYR7UWGj+2pXd6v0t33lYtoKocp/4lUvT3tfBnWZ5KnObi+J2uY2teUqoYkASN7F+GRPVOuMVoVgm05ss8tuMb2dLc9vsx93s\nDt+XlMTv/2qi5VPwaDtqduKkzwW9lUfn4xIMkTiVvCpe0X2HneD2Bpuao3/U8Rk0uiPfq6TooWaoW3kjsmErhEAs9bA7xuqo\n1KKY9CdHcFhkSsMhoeaZylZHtzbnoipUlQKSLMdJQiiYZQ0bYL83/Ta9fulr1EERICMFt3GUmtYaZZKHpWSfdJp9"]
}
```

## Argument Reference

The following arguments are supported:
- `x5c` - (Required) Base64-encoded X.

## Attribute Reference

In addition to the arguments above, the following attributes are exported:

- `id` - The ID of the resource.
- `e` - The exponent value for the RSA public key
- `expires_at` - Timestamp when the object expires
- `kid` - Unique identifier for the key
- `kty` - Identifies the cryptographic algorithm family used with the key
- `n` - The modulus value for the RSA public key
- `use` - Intended use of the public key
- `x5t_s256` - Base64url-encoded SHA-256 thumbprint of the DER encoding of an X.

## Migrating from version 8.2.0 and earlier

Versions 8.2.0 and earlier implemented `okta_idp_saml_key` with Plugin SDKv2, a slightly different schema and a different update behavior. The resource name is the same, and **existing state is upgraded automatically**: you don't need to remove the key from state or import it again, and upgrading doesn't change the key in Okta. Review the changes below before you upgrade.

### Attribute changes

| Previous attribute | New attribute | Notes |
|--------------------|---------------|-------|
| `x5c` (Set of String) | `x5c` (List of String) | Certificates are now compared in order. With a single certificate nothing changes. If a chain is configured in a different order from the one stored in Okta, the first plan after upgrading shows an in-place update of `x5c`. Applying it re-sends the certificates in the configured order and keeps the same `kid`. |
| `created` | — | Removed. Configurations that reference `okta_idp_saml_key.<name>.created` fail with `Unsupported attribute`. |
| `expires_at` | `expires_at` | Now in RFC 3339 format, for example `2036-12-14T02:41:37Z` instead of `2036-12-14 02:41:37 +0000 UTC`. The value in state is rewritten on the first refresh after upgrading. Terraform may report this as a change made outside of Terraform, but it doesn't plan an update. |
| — | `e`, `n` | New. The exponent and modulus of the RSA public key. Filled in on the first refresh after upgrading. |
| `id`, `kid`, `kty`, `use`, `x5t_s256` | Unchanged | |

### Update behavior

| | 8.2.0 and earlier | Now |
|---|---|---|
| Changing `x5c` | Created a new key, switched every SAML Identity Provider that used the old key to the new one (including Identity Providers not managed by Terraform), then deleted the old key. | Replaces the certificate of the existing key in place. |
| `id` and `kid` after an update | Changed to the new key's ID. | Unchanged. |
| Identity Providers | Updated by the provider. | Not modified. They keep referencing the same `kid`. |

Because `id` no longer changes when the certificate changes, resources that reference it, such as `kid = okta_idp_saml_key.<name>.id` in `okta_idp_saml`, no longer get an update when you rotate the certificate.

### Migration steps

1. **Back up your state.**

   ```shell
   terraform state pull > backup.tfstate
   ```

2. **Update the configuration.** Remove every reference to `okta_idp_saml_key.<name>.created`, and update anything that parses `expires_at` to expect RFC 3339 format.

3. **Upgrade the provider and review the plan.**

   ```shell
   terraform plan
   ```

   Expect no changes to `okta_idp_saml_key`, except an in-place update of `x5c` if a certificate chain is configured in a different order from the one stored in Okta, as described in [Attribute changes](#attribute-changes).

## Import

Import is supported using the following syntax:

```shell
terraform import okta_idp_saml_key.example <key_id>
```
