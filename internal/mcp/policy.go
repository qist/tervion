package mcp

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

// normalizeAPIPath validates a caller-supplied API path and returns its full
// form starting with /api/v1/. Query strings and absolute URLs are rejected.
func normalizeAPIPath(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "", errors.New("path is required")
	}
	if strings.Contains(p, "://") {
		return "", errors.New("path must be relative to the panel API, not a URL")
	}
	if strings.ContainsAny(p, "?#") {
		return "", errors.New("pass query parameters via the query field")
	}
	if !strings.HasPrefix(p, "/") {
		return "", errors.New("path must start with /")
	}
	if strings.Contains(p, "..") || strings.Contains(p, "//") {
		return "", errors.New("invalid path")
	}
	full := p
	if !strings.HasPrefix(full, "/api/v1/") {
		if full == "/api/v1" || full == "/api/v1/" {
			return "", errors.New("path is required")
		}
		full = "/api/v1" + full
	}
	if cleaned := path.Clean(full); cleaned != full {
		return "", errors.New("invalid path")
	}
	return full, nil
}

// validateReadPath enforces the Operation Catalog's generic-tool allowlist and
// blocklist. Curated tool paths are checked against the same policy at startup.
func validateReadPath(fullPath string) error {
	rel := strings.TrimPrefix(fullPath, "/api/v1")
	lower := strings.ToLower(rel)
	for _, blocked := range catalogBlockedSubstrings {
		if strings.Contains(lower, blocked) {
			return fmt.Errorf("path %q is blocked for AI tools (sensitive or credential-bearing endpoint)", rel)
		}
	}
	for _, prefix := range catalogReadPrefixes {
		if lower == prefix || strings.HasPrefix(lower, prefix+"/") {
			return nil
		}
	}
	return fmt.Errorf("path %q is not in the MCP read allowlist", rel)
}
