package jobber

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

type TokenResponse struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type,omitempty"`
	ExpiresIn    int       `json:"expires_in,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	Scope        string    `json:"scope,omitempty"`
	CreatedAt    int64     `json:"created_at,omitempty"`
	ExpiresAt    time.Time `json:"-"`
}

func (c *Client) AuthorizationURL(cfg OAuthConfig, state string) (string, error) {
	if strings.TrimSpace(cfg.ClientID) == "" {
		return "", fmt.Errorf("jobber client_id is required")
	}
	if strings.TrimSpace(cfg.RedirectURL) == "" {
		return "", fmt.Errorf("jobber redirect_url is required")
	}

	base, err := url.Parse(c.apiBase + "/api/oauth/authorize")
	if err != nil {
		return "", fmt.Errorf("parse jobber authorize url: %w", err)
	}

	values := url.Values{}
	values.Set("client_id", cfg.ClientID)
	values.Set("redirect_uri", cfg.RedirectURL)
	values.Set("response_type", "code")
	if state != "" {
		values.Set("state", state)
	}
	if len(cfg.Scopes) > 0 {
		values.Set("scope", strings.Join(cfg.Scopes, " "))
	}
	base.RawQuery = values.Encode()
	return base.String(), nil
}

func (c *Client) ExchangeAuthorizationCode(ctx context.Context, cfg OAuthConfig, code string) (*TokenResponse, error) {
	values := url.Values{}
	values.Set("client_id", cfg.ClientID)
	values.Set("client_secret", cfg.ClientSecret)
	values.Set("grant_type", "authorization_code")
	values.Set("code", code)
	values.Set("redirect_uri", cfg.RedirectURL)
	return c.exchangeToken(ctx, values)
}

func (c *Client) RefreshAccessToken(ctx context.Context, cfg OAuthConfig, refreshToken string) (*TokenResponse, error) {
	values := url.Values{}
	values.Set("client_id", cfg.ClientID)
	values.Set("client_secret", cfg.ClientSecret)
	values.Set("grant_type", "refresh_token")
	values.Set("refresh_token", refreshToken)
	return c.exchangeToken(ctx, values)
}

func (c *Client) exchangeToken(ctx context.Context, form url.Values) (*TokenResponse, error) {
	if strings.TrimSpace(form.Get("client_id")) == "" {
		return nil, fmt.Errorf("jobber client_id is required")
	}
	if strings.TrimSpace(form.Get("client_secret")) == "" {
		return nil, fmt.Errorf("jobber client_secret is required")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenEndp, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create jobber token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send jobber token request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read jobber token response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPError{
			StatusCode: resp.StatusCode,
			Body:       strings.TrimSpace(string(body)),
		}
	}

	var token TokenResponse
	if err := json.Unmarshal(body, &token); err != nil {
		return nil, fmt.Errorf("decode jobber token response: %w", err)
	}
	token.populateExpiry()
	return &token, nil
}

func (t *TokenResponse) populateExpiry() {
	if t.ExpiresIn <= 0 {
		return
	}

	base := time.Now()
	if t.CreatedAt > 0 {
		base = time.Unix(t.CreatedAt, 0)
	}
	t.ExpiresAt = base.Add(time.Duration(t.ExpiresIn) * time.Second)
}

func (t *TokenResponse) MarshalJSON() ([]byte, error) {
	type alias TokenResponse
	aux := struct {
		alias
		ExpiresAt string `json:"expires_at,omitempty"`
	}{
		alias: alias(*t),
	}
	if !t.ExpiresAt.IsZero() {
		aux.ExpiresAt = t.ExpiresAt.UTC().Format(time.RFC3339)
	}
	return json.Marshal(aux)
}

func (t *TokenResponse) UnmarshalJSON(data []byte) error {
	type alias TokenResponse
	aux := struct {
		alias
		ExpiresAt any `json:"expires_at,omitempty"`
	}{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*t = TokenResponse(aux.alias)
	if aux.ExpiresAt != nil {
		expiry, err := parseExpiryValue(aux.ExpiresAt)
		if err != nil {
			return err
		}
		t.ExpiresAt = expiry
	}
	if t.ExpiresAt.IsZero() {
		t.populateExpiry()
	}
	return nil
}

func parseExpiryValue(value any) (time.Time, error) {
	switch v := value.(type) {
	case string:
		v = strings.TrimSpace(v)
		if v == "" {
			return time.Time{}, nil
		}
		for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05 MST", "2006-01-02 15:04:05 UTC"} {
			if ts, err := time.Parse(layout, v); err == nil {
				return ts, nil
			}
		}
		return time.Time{}, fmt.Errorf("unsupported jobber expiry format %q", v)
	case float64:
		return time.Unix(int64(v), 0), nil
	case json.Number:
		n, err := strconv.ParseInt(v.String(), 10, 64)
		if err != nil {
			return time.Time{}, fmt.Errorf("parse jobber expiry number: %w", err)
		}
		return time.Unix(n, 0), nil
	default:
		return time.Time{}, fmt.Errorf("unsupported jobber expiry type %T", value)
	}
}
