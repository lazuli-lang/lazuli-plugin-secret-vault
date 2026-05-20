package secretvault

import (
	"context"
	"errors"
	"os"
	"time"

	vault "github.com/hashicorp/vault/api"
	lazuli "lazuli.dev/runtime/lazuli"
	"lazuli.dev/runtime/lazuli/secrets"
)

var (
	ErrUnimplemented      = errors.New("secret-vault: vendor flavor not implemented")
	ErrVaultNotConfigured = errors.New("secret-vault: VAULT_ADDR is required")
)

func init() {
	lazuli.RegisterAdapter("@plugin/secret-vault", &VaultAdapter{})
}

type VaultAdapter struct {
	Client *vault.Client
}

func (a *VaultAdapter) Get(ctx context.Context, key string) (string, error) {
	leased, err := a.GetWithLease(ctx, key, 0)
	return leased.Value, err
}

func (a *VaultAdapter) GetWithLease(ctx context.Context, key string, ttl time.Duration) (secrets.LeasedSecret, error) {
	client, err := a.client()
	if err != nil {
		return secrets.LeasedSecret{}, err
	}
	secret, err := client.Logical().ReadWithContext(ctx, key)
	if err != nil {
		return secrets.LeasedSecret{}, err
	}
	if secret == nil || secret.Data == nil {
		return secrets.LeasedSecret{}, secrets.ErrSecretNotFound
	}
	value, ok := valueFrom(secret.Data)
	if !ok {
		return secrets.LeasedSecret{}, secrets.ErrSecretNotFound
	}
	out := secrets.LeasedSecret{Value: value}
	if secret.Renewable && secret.LeaseID != "" && secret.LeaseDuration > 0 {
		out.RenewAt = time.Now().Add(time.Duration(secret.LeaseDuration) * time.Second / 2)
		out.Renew = func(ctx context.Context) (secrets.LeasedSecret, error) {
			renewed, err := client.Sys().RenewWithContext(ctx, secret.LeaseID, int(ttl.Seconds()))
			if err != nil {
				return secrets.LeasedSecret{}, err
			}
			next := out
			if renewed.LeaseDuration > 0 {
				next.RenewAt = time.Now().Add(time.Duration(renewed.LeaseDuration) * time.Second / 2)
			}
			return next, nil
		}
	}
	return out, nil
}

func (a *VaultAdapter) client() (*vault.Client, error) {
	if a.Client != nil {
		return a.Client, nil
	}
	addr := os.Getenv("VAULT_ADDR")
	if addr == "" {
		return nil, ErrVaultNotConfigured
	}
	cfg := vault.DefaultConfig()
	cfg.Address = addr
	client, err := vault.NewClient(cfg)
	if err != nil {
		return nil, err
	}
	client.SetToken(os.Getenv("VAULT_TOKEN"))
	return client, nil
}

func valueFrom(data map[string]interface{}) (string, bool) {
	if value, ok := data["value"].(string); ok {
		return value, true
	}
	if nested, ok := data["data"].(map[string]interface{}); ok {
		value, ok := nested["value"].(string)
		return value, ok
	}
	return "", false
}

type MemoryAdapter struct {
	values map[string]string
}

func NewMemory(values map[string]string) *MemoryAdapter {
	clone := make(map[string]string, len(values))
	for key, value := range values {
		clone[key] = value
	}
	return &MemoryAdapter{values: clone}
}

func (m *MemoryAdapter) Get(ctx context.Context, key string) (string, error) {
	value, ok := m.values[key]
	if !ok {
		return "", secrets.ErrSecretNotFound
	}
	return value, nil
}

func (m *MemoryAdapter) GetWithLease(ctx context.Context, key string, ttl time.Duration) (secrets.LeasedSecret, error) {
	value, err := m.Get(ctx, key)
	if err != nil {
		return secrets.LeasedSecret{}, err
	}
	return secrets.LeasedSecret{Value: value}, nil
}

// v0.1 ships Vault only; these vendor placeholders return ErrUnimplemented.
type AWSSecretsManagerAdapter struct{ unimplementedProvider }

type AzureKeyVaultAdapter struct{ unimplementedProvider }

type unimplementedProvider struct{}

func (unimplementedProvider) Get(ctx context.Context, key string) (string, error) {
	return "", ErrUnimplemented
}

func (unimplementedProvider) GetWithLease(ctx context.Context, key string, ttl time.Duration) (secrets.LeasedSecret, error) {
	return secrets.LeasedSecret{}, ErrUnimplemented
}
