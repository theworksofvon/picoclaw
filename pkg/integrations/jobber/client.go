package jobber

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sipeed/picoclaw/pkg/utils"
)

const (
	DefaultAPIBase        = "https://api.getjobber.com"
	DefaultGraphQLPath    = "/api/graphql"
	DefaultTokenPath      = "/api/oauth/token"
	DefaultAPIVersion     = "2025-04-16"
	DefaultRequestTimeout = 30 * time.Second
)

type Client struct {
	apiBase     string
	apiVersion  string
	userAgent   string
	httpClient  *http.Client
	graphQLEndp string
	tokenEndp   string
}

type GraphQLRequest struct {
	Query         string         `json:"query"`
	Variables     map[string]any `json:"variables,omitempty"`
	OperationName string         `json:"operationName,omitempty"`
}

type GraphQLError struct {
	Message    string         `json:"message"`
	Path       []any          `json:"path,omitempty"`
	Extensions map[string]any `json:"extensions,omitempty"`
}

type GraphQLResponse struct {
	Data   json.RawMessage `json:"data,omitempty"`
	Errors []GraphQLError  `json:"errors,omitempty"`
}

type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("jobber request failed with status %d", e.StatusCode)
	}
	return fmt.Sprintf("jobber request failed with status %d: %s", e.StatusCode, e.Body)
}

type GraphQLErrors struct {
	Errors []GraphQLError
}

func (e *GraphQLErrors) Error() string {
	if len(e.Errors) == 0 {
		return "jobber graphql request failed"
	}
	return fmt.Sprintf("jobber graphql error: %s", e.Errors[0].Message)
}

type ClientOption func(*Client)

func WithHTTPClient(client *http.Client) ClientOption {
	return func(c *Client) {
		if client != nil {
			c.httpClient = client
		}
	}
}

func WithUserAgent(userAgent string) ClientOption {
	return func(c *Client) {
		c.userAgent = strings.TrimSpace(userAgent)
	}
}

type ClientConfig struct {
	APIBase    string
	APIVersion string
	Proxy      string
}

func NewClient(cfg ClientConfig, opts ...ClientOption) (*Client, error) {
	apiBase := strings.TrimRight(strings.TrimSpace(cfg.APIBase), "/")
	if apiBase == "" {
		apiBase = DefaultAPIBase
	}

	apiVersion := strings.TrimSpace(cfg.APIVersion)
	if apiVersion == "" {
		apiVersion = DefaultAPIVersion
	}

	httpClient, err := utils.CreateHTTPClient(cfg.Proxy, DefaultRequestTimeout)
	if err != nil {
		return nil, fmt.Errorf("create jobber http client: %w", err)
	}

	c := &Client{
		apiBase:     apiBase,
		apiVersion:  apiVersion,
		httpClient:  httpClient,
		graphQLEndp: apiBase + DefaultGraphQLPath,
		tokenEndp:   apiBase + DefaultTokenPath,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	return c, nil
}

func (c *Client) APIBase() string {
	return c.apiBase
}

func (c *Client) APIVersion() string {
	return c.apiVersion
}

func (c *Client) Query(ctx context.Context, accessToken string, req GraphQLRequest, dst any) error {
	resp, err := c.Do(ctx, accessToken, req)
	if err != nil {
		return err
	}
	if dst == nil || len(resp.Data) == 0 {
		return nil
	}
	if err := json.Unmarshal(resp.Data, dst); err != nil {
		return fmt.Errorf("decode jobber graphql data: %w", err)
	}
	return nil
}

func (c *Client) Do(ctx context.Context, accessToken string, req GraphQLRequest) (*GraphQLResponse, error) {
	if strings.TrimSpace(accessToken) == "" {
		return nil, fmt.Errorf("jobber access token is required")
	}
	if strings.TrimSpace(req.Query) == "" {
		return nil, fmt.Errorf("jobber graphql query is required")
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal jobber graphql request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.graphQLEndp, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create jobber graphql request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+accessToken)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("X-JOBBER-GRAPHQL-VERSION", c.apiVersion)
	if c.userAgent != "" {
		httpReq.Header.Set("User-Agent", c.userAgent)
	}

	httpResp, err := utils.DoRequestWithRetry(c.httpClient, httpReq)
	if err != nil {
		return nil, fmt.Errorf("send jobber graphql request: %w", err)
	}
	defer httpResp.Body.Close()

	return decodeGraphQLResponse(httpResp)
}

func decodeGraphQLResponse(resp *http.Response) (*GraphQLResponse, error) {
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read jobber response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPError{
			StatusCode: resp.StatusCode,
			Body:       strings.TrimSpace(string(body)),
		}
	}

	var gqlResp GraphQLResponse
	if err := json.Unmarshal(body, &gqlResp); err != nil {
		return nil, fmt.Errorf("decode jobber graphql response: %w", err)
	}
	if len(gqlResp.Errors) > 0 {
		return &gqlResp, &GraphQLErrors{Errors: gqlResp.Errors}
	}
	return &gqlResp, nil
}
