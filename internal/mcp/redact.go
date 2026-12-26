package mcp

import (
	"regexp"
	"strings"
)

// redactValue returns a deep copy of v with sensitive fields replaced by
// "[REDACTED]". Applied to every panel API response before it reaches the AI.
// String values are additionally scrubbed for embedded credentials (URL
// userinfo, secret query parameters, bearer tokens, and key=value pairs) so a
// secret cannot slip through under a benign field name.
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
	case string:
		return redactText(t)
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
	"prefix", "count", "length", "bits", "version", "type", "path", "name",
	"id", "algorithm",
}

var sensitiveKeyParts = []string{
	"password", "passwd", "passphrase", "secret", "secretkey",
	"privatekey", "keycontent", "keypem", "apikey", "accesskey",
	"tokenhash", "totp", "recoverycode", "authorization",
	"encryptionkey", "plaintext", "cookie", "credential", "signature",
}

// isSensitiveKey reports whether a JSON object key likely holds a credential
// or private key material (passwords, tokens, secrets, keys, signatures,
// credentials, DSNs).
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
	// Public keys are not secrets; every other "*key" field is treated as key
	// material (access_key, client_key, mac_key, signing_key, ...).
	if norm == "publickey" || strings.HasSuffix(norm, "publickey") ||
		norm == "publickeys" || strings.HasSuffix(norm, "publickeys") {
		return false
	}
	if norm == "token" || strings.HasSuffix(norm, "token") {
		return true
	}
	if norm == "dsn" || strings.HasSuffix(norm, "dsn") {
		return true
	}
	return norm == "key" || norm == "keys" ||
		strings.HasSuffix(norm, "key") || strings.HasSuffix(norm, "keys")
}

var (
	// scheme://user:password@host -> scheme://[REDACTED]@host
	urlUserinfoPattern = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.\-]*://)([^/\s@]+)@`)
	// ?password=..., &token=..., etc. inside URL-like strings
	urlSecretQueryPattern = regexp.MustCompile(`(?i)([?&](?:password|passwd|passphrase|secret|client_secret|token|access_token|refresh_token|api_key|apikey|key|signature|credential|auth|authorization)=)([^&#;\s]*)`)
	// Authorization: Bearer <token> / Basic <token>
	authHeaderPattern = regexp.MustCompile(`(?i)(authorization["']?\s*[:=]\s*["']?)(?:(?:basic|bearer|token)\s+)?("(?:[^"\\]|\\.)*"|'[^']*'|[^\s"',;&}]+)`)
	// bare Bearer tokens in free-form text
	bearerTokenPattern = regexp.MustCompile(`(?i)\b(bearer\s+)[A-Za-z0-9._~+/=-]+`)
	// password=..., "secret": "...", token: ... in free-form text or embedded JSON
	textSecretPairPattern = regexp.MustCompile(`(?i)(["']?)(client[-_]?secret|refresh[-_]?token|access[-_]?token|secret[-_]?key|private[-_]?key|access[-_]?key|secretkey|password|passwd|passphrase|credential|signature|api[-_]?key|apikey|secret|token)(["']?)(\s*[:=]\s*)("(?:[^"\\]|\\.)*"|'[^']*'|[^\s,;&}]+)`)
)

// redactText scrubs credential material embedded inside string values or
// non-JSON response bodies while leaving ordinary text intact.
func redactText(s string) string {
	s = urlUserinfoPattern.ReplaceAllString(s, "${1}[REDACTED]@")
	s = urlSecretQueryPattern.ReplaceAllString(s, "${1}[REDACTED]")
	s = authHeaderPattern.ReplaceAllString(s, "${1}[REDACTED]")
	s = bearerTokenPattern.ReplaceAllString(s, "${1}[REDACTED]")
	s = textSecretPairPattern.ReplaceAllString(s, "${1}${2}${3}${4}[REDACTED]")
	return s
}
