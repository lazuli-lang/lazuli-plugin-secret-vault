# @plugin/secret-vault

Purpose: `@plugin/secret-vault` implements Lazuli's `secrets.Provider` seam so generated servers can read secrets through a bound backend instead of hard-coded environment reads.

Status:

| Face | Status |
|---|---|
| Go server | in development; Vault path shipped |
| TS web | not applicable |
| TS mobile | not applicable |

## Usage

`Lazurite.toml`:

```toml
[plugins]
secret_vault = "@plugin/secret-vault"
```

`registry.lzi`:

```lzi
registry
  bindings
    secret_vault: SecretProvider
      adapter @plugin/secret-vault
      endpoint env.VAULT_ADDR
      auth keys env.VAULT_TOKEN
```

## Environment

| Variable | Vendor | Required | Default |
|---|---|---:|---|
| `VAULT_ADDR` | HashiCorp Vault | production/stage | none |
| `VAULT_TOKEN` | HashiCorp Vault | production/stage | none |
| `AWS_SECRETS_MANAGER_REGION` | AWS Secrets Manager | future | none |
| `AZURE_KEY_VAULT_URL` | Azure Key Vault | future | none |

Vault secrets should return a string field named `value`; KV v2 nested `data.value` is also accepted.

## Vendors

See [VENDORS.md](VENDORS.md) for auth, lease, namespace, and cost-model differences. Version 0.1 ships the Vault adapter; AWS and Azure return `ErrUnimplemented` until their SDK wires are added.

## Local Development

```powershell
docker compose up -d
$env:VAULT_ADDR = "http://127.0.0.1:8200"
$env:VAULT_TOKEN = "root"
```

The compose file runs `hashicorp/vault:1.15` in dev mode with root token `root`.

## Auditability

Closes STRIDE `T6.S1` and OWASP `CRIT-3` by moving production secret lookup behind an auditable plugin boundary. This plugin does not make env fallback secure; production pilots should bind this plugin and configure a real backend.
