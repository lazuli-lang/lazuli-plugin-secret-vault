package secretvault

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	vault "github.com/hashicorp/vault/api"
)

func TestMemoryAdapterRoundtrip(t *testing.T) {
	p := NewMemory(map[string]string{"APP_SECRET": "value"})
	got, err := p.Get(context.Background(), "APP_SECRET")
	if err != nil || got != "value" {
		t.Fatalf("Get = (%q, %v); want (value, nil)", got, err)
	}
}

func TestVaultAdapterGetFromFakeVault(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/secret/data/app" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"data": map[string]any{"value": "vault-value"}},
		})
	}))
	defer server.Close()

	cfg := vault.DefaultConfig()
	cfg.Address = server.URL
	client, err := vault.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}

	p := &VaultAdapter{Client: client}
	got, err := p.Get(context.Background(), "secret/data/app")
	if err != nil || got != "vault-value" {
		t.Fatalf("Get = (%q, %v); want (vault-value, nil)", got, err)
	}
}
