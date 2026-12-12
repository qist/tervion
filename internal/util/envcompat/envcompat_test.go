package envcompat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetPrefersNewName(t *testing.T) {
	t.Setenv(DBDSN, "new")
	t.Setenv("CF_DB_DSN", "old")
	if got := Get(DBDSN); got != "new" {
		t.Fatalf("Get = %q, want new", got)
	}
}

func TestGetFallsBackToLegacy(t *testing.T) {
	t.Setenv(DBDSN, "")
	t.Setenv("CF_DB_DSN", "old")
	if got := Get(DBDSN); got != "old" {
		t.Fatalf("Get = %q, want old", got)
	}
}

func TestMigrateFileAddsNewAndKeepsLegacy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "# keep me\nSAFE_PATHS=data\nCF_DB_DSN=mysql://u:p@tcp(127.0.0.1:3306)/x\nCF_SECRET_ENCRYPTION_KEY=abc\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	n, err := MigrateFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("migrated %d keys, want 2", n)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	for _, want := range []string{
		"# keep me",
		"CF_DB_DSN=mysql://u:p@tcp(127.0.0.1:3306)/x",
		"TERVION_DB_DSN=mysql://u:p@tcp(127.0.0.1:3306)/x",
		"CF_SECRET_ENCRYPTION_KEY=abc",
		"TERVION_SECRET_ENCRYPTION_KEY=abc",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("migrated file missing %q:\n%s", want, text)
		}
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v (err=%v), want 0600", info.Mode().Perm(), err)
	}
}

func TestMigrateFileFillsEmptyNewKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "TERVION_DB_DSN=\nCF_DB_DSN=old-dsn\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := MigrateFile(path); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if !strings.Contains(string(got), "TERVION_DB_DSN=old-dsn") {
		t.Fatalf("empty new key was not filled:\n%s", got)
	}
	if strings.Count(string(got), "TERVION_DB_DSN=") != 1 {
		t.Fatalf("duplicate new key:\n%s", got)
	}
}

func TestMigrateFileNoopWhenAlreadyMigrated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "TERVION_DB_DSN=new\nCF_DB_DSN=old\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	n, err := MigrateFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("migrated %d keys, want 0", n)
	}
}

// 主密钥不允许被 MigrateFile 顺带复制进 .env（它只属于 .env.secret）。
func TestMigrateFileExceptSkipsSecretKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "CF_DB_DSN=old-dsn\nCF_SECRET_ENCRYPTION_KEY=secret\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := MigrateFileExcept(path, SecretEncryptionKey); err != nil {
		t.Fatal(err)
	}
	values, err := Scan(path)
	if err != nil {
		t.Fatal(err)
	}
	if values[DBDSN] != "old-dsn" {
		t.Fatalf("%s = %q, want old-dsn", DBDSN, values[DBDSN])
	}
	if _, ok := values[SecretEncryptionKey]; ok {
		t.Fatalf("%s must not be copied into .env: %#v", SecretEncryptionKey, values)
	}
	if values["CF_SECRET_ENCRYPTION_KEY"] != "secret" {
		t.Fatalf("legacy secret key lost: %#v", values)
	}
}

// SetPairValue 把新旧两个键写成同值；用于 .env.secret 的密钥对。
func TestSetPairValue(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env.secret")
	if err := SetPairValue(path, SecretEncryptionKey, "CF_SECRET_ENCRYPTION_KEY", "abc"); err != nil {
		t.Fatal(err)
	}
	values, err := Scan(path)
	if err != nil {
		t.Fatal(err)
	}
	if values[SecretEncryptionKey] != "abc" || values["CF_SECRET_ENCRYPTION_KEY"] != "abc" {
		t.Fatalf("pair mismatch: %#v", values)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v (err=%v), want 0600", info.Mode().Perm(), err)
	}
}

func TestSetValueUpdatesLegacySpelling(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte("CF_DB_MAX_OPEN_CONNS=10\nOTHER=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SetValue(path, DBMaxOpenConns, "50"); err != nil {
		t.Fatal(err)
	}
	values, err := Scan(path)
	if err != nil {
		t.Fatal(err)
	}
	if values[DBMaxOpenConns] != "50" || values["CF_DB_MAX_OPEN_CONNS"] != "50" {
		t.Fatalf("new/legacy values not synced: %#v", values)
	}
	if values["OTHER"] != "1" {
		t.Fatalf("unrelated key lost: %#v", values)
	}
}

func TestNormalizeMap(t *testing.T) {
	m := map[string]string{"CF_DB_DSN": "old", "TERVION_DB_TYPE": "mysql"}
	NormalizeMap(m)
	if m[DBDSN] != "old" {
		t.Fatalf("%s = %q, want old", DBDSN, m[DBDSN])
	}
	if m[DBType] != "mysql" {
		t.Fatalf("%s = %q, want mysql", DBType, m[DBType])
	}
}

func TestPrimaryKey(t *testing.T) {
	if got, ok := PrimaryKey("CF_SECRET_ENCRYPTION_KEY"); !ok || got != SecretEncryptionKey {
		t.Fatalf("PrimaryKey = %q, %v", got, ok)
	}
}
