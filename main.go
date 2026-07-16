package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SearchInput struct {
	Query string `json:"query" jsonschema:"required,the search query string"`
	Limit int    `json:"limit,omitempty" jsonschema:"maximum number of results to return (default 10)"`
}

type SearchOutput struct {
	Results json.RawMessage `json:"results"`
}

type FetchInput struct {
	URL string `json:"url" jsonschema:"required,the URL to fetch content from"`
}

type FetchOutput struct {
	Body       string `json:"body"`
	StatusCode int    `json:"status_code"`
}

var (
	proxyBaseURL string
	httpClient   = &http.Client{Timeout: 30 * time.Second}
)

func proxyGET(ctx context.Context, targetURL string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("proxy request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read response: %w", err)
	}

	return body, resp.StatusCode, nil
}

func handleWebSearch(ctx context.Context, req *mcp.CallToolRequest, input SearchInput) (
	*mcp.CallToolResult,
	SearchOutput,
	error,
) {
	if input.Query == "" {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{
			&mcp.TextContent{Text: "query parameter is required"},
		}}, SearchOutput{}, nil
	}

	limit := input.Limit
	if limit <= 0 {
		limit = 10
	}

	params := url.Values{}
	params.Set("q", input.Query)
	params.Set("limit", fmt.Sprintf("%d", limit))

	targetURL := fmt.Sprintf("%s/search?%s", proxyBaseURL, params.Encode())

	body, statusCode, err := proxyGET(ctx, targetURL)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("search request failed: %v", err)},
		}}, SearchOutput{}, nil
	}

	if statusCode != http.StatusOK {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("proxy returned status %d: %s", statusCode, string(body))},
		}}, SearchOutput{}, nil
	}

	return nil, SearchOutput{Results: json.RawMessage(body)}, nil
}

func handleWebFetch(ctx context.Context, req *mcp.CallToolRequest, input FetchInput) (
	*mcp.CallToolResult,
	FetchOutput,
	error,
) {
	if input.URL == "" {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{
			&mcp.TextContent{Text: "url parameter is required"},
		}}, FetchOutput{}, nil
	}

	parsed, err := url.Parse(input.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{
			&mcp.TextContent{Text: "invalid URL: must be http or https"},
		}}, FetchOutput{}, nil
	}

	params := url.Values{}
	params.Set("url", input.URL)

	targetURL := fmt.Sprintf("%s/fetch?%s", proxyBaseURL, params.Encode())

	body, statusCode, err := proxyGET(ctx, targetURL)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("fetch request failed: %v", err)},
		}}, FetchOutput{}, nil
	}

	return nil, FetchOutput{Body: string(body), StatusCode: statusCode}, nil
}

func main() {
	proxyBaseURL = os.Getenv("PROXY_URL")
	if proxyBaseURL == "" {
		log.Fatal("PROXY_URL environment variable is required")
	}

	server := mcp.NewServer(
		&mcp.Implementation{Name: "web-proxy", Version: "1.0.0"},
		nil,
	)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "web_search",
		Description: "Search the web via the network proxy. Returns search results as JSON.",
	}, handleWebSearch)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "web_fetch",
		Description: "Fetch a URL's content via the network proxy. Only GET requests are issued.",
	}, handleWebFetch)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
