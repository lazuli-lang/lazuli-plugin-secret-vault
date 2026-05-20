# Vendor Matrix

| Vendor | Auth mechanism | Namespace concept | Lease support | Cost model |
|---|---|---|---|---|
| HashiCorp Vault | `VAULT_TOKEN` in v0.1; future auth methods via app-owned config | mount path plus logical path | supported for renewable leases | OSS/self-hosted or HCP Vault |
| AWS Secrets Manager | AWS SDK credentials and region | ARN or secret name with version/stage | not native; rotation metadata only | per secret plus API calls |
| Azure Key Vault | Azure SDK credentials and vault URL | vault URL plus secret name/version | not native; expiry metadata only | per operation tier |
