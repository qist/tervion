package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	seccrypto "github.com/qist/tervion/internal/security/crypto"
	"github.com/qist/tervion/internal/util/envcompat"
)

// 审计 v5 P-4：`.env` 里可能含 JWT_SECRET / CF_SECRET_ENCRYPTION_KEY，写它时权限必须是 0600；
// 且**已存在的**文件也要被改成 0600（os.WriteFile 对已存在文件不改权限 ✗）。
func TestSaveEnvValueUses0600AndFixesExistingFile(t *testing.T) {
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	// ① 新建：0600 + 内容正确
	saveEnvValue("JWT_SECRET", "secret-1")
	info, err := os.Stat(".env")
	if err != nil {
		t.Fatalf(".env 未创建：%v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf(".env 权限应为 0600，实际 %v", info.Mode().Perm())
	}
	data, _ := os.ReadFile(".env")
	if !strings.Contains(string(data), "JWT_SECRET=secret-1") {
		t.Errorf(".env 内容不对：%q", data)
	}

	// ② 已存在且权限是 0644（老部署的情况）→ 写入后必须被收紧到 0600
	if err := os.Chmod(".env", 0644); err != nil {
		t.Fatal(err)
	}
	saveEnvValue("JWT_SECRET", "secret-2")
	info, err = os.Stat(".env")
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("已存在的 .env 也应收紧到 0600，实际 %v", info.Mode().Perm())
	}
	data, _ = os.ReadFile(".env")
	if !strings.Contains(string(data), "JWT_SECRET=secret-2") {
		t.Errorf("值应被更新：%q", data)
	}
	// 不应把同一个 key 写两遍
	if strings.Count(string(data), "JWT_SECRET=") != 1 {
		t.Errorf("同一 key 只应出现一次：%q", data)
	}
	_ = filepath.Join(dir, ".env")
}

// 启动时自动为 CoreFusion 旧键补一份 TERVION_* 键；系统环境变量仍然优先于
// .env（与升级前行为一致），旧键保留以支持回滚。
func TestLoadEnvMigratesLegacyKeysAndKeepsSystemPrecedence(t *testing.T) {
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	t.Setenv(envcompat.DBDSN, "from-system")
	t.Setenv("CF_DB_DSN", "")
	if err := os.WriteFile(".env", []byte("CF_DB_DSN=from-file\nCF_DB_MAX_OPEN_CONNS=12\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	env := loadEnv()
	if got := env[envcompat.DBDSN]; got != "from-system" {
		t.Fatalf("%s = %q, want from-system (process env wins)", envcompat.DBDSN, got)
	}
	if got := env[envcompat.DBMaxOpenConns]; got != "12" {
		t.Fatalf("%s = %q, want 12 (migrated from CF_DB_MAX_OPEN_CONNS)", envcompat.DBMaxOpenConns, got)
	}
	data, err := os.ReadFile(".env")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"CF_DB_DSN=from-file", "TERVION_DB_DSN=from-file", "TERVION_DB_MAX_OPEN_CONNS=12"} {
		if !strings.Contains(text, want) {
			t.Fatalf(".env missing %q:\n%s", want, text)
		}
	}
}

// `.env` 与 `.env.secret` 都有主密钥但值不同时，必须沿用旧版行为：
// `.env` 优先。否则升级后进程会静默换钥，历史密文看起来像全部丢失。
func TestLoadEnvPrefersDotEnvKeyOverSecretFile(t *testing.T) {
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	const keyA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const keyB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	t.Setenv(envcompat.SecretEncryptionKey, "")
	t.Setenv("CF_SECRET_ENCRYPTION_KEY", "")
	if err := os.WriteFile(".env", []byte("SAFE_PATHS=data\nCF_SECRET_ENCRYPTION_KEY="+keyA+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".env.secret", []byte("CF_SECRET_ENCRYPTION_KEY="+keyB+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	env := loadEnv()
	if got := env[envcompat.SecretEncryptionKey]; got != keyA {
		t.Fatalf("%s = %q, want .env key %q", envcompat.SecretEncryptionKey, got, keyA)
	}
	if got := os.Getenv(envcompat.SecretEncryptionKey); got != keyA {
		t.Fatalf("process env %s = %q, want %q", envcompat.SecretEncryptionKey, got, keyA)
	}
	// 冲突时不允许改写任何一边；旧键值原样保留供人工处理。
	if got := seccrypto.ReadSecretEnvValue("CF_SECRET_ENCRYPTION_KEY"); got != keyB {
		t.Fatalf(".env.secret key = %q, want untouched %q", got, keyB)
	}
	if got := seccrypto.ReadEnvFileValue(".env", "CF_SECRET_ENCRYPTION_KEY"); got != keyA {
		t.Fatalf(".env key = %q, want untouched %q", got, keyA)
	}
}

// 启动时会自动把"已存在但权限过宽"的 .env 收紧到 0600（老部署升级路径）。
func TestHardenDotEnvPermissions(t *testing.T) {
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)

	// 0644 的老文件 → 收紧到 0600
	if err := os.WriteFile(".env", []byte("JWT_SECRET=x\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hardenDotEnvPermissions()
	info, err := os.Stat(".env")
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("过宽的 .env 应收紧到 0600，实际 %v", info.Mode().Perm())
	}
	// 内容不能被改动（只改权限）
	data, _ := os.ReadFile(".env")
	if string(data) != "JWT_SECRET=x\n" {
		t.Errorf("只应改权限、不动内容：%q", data)
	}

	// 已经是 0600 → 保持不变；没有 .env 时也不应报错
	if err := os.Chmod(".env", 0600); err != nil {
		t.Fatal(err)
	}
	hardenDotEnvPermissions()
	if info, _ = os.Stat(".env"); info.Mode().Perm() != 0600 {
		t.Errorf("已是 0600 不应被改动，实际 %v", info.Mode().Perm())
	}
	if err := os.Remove(".env"); err != nil {
		t.Fatal(err)
	}
	hardenDotEnvPermissions() // 不应 panic / 报错
}
