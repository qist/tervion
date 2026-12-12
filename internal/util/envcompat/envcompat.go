// Package envcompat centralises the TERVION_* environment variable names and
// keeps the CoreFusion-era CF_*/COREFUSION_* names working during the in-place
// online upgrade.
//
// Compatibility rules:
//   - TERVION_* always wins when both names are set.
//   - A legacy name is still accepted for one release cycle.
//   - Migrating a .env/.env.secret file ADDS the new key next to the old one
//     instead of deleting it: rolling back to the previous binary must keep
//     working with the same file.
//   - Saving a key updates every legacy spelling that already exists, so the
//     two copies cannot drift while both are supported.
package envcompat

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// New environment variable names (public interface).
const (
	DBDSN                    = "TERVION_DB_DSN"
	DBType                   = "TERVION_DB_TYPE"
	DBMaxOpenConns           = "TERVION_DB_MAX_OPEN_CONNS"
	DBMaxIdleConns           = "TERVION_DB_MAX_IDLE_CONNS"
	SecretEncryptionKey      = "TERVION_SECRET_ENCRYPTION_KEY"
	InitialAdminPassword     = "TERVION_INITIAL_ADMIN_PASSWORD"
	SkipDeps                 = "TERVION_SKIP_DEPS"
	CorePrecheck             = "TERVION_CORE_PRECHECK"
	SingboxClashAPI          = "TERVION_SINGBOX_CLASH_API"
	NetworkTrafficAccounting = "TERVION_NETWORK_TRAFFIC_ACCOUNTING"
	NetworkTrafficTable      = "TERVION_NETWORK_TRAFFIC_TABLE"
	DeviceLimitGlobalBlock   = "TERVION_DEVICE_LIMIT_BLOCK"
	RateLimitIPSource        = "TERVION_RATELIMIT_IP_SOURCE"
	ACMEChallengeDir         = "TERVION_ACME_CHALLENGE_DIR"
	NginxConfDir             = "TERVION_NGINX_CONF_DIR"
	CaddyAdmin               = "TERVION_CADDY_ADMIN"
	LiveCaddy                = "TERVION_LIVE_CADDY"
)

type mapping struct {
	key    string
	legacy []string
}

// mappings is intentionally an allow-list: CF_Token/CF_API_KEY/CF_DNS_API_TOKEN
// belong to Cloudflare and must never be renamed or aliased.
var mappings = []mapping{
	{DBDSN, []string{"CF_DB_DSN"}},
	{DBType, []string{"CF_DB_TYPE"}},
	{DBMaxOpenConns, []string{"CF_DB_MAX_OPEN_CONNS"}},
	{DBMaxIdleConns, []string{"CF_DB_MAX_IDLE_CONNS"}},
	{SecretEncryptionKey, []string{"CF_SECRET_ENCRYPTION_KEY"}},
	{InitialAdminPassword, []string{"CF_INITIAL_ADMIN_PASSWORD"}},
	{SkipDeps, []string{"CF_SKIP_DEPS"}},
	{CorePrecheck, []string{"CF_CORE_PRECHECK"}},
	{SingboxClashAPI, []string{"CF_SINGBOX_CLASH_API"}},
	{NetworkTrafficAccounting, []string{"CF_NETWORK_TRAFFIC_ACCOUNTING"}},
	{NetworkTrafficTable, []string{"CF_NETWORK_TRAFFIC_TABLE"}},
	{DeviceLimitGlobalBlock, []string{"CF_DEVICE_LIMIT_BLOCK"}},
	{RateLimitIPSource, []string{"CF_RATELIMIT_IP_SOURCE"}},
	{ACMEChallengeDir, []string{"COREFUSION_ACME_CHALLENGE_DIR"}},
	{NginxConfDir, []string{"COREFUSION_NGINX_CONF_DIR"}},
	{CaddyAdmin, []string{"COREFUSION_CADDY_ADMIN"}},
	{LiveCaddy, []string{"COREFUSION_LIVE_CADDY"}},
}

var legacyToNew = func() map[string]string {
	out := make(map[string]string, len(mappings)*2)
	for _, m := range mappings {
		for _, old := range m.legacy {
			out[old] = m.key
		}
	}
	return out
}()

// LegacyKey returns the first legacy spelling for a new key.
func LegacyKey(key string) (string, bool) {
	for _, m := range mappings {
		if m.key == key && len(m.legacy) > 0 {
			return m.legacy[0], true
		}
	}
	return "", false
}

// LegacyKeys returns every legacy spelling for a new key.
func LegacyKeys(key string) []string {
	for _, m := range mappings {
		if m.key == key {
			return m.legacy
		}
	}
	return nil
}

// PrimaryKey maps a legacy spelling back to its new name.
func PrimaryKey(key string) (string, bool) {
	newKey, ok := legacyToNew[key]
	return newKey, ok
}

// Get reads a project environment variable, preferring TERVION_* and falling
// back to the legacy names.
func Get(key string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	for _, old := range LegacyKeys(key) {
		if v := os.Getenv(old); v != "" {
			return v
		}
	}
	return ""
}

// Lookup reads a key from an already parsed env map (e.g. .env), preferring
// TERVION_* and falling back to the legacy names.
func Lookup(m map[string]string, key string) string {
	if v := m[key]; v != "" {
		return v
	}
	for _, old := range LegacyKeys(key) {
		if v := m[old]; v != "" {
			return v
		}
	}
	return ""
}

