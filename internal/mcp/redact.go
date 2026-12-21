package mcp

import "strings"

// redactValue returns a deep copy of v with sensitive fields replaced by
// "[REDACTED]". Applied to every panel API response before it reaches the AI.
func redactValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if isSensitiveKey(k) {
				out[k] = redactedMarker(val)
				continue
			}
			out[k] = redactValue(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = redactValue(val)
		}
		return out
	default:
		return v
	}
}

// redactedMarker keeps null/empty values readable while hiding real secrets.
func redactedMarker(v any) any {
	switch t := v.(type) {
	case nil:
		return nil
	case string:
		if t == "" {
			return ""
		}
	}
	return "[REDACTED]"
}

var keyNormalizer = strings.NewReplacer("_", "", "-", "", " ", "")

// keyExemptSuffixes are non-secret metadata about a secret (e.g. token_masked,
// token_prefix, secret_configured); they stay visible for useful diagnostics.
var keyExemptSuffixes = []string{
	"status", "enabled", "configured", "exists", "present", "masked",
	"prefix", "count", "length", "version", "type", "path", "name", "id",
}

var sensitiveKeyParts = []string{
	"password", "passwd", "secret", "privatekey", "keycontent", "keypem",
	"tokenhash", "apikey", "totp", "recoverycode", "authorization",
	"encryptionkey", "plaintext", "cookie",
}

// isSensitiveKey reports whether a JSON object key likely holds a credential
// or private key material (passwords, tokens, secrets, key contents, DSNs).
func isSensitiveKey(key string) bool {
	norm := keyNormalizer.Replace(strings.ToLower(strings.TrimSpace(key)))
	if norm == "" {
		return false
	}
	for _, suffix := range keyExemptSuffixes {
		if strings.HasSuffix(norm, suffix) {
			return false
		}
	}
	for _, part := range sensitiveKeyParts {
		if strings.Contains(norm, part) {
			return true
		}
	}
	if norm == "token" || strings.HasSuffix(norm, "token") {
		return true
	}
	if norm == "dsn" || strings.HasSuffix(norm, "dsn") {
		return true
	}
	return false
}
