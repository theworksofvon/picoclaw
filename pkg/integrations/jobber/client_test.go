package jobber

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sipeed/picoclaw/pkg/config"
)

func TestClientDoSetsRequiredHeaders(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer token-123" {
			t.Fatalf("Authorization header = %q", got)
		}
		if got := r.Header.Get("X-JOBBER-GRAPHQL-VERSION"); got != "2025-04-16" {
			t.Fatalf("X-JOBBER-GRAPHQL-VERSION = %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != "picoclaw-test" {
			t.Fatalf("User-Agent = %q", got)
		}

		var req GraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if req.Query != "query { clients { nodes { id } } }" {
			t.Fatalf("query = %q", req.Query)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"clients":{"nodes":[{"id":"gid://jobber/Client/1"}]}}}`))
	}))
	defer server.Close()

	client, err := NewClient(config.JobberConfig{
		APIBase:    server.URL,
		APIVersion: "2025-04-16",
	}, WithUserAgent("picoclaw-test"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	var dst struct {
		Clients struct {
			Nodes []struct {
				ID string `json:"id"`
			} `json:"nodes"`
		} `json:"clients"`
	}
	err = client.Query(context.Background(), "token-123", GraphQLRequest{
		Query: "query { clients { nodes { id } } }",
	}, &dst)
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(dst.Clients.Nodes) != 1 || dst.Clients.Nodes[0].ID == "" {
		t.Fatalf("unexpected response: %+v", dst)
	}
}

func TestClientDoReturnsGraphQLErrors(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errors":[{"message":"forbidden"}]}`))
	}))
	defer server.Close()

	client, err := NewClient(config.JobberConfig{APIBase: server.URL})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	_, err = client.Do(context.Background(), "token-123", GraphQLRequest{
		Query: "query { clients { nodes { id } } }",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if _, ok := err.(*GraphQLErrors); !ok {
		t.Fatalf("error type = %T", err)
	}
}

func TestAuthorizationURLIncludesScopes(t *testing.T) {
	t.Parallel()

	client, err := NewClient(config.JobberConfig{})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	urlStr, err := client.AuthorizationURL(OAuthConfig{
		ClientID:    "client-id",
		RedirectURL: "https://example.com/callback",
		Scopes:      []string{"clients_read", "jobs_write"},
	}, "state-123")
	if err != nil {
		t.Fatalf("AuthorizationURL: %v", err)
	}

	if !strings.Contains(urlStr, "client_id=client-id") {
		t.Fatalf("authorization url missing client_id: %s", urlStr)
	}
	if !strings.Contains(urlStr, "scope=clients_read+jobs_write") {
		t.Fatalf("authorization url missing scopes: %s", urlStr)
	}
	if !strings.Contains(urlStr, "state=state-123") {
		t.Fatalf("authorization url missing state: %s", urlStr)
	}
}

func TestVerifyWebhookSignature(t *testing.T) {
	t.Parallel()

	body := []byte(`{"topic":"invoice.updated"}`)
	secret := "super-secret"
	signature := ComputeWebhookSignature(secret, body)

	if err := VerifyWebhookSignature(secret, body, signature); err != nil {
		t.Fatalf("VerifyWebhookSignature: %v", err)
	}
	if err := VerifyWebhookSignature(secret, body, "bad-signature"); err == nil {
		t.Fatal("expected invalid signature error")
	}
}
