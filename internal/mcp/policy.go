package mcp

import (
	"errors"
	"path"
	"strings"

	"github.com/qist/tervion/internal/operation"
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
	// Percent-encoding and backslashes can decode into a different route on
	// the panel (e.g. %73hare-links -> /share-links) and bypass the blocklist.
	// Reject them outright instead of trying to canonicalize encoded input.
	if strings.ContainsAny(p, "%\\") {
		return "", errors.New("path must not contain percent-encoded or backslash characters")
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return "", errors.New("path must not contain control characters")
		}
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
	return operation.ValidateReadPath(fullPath)
}
