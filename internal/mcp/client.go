// Package mcp implements TERVION's MCP (Model Context Protocol) server with
// catalog-backed read diagnostics and plan/confirm A-grade write tools. It
// talks to the panel's admin REST API with a scoped API token (tv_...) so AI
// clients never handle administrator passwords.
package mcp

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxResponseBytes = 4 << 20

// Client is a minimal panel admin API client used by MCP tools.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// NewClient builds a panel API client. baseURL is the panel origin (an optional
// trailing /api/v1 is stripped). insecureSkipVerify disables TLS certificate
// verification and should only be used for local/self-signed panels.
func NewClient(baseURL, token string, insecureSkipVerify bool) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if insecureSkipVerify {
		// #nosec G402 -- opt-in via explicit --insecure flag for local/self-signed panels.
		transport.TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true,
			MinVersion:         tls.VersionTLS12,
		}
	}
	base := strings.TrimSpace(baseURL)
	base = strings.TrimRight(base, "/")
	base = strings.TrimSuffix(base, "/api/v1")
	return &Client{
		baseURL: base,
		token:   strings.TrimSpace(token),
		http: &http.Client{
			Timeout:   45 * time.Second,
			Transport: transport,
		},
	}
}

// Do issues an authenticated admin API request and returns the redacted,
// unwrapped `data` payload. HTTP >= 300 and non-zero API codes become errors.
func (c *Client) Do(ctx context.Context, method, apiPath string, query map[string]string, body any) (any, error) {
	return c.do(ctx, method, apiPath, query, body, "", "")
}

// DoWithOperation is Do plus the Operation Catalog attribution header used by
// panel-side authorization/audit middleware for AI-driven write operations.
func (c *Client) DoWithOperation(ctx context.Context, method, apiPath string, query map[string]string, body any, operationID string) (any, error) {
	return c.do(ctx, method, apiPath, query, body, operationID, "")
}

// DoWithApproval is DoWithOperation plus the one-time administrator approval
// code header required by the panel for B-grade write operations.
func (c *Client) DoWithApproval(ctx context.Context, method, apiPath string, query map[string]string, body any, operationID, approvalCode string) (any, error) {
	return c.do(ctx, method, apiPath, query, body, operationID, approvalCode)
}

func (c *Client) do(ctx context.Context, method, apiPath string, query map[string]string, body any, operationID, approvalCode string) (any, error) {
	if c.baseURL == "" {
		return nil, errors.New("panel URL is not configured (set --server or TERVION_MCP_URL)")
	}
	if c.token == "" {
		return nil, errors.New("api token is not configured (set --token or TERVION_MCP_TOKEN)")
	}
	u, err := url.Parse(c.baseURL + apiPath)
	if err != nil {
		return nil, fmt.Errorf("invalid panel URL: %w", err)
	}
	q := u.Query()
	for k, v := range query {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if operationID != "" {
		req.Header.Set("X-Tervion-MCP-Operation-ID", operationID)
	}
	if approvalCode != "" {
		req.Header.Set("X-Tervion-MCP-Approval-Code", approvalCode)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("panel request failed: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read panel response: %w", err)
	}
	if len(raw) > maxResponseBytes {
		return nil, fmt.Errorf("panel response exceeds %d bytes", maxResponseBytes)
	}

	var decoded any
	jsonOK := false
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &decoded); err == nil {
			jsonOK = true
			decoded = redactValue(decoded)
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, apiError(resp.StatusCode, decoded, jsonOK, raw)
	}
	if !jsonOK {
		if len(bytes.TrimSpace(raw)) == 0 {
			return map[string]any{"status": resp.StatusCode}, nil
		}
		return map[string]any{"status": resp.StatusCode, "text": truncateString(redactText(string(raw)), 4000)}, nil
	}
	if m, ok := decoded.(map[string]any); ok {
		if code, hasCode := m["code"]; hasCode && !isZeroCode(code) {
			msg, _ := m["message"].(string)
			return nil, fmt.Errorf("panel API error (code=%v): %s", code, msg)
		}
		if data, hasData := m["data"]; hasData {
			return data, nil
		}
	}
	return decoded, nil
}

// panelGet validates and performs a read-only generic API request.
func (c *Client) panelGet(ctx context.Context, rawPath string, query map[string]string) (any, error) {
	full, err := normalizeAPIPath(rawPath)
	if err != nil {
		return nil, err
	}
	if err := validateReadPath(full); err != nil {
		return nil, err
	}
	return c.Do(ctx, http.MethodGet, full, query, nil)
}

func isZeroCode(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case float64:
		return t == 0
	case string:
		return t == "" || t == "0"
	case bool:
		return !t
	default:
		return false
	}
}

func apiError(status int, decoded any, jsonOK bool, raw []byte) error {
	if jsonOK {
		if m, ok := decoded.(map[string]any); ok {
			code := ""
			if c, ok := m["code"]; ok && c != nil {
				code = fmt.Sprint(c)
			}
			msg, _ := m["message"].(string)
			if msg == "" {
				msg = truncateString(redactText(strings.TrimSpace(string(raw))), 500)
			}
			if code != "" {
				return fmt.Errorf("panel API HTTP %d (%s): %s", status, code, msg)
			}
			return fmt.Errorf("panel API HTTP %d: %s", status, msg)
		}
	}
	return fmt.Errorf("panel API HTTP %d: %s", status, truncateString(redactText(strings.TrimSpace(string(raw))), 500))
}

func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
