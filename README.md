# MCP Web Proxy Server

An MCP (Model Context Protocol) server in Go that proxies web search requests through a configurable network proxy URL. All outbound requests are strictly GET-only.

## Tools

| Tool | Description |
|------|-------------|
| `web_search` | Search the web via the proxy. Accepts `query` (required) and `limit` (optional, default 10). |
| `web_fetch` | Fetch content from a URL via the proxy. Accepts `url` (required, must be http/https). |

## Configuration

Set the `PROXY_URL` environment variable to your network proxy's base URL:

```bash
export PROXY_URL=https://your-proxy.example.com
```

The server will issue GET requests to:
- `{PROXY_URL}/search?q={query}&limit={limit}` for `web_search`
- `{PROXY_URL}/fetch?url={encoded_url}` for `web_fetch`

## Build & Run

```bash
go build -o mcp-web-proxy .
PROXY_URL=https://your-proxy.example.com ./mcp-web-proxy
```

## MCP Client Configuration

Add to your MCP client config (e.g. Claude Desktop, Cursor):

```json
{
  "mcpServers": {
    "web-proxy": {
      "command": "/path/to/mcp-web-proxy",
      "env": {
        "PROXY_URL": "https://your-proxy.example.com"
      }
    }
  }
}
```

## Architecture

```
MCP Client <--stdio--> MCP Server --GET--> Network Proxy ---> Internet
```

All proxy communication is GET-only. No POST, PUT, DELETE, or other HTTP methods are ever issued.