// NormalizeMap fills every new key from its legacy spelling when the new key
// is missing or empty. Existing new values are never overwritten.
func NormalizeMap(m map[string]string) {
	for _, item := range mappings {
		if m[item.key] != "" {
			continue
		}
		for _, old := range item.legacy {
			if v := m[old]; v != "" {
				m[item.key] = v
				break
			}
		}
	}
}

// MigrateProcess aliases legacy process environment variables to their new
// names. It does not overwrite values already provided under the new name.
func MigrateProcess() {
	for _, item := range mappings {
		if os.Getenv(item.key) != "" {
			continue
		}
		for _, old := range item.legacy {
			if v := os.Getenv(old); v != "" {
				_ = os.Setenv(item.key, v)
				break
			}
		}
	}
}

// MigrateFile adds TERVION_* keys next to legacy keys in an env file. The
// legacy lines are kept intentionally so that a binary rollback still reads
// the same deployment configuration. Returns the number of keys added/filled.
func MigrateFile(path string) (int, error) {
	return MigrateFileExcept(path)
}

// MigrateFileExcept is MigrateFile with specific new key names skipped.
// It is used for .env: the encryption master key belongs only in .env.secret,
// so it must never be copied into .env as a side effect of key migration.
func MigrateFileExcept(path string, skip ...string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	lines := strings.Split(string(data), "\n")
	values := parseLines(lines)
	skipKeys := make(map[string]bool, len(skip))
	for _, key := range skip {
		skipKeys[key] = true
	}

	changed := 0
	for _, item := range mappings {
		if skipKeys[item.key] {
			continue
		}
		if values[item.key] != "" {
			continue
		}
		legacyKey, legacyValue := firstLegacyValue(values, item.legacy)
		if legacyKey == "" || legacyValue == "" {
			continue
		}
		// New key exists but is empty: fill it in place.
		if idx := lineIndex(lines, item.key); idx >= 0 {
			lines[idx] = item.key + "=" + legacyValue
			values[item.key] = legacyValue
			changed++
			continue
		}
		// Insert right after the legacy line so the pair stays together.
		idx := lineIndex(lines, legacyKey)
		line := item.key + "=" + legacyValue
		lines = append(lines[:idx+1], append([]string{line}, lines[idx+1:]...)...)
		values[item.key] = legacyValue
		changed++
	}
	if changed == 0 {
		return 0, nil
	}
	if err := writeAtomic(path, strings.Join(lines, "\n")); err != nil {
		return 0, err
	}
	return changed, nil
}

// SetValue updates key in an env file. Every legacy spelling already present
// in the file is updated to the same value; the primary key is appended when
// missing. This keeps old and new names in sync for rollback compatibility.
func SetValue(path, key, value string) error {
	return setValue(path, key, value, true)
}

// SetValueExact updates only the given key. Used when deliberately preserving a
// pre-existing legacy key that already has a different value.
func SetValueExact(path, key, value string) error {
	return setValue(path, key, value, false)
}

func setValue(path, key, value string, mirror bool) error {
	keys := []string{key}
	if mirror {
		keys = append(keys, LegacyKeys(key)...)
	}
	return setValues(path, keys, value)
}

// SetPairValue writes key and alias with the same value. It is used for the
// encryption master key in .env.secret so that both the TERVION spelling and
// the CoreFusion legacy spelling always carry the same key. Existing missing
// keys are appended; both are updated atomically (0600).
func SetPairValue(path, key, alias, value string) error {
	keys := []string{key}
	if alias != "" && alias != key {
		keys = append(keys, alias)
	}
	return setValues(path, keys, value)
}

func setValues(path string, keys []string, value string) error {
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	lines := strings.Split(string(data), "\n")
	wanted := make(map[string]bool, len(keys))
	for _, k := range keys {
		if k != "" {
			wanted[k] = true
		}
	}
	found := make(map[string]bool, len(wanted))
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		parts := strings.SplitN(trimmed, "=", 2)
		if len(parts) != 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		if !wanted[name] {
			continue
		}
		lines[i] = name + "=" + value
		found[name] = true
	}
	missing := make([]string, 0, len(keys))
	for _, k := range keys {
		if k != "" && !found[k] {
			missing = append(missing, k+"="+value)
		}
	}
	if len(missing) > 0 {
		if len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = append(lines[:len(lines)-1], append(missing, "")...)
		} else {
			lines = append(append(lines, missing...), "")
		}
	}
	return writeAtomic(path, strings.Join(lines, "\n"))
}

func parseLines(lines []string) map[string]string {
	values := make(map[string]string)
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		parts := strings.SplitN(trimmed, "=", 2)
		if len(parts) == 2 {
			values[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return values
}

func firstLegacyValue(values map[string]string, legacy []string) (string, string) {
	for _, old := range legacy {
		if values[old] != "" {
			return old, values[old]
		}
	}
	return "", ""
}

func lineIndex(lines []string, key string) int {
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		parts := strings.SplitN(trimmed, "=", 2)
		if len(parts) == 2 && strings.TrimSpace(parts[0]) == key {
			return i
		}
	}
	return -1
}

// writeAtomic writes the file through a same-directory temp file so a crash
// cannot leave a truncated .env. Secrets files are always 0600.
func writeAtomic(path, content string) error {
	dir := filepath.Dir(path)
	if dir == "" {
		dir = "."
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file for %s: %w", path, err)
	}
	tmpPath := tmp.Name()
	cleanup := func(err error) error {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		return cleanup(err)
	}
	if _, err := tmp.WriteString(content); err != nil {
		return cleanup(err)
	}
	if err := tmp.Sync(); err != nil {
		return cleanup(err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
}

// Scan is a small helper shared by callers that need key/value pairs without
// pulling in another parser.
func Scan(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			out[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return out, scanner.Err()
}
