# Jobber MCP Setup

This skill expects a standalone MCP server process rather than an in-core PicoClaw integration.

The extraction boundary is intentionally narrow:

- `cmd/jobber-mcp`
- `pkg/integrations/jobber`

Those folders can be moved into their own repository later with minimal PicoClaw coupling.

## Example PicoClaw MCP config

Add a server entry like this to the `tools.mcp.servers` section of your PicoClaw config:

```json
{
  "tools": {
    "mcp": {
      "enabled": true,
      "servers": {
        "jobber": {
          "enabled": true,
          "command": "go",
          "args": ["run", "./cmd/jobber-mcp"],
          "env": {
            "JOBBER_CLIENT_ID": "your-client-id",
            "JOBBER_CLIENT_SECRET": "your-client-secret",
            "JOBBER_REDIRECT_URL": "https://your-app.example.com/jobber/callback",
            "JOBBER_SCOPES": "clients_read jobs_write invoices_read invoices_write",
            "JOBBER_ACCESS_TOKEN": "",
            "JOBBER_REFRESH_TOKEN": ""
          }
        }
      }
    }
  }
}
```

## Environment variables

- `JOBBER_API_BASE`: defaults to `https://api.getjobber.com`
- `JOBBER_API_VERSION`: defaults to `2025-04-16`
- `JOBBER_USER_AGENT`: optional custom user agent
- `JOBBER_PROXY`: optional HTTP proxy
- `JOBBER_CLIENT_ID`: Jobber OAuth client id
- `JOBBER_CLIENT_SECRET`: Jobber OAuth client secret
- `JOBBER_REDIRECT_URL`: redirect URI registered with Jobber
- `JOBBER_SCOPES`: comma- or space-separated Jobber scopes
- `JOBBER_ACCESS_TOKEN`: optional default access token for tool calls
- `JOBBER_REFRESH_TOKEN`: optional default refresh token for token refresh

## Current MCP tools

- `jobber_authorization_url`
- `jobber_exchange_code`
- `jobber_refresh_access_token`
- `jobber_graphql`

The current server is a foundation layer. Add typed business tools on top of it instead of pushing painter-specific logic into PicoClaw core.
