package mqbridge

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/sacloud/sacloud-sdk-go/api/secretmanager"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
	smmock "github.com/sacloud/sakumock/secretmanager"
)

// setupSecretManagerLocalServer starts a SecretManager mock server and sets
// environment variables so that the secret() Jsonnet function connects to it.
func setupSecretManagerLocalServer(t *testing.T) *smmock.Server {
	t.Helper()
	srv := smmock.NewTestServer(smmock.Config{})
	t.Cleanup(srv.Close)
	t.Setenv("SAKURA_ENDPOINTS_SECRETMANAGER", srv.TestURL())
	t.Setenv("SAKURA_ACCESS_TOKEN", "dummy")
	t.Setenv("SAKURA_ACCESS_TOKEN_SECRET", "dummy")
	return srv
}

// createTestSecret creates a secret on the mock server configured by
// setupSecretManagerLocalServer (the client reads the same environment).
func createTestSecret(t *testing.T, vaultID, name, value string) {
	t.Helper()
	var sa saclient.Client
	client, err := secretmanager.NewClient(&sa)
	if err != nil {
		t.Fatal(err)
	}
	secOp := secretmanager.NewSecretOp(client, vaultID)
	if _, err := secOp.Create(t.Context(), secretmanager.CreateSecretParams{Name: name, Value: value}); err != nil {
		t.Fatal(err)
	}
}

func TestSecretInJsonnetConfig(t *testing.T) {
	setupSecretManagerLocalServer(t)

	vaultID := "test-vault-jsonnet"
	secretName := "simplemq-api-key"
	secretValue := "jsonnet-secret-value"

	createTestSecret(t, vaultID, secretName, secretValue)

	configContent := `local secret = std.native('secret');
{
  rabbitmq: {
    url: 'amqp://localhost:5672/',
  },
  bridges: [
    {
      from: {
        rabbitmq: {
          queue: 'q',
          exchange: 'ex',
          exchange_type: 'topic',
          routing_key: '#',
        },
      },
      to: [
        {
          simplemq: {
            queue: 'dest',
            api_key: secret('` + vaultID + `', '` + secretName + `'),
          },
        },
      ],
    },
  ],
}
`
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.jsonnet")
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(t.Context(), configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	got := cfg.Bridges[0].To[0].SimpleMQ.APIKey
	if got != secretValue {
		t.Errorf("api_key = %q, want %q", got, secretValue)
	}
}

func TestSecretWithVersionInJsonnetConfig(t *testing.T) {
	setupSecretManagerLocalServer(t)

	vaultID := "test-vault-jsonnet-ver"
	secretName := "simplemq-api-key"

	createTestSecret(t, vaultID, secretName, "old-key")
	createTestSecret(t, vaultID, secretName, "new-key")

	configContent := fmt.Sprintf(`local secret = std.native('secret');
{
  rabbitmq: {
    url: 'amqp://localhost:5672/',
  },
  bridges: [
    {
      from: {
        rabbitmq: {
          queue: 'q',
          exchange: 'ex',
          exchange_type: 'topic',
          routing_key: '#',
        },
      },
      to: [
        {
          simplemq: {
            queue: 'dest-latest',
            api_key: secret('%s', '%s'),
          },
        },
        {
          simplemq: {
            queue: 'dest-v1',
            api_key: secret('%s', '%s:1'),
          },
        },
      ],
    },
  ],
}
`, vaultID, secretName, vaultID, secretName)

	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.jsonnet")
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(t.Context(), configPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate failed: %v", err)
	}

	gotLatest := cfg.Bridges[0].To[0].SimpleMQ.APIKey
	if gotLatest != "new-key" {
		t.Errorf("latest api_key = %q, want %q", gotLatest, "new-key")
	}
	gotV1 := cfg.Bridges[0].To[1].SimpleMQ.APIKey
	if gotV1 != "old-key" {
		t.Errorf("v1 api_key = %q, want %q", gotV1, "old-key")
	}
}
