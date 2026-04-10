package mcpserver

import (
	"reflect"
	"testing"

	"github.com/sipeed/picoclaw/pkg/integrations/jobber"
)

func TestParseScopes(t *testing.T) {
	t.Parallel()

	got := ParseScopes("clients_read jobs_write,invoices_write")
	want := []string{"clients_read", "jobs_write", "invoices_write"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseScopes() = %#v, want %#v", got, want)
	}
}

func TestLoadConfigFromEnvDefaults(t *testing.T) {
	t.Setenv("JOBBER_API_BASE", "")
	t.Setenv("JOBBER_API_VERSION", "")
	t.Setenv("JOBBER_USER_AGENT", "")

	cfg := LoadConfigFromEnv()
	if cfg.APIBase != jobber.DefaultAPIBase {
		t.Fatalf("APIBase = %q, want %q", cfg.APIBase, jobber.DefaultAPIBase)
	}
	if cfg.APIVersion != jobber.DefaultAPIVersion {
		t.Fatalf("APIVersion = %q, want %q", cfg.APIVersion, jobber.DefaultAPIVersion)
	}
	if cfg.UserAgent == "" {
		t.Fatal("expected default user agent")
	}
}

func TestLoadConfigFromEnvValues(t *testing.T) {
	t.Setenv("JOBBER_API_BASE", "https://example.test")
	t.Setenv("JOBBER_API_VERSION", "2025-01-01")
	t.Setenv("JOBBER_USER_AGENT", "ua-test")
	t.Setenv("JOBBER_PROXY", "http://127.0.0.1:8080")
	t.Setenv("JOBBER_CLIENT_ID", "abc")
	t.Setenv("JOBBER_CLIENT_SECRET", "secret")
	t.Setenv("JOBBER_REDIRECT_URL", "https://example.test/callback")
	t.Setenv("JOBBER_SCOPES", "clients_read,jobs_write")
	t.Setenv("JOBBER_ACCESS_TOKEN", "access")
	t.Setenv("JOBBER_REFRESH_TOKEN", "refresh")

	cfg := LoadConfigFromEnv()
	if cfg.APIBase != "https://example.test" {
		t.Fatalf("APIBase = %q", cfg.APIBase)
	}
	if cfg.ClientID != "abc" || cfg.ClientSecret != "secret" {
		t.Fatalf("unexpected credentials: %#v", cfg)
	}
	if !reflect.DeepEqual(cfg.Scopes, []string{"clients_read", "jobs_write"}) {
		t.Fatalf("Scopes = %#v", cfg.Scopes)
	}
}

func TestEnvOrDefault(t *testing.T) {
	const key = "JOBBER_TEST_ENV_OR_DEFAULT"
	t.Setenv(key, "")
	if got := envOrDefault(key, "fallback"); got != "fallback" {
		t.Fatalf("envOrDefault empty = %q", got)
	}

	t.Setenv(key, "value")
	if got := envOrDefault(key, "fallback"); got != "value" {
		t.Fatalf("envOrDefault value = %q", got)
	}
}
