package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/sipeed/picoclaw/pkg/integrations/jobber"
)

type Config struct {
	APIBase      string
	APIVersion   string
	UserAgent    string
	Proxy        string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
	AccessToken  string
	RefreshToken string
}

type authorizationURLArgs struct {
	State string `json:"state,omitempty" jsonschema:"Optional OAuth state value to round-trip through Jobber authorization"`
}

type authorizationURLOutput struct {
	URL string `json:"url"`
}

type exchangeCodeArgs struct {
	Code string `json:"code" jsonschema:"OAuth authorization code returned by Jobber"`
}

type refreshTokenArgs struct {
	RefreshToken string `json:"refresh_token,omitempty" jsonschema:"Optional refresh token override. Falls back to JOBBER_REFRESH_TOKEN if omitted"`
}

type graphqlArgs struct {
	Query         string         `json:"query" jsonschema:"GraphQL query or mutation to send to Jobber"`
	Variables     map[string]any `json:"variables,omitempty" jsonschema:"Optional GraphQL variables object"`
	OperationName string         `json:"operation_name,omitempty" jsonschema:"Optional GraphQL operation name"`
	AccessToken   string         `json:"access_token,omitempty" jsonschema:"Optional access token override. Falls back to JOBBER_ACCESS_TOKEN if omitted"`
}

type graphqlOutput struct {
	Data map[string]any `json:"data,omitempty"`
}

func LoadConfigFromEnv() Config {
	return Config{
		APIBase:      strings.TrimSpace(envOrDefault("JOBBER_API_BASE", jobber.DefaultAPIBase)),
		APIVersion:   strings.TrimSpace(envOrDefault("JOBBER_API_VERSION", jobber.DefaultAPIVersion)),
		UserAgent:    strings.TrimSpace(envOrDefault("JOBBER_USER_AGENT", "picoclaw-jobber-mcp/0.1.0")),
		Proxy:        strings.TrimSpace(os.Getenv("JOBBER_PROXY")),
		ClientID:     strings.TrimSpace(os.Getenv("JOBBER_CLIENT_ID")),
		ClientSecret: strings.TrimSpace(os.Getenv("JOBBER_CLIENT_SECRET")),
		RedirectURL:  strings.TrimSpace(os.Getenv("JOBBER_REDIRECT_URL")),
		Scopes:       ParseScopes(os.Getenv("JOBBER_SCOPES")),
		AccessToken:  strings.TrimSpace(os.Getenv("JOBBER_ACCESS_TOKEN")),
		RefreshToken: strings.TrimSpace(os.Getenv("JOBBER_REFRESH_TOKEN")),
	}
}

func New(cfg Config) (*mcp.Server, error) {
	client, err := jobber.NewClient(jobber.ClientConfig{
		APIBase:    cfg.APIBase,
		APIVersion: cfg.APIVersion,
		Proxy:      cfg.Proxy,
	}, jobber.WithUserAgent(cfg.UserAgent))
	if err != nil {
		return nil, fmt.Errorf("create jobber client: %w", err)
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "jobber-mcp",
		Version: "0.1.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "jobber_authorization_url",
		Description: "Build the Jobber OAuth authorization URL for this Jobber app configuration.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args authorizationURLArgs) (*mcp.CallToolResult, authorizationURLOutput, error) {
		urlStr, err := client.AuthorizationURL(jobber.OAuthConfig{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       cfg.Scopes,
		}, args.State)
		if err != nil {
			return nil, authorizationURLOutput{}, err
		}
		return nil, authorizationURLOutput{URL: urlStr}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "jobber_exchange_code",
		Description: "Exchange a Jobber OAuth authorization code for access and refresh tokens.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args exchangeCodeArgs) (*mcp.CallToolResult, *jobber.TokenResponse, error) {
		token, err := client.ExchangeAuthorizationCode(ctx, jobber.OAuthConfig{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       cfg.Scopes,
		}, strings.TrimSpace(args.Code))
		if err != nil {
			return nil, nil, err
		}
		return nil, token, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "jobber_refresh_access_token",
		Description: "Refresh a Jobber access token using a refresh token.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args refreshTokenArgs) (*mcp.CallToolResult, *jobber.TokenResponse, error) {
		refreshToken := strings.TrimSpace(args.RefreshToken)
		if refreshToken == "" {
			refreshToken = cfg.RefreshToken
		}
		token, err := client.RefreshAccessToken(ctx, jobber.OAuthConfig{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes:       cfg.Scopes,
		}, refreshToken)
		if err != nil {
			return nil, nil, err
		}
		return nil, token, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "jobber_graphql",
		Description: "Send a GraphQL request to Jobber using the configured access token. " +
			"Use this as a low-level escape hatch while higher-level painter workflow tools are being built.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args graphqlArgs) (*mcp.CallToolResult, graphqlOutput, error) {
		accessToken := strings.TrimSpace(args.AccessToken)
		if accessToken == "" {
			accessToken = cfg.AccessToken
		}

		resp, err := client.Do(ctx, accessToken, jobber.GraphQLRequest{
			Query:         args.Query,
			Variables:     args.Variables,
			OperationName: args.OperationName,
		})
		if err != nil {
			return nil, graphqlOutput{}, err
		}

		var data map[string]any
		if len(resp.Data) > 0 {
			if err := json.Unmarshal(resp.Data, &data); err != nil {
				return nil, graphqlOutput{}, fmt.Errorf("decode structured graphql data: %w", err)
			}
		}

		return nil, graphqlOutput{Data: data}, nil
	})

	return server, nil
}

func RunStdio(ctx context.Context, cfg Config) error {
	server, err := New(cfg)
	if err != nil {
		return err
	}
	return server.Run(ctx, &mcp.StdioTransport{})
}

func ParseScopes(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\n' || r == '\t'
	})
	scopes := make([]string, 0, len(fields))
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		scopes = append(scopes, field)
	}
	return scopes
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
