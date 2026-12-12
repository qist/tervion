package bootstrap

import (
	"context"
	"os"
	"strings"
	"testing"

	seccrypto "github.com/qist/tervion/internal/security/crypto"
)

// 向导第 3 步展示/下载的密钥必须与 Complete 落盘的一致。
//
// 以前的实现里 `d.AutoGenerateSecrets` 默认 true，Complete 会再生成一把新密钥：
// 用户在配置清单里下载的 .env.secret 与最终 .env.secret 不同，按下载文件备份后
// 还原时 CA 私钥/DB DSN/第三方密钥全部解不开。
func TestCompleteKeepsDraftSecretKey(t *testing.T) {
	chdir(t)
	dataDir := t.TempDir()
	d := NewDraft(dataDir)
	d.DataDir = dataDir
	d.ListenPort = "18081"
	d.AdminUsername = "cf_key_test"
	d.AdminPassword = "StrongPass1!"
	d.ProxyType = ProxyNone
	d.SubscriptionPort = "0"
	d.PortalPort = "0"

	want := strings.TrimSpace(d.SecretEncryptionKey)
	if len(want) != 64 {
		t.Fatalf("NewDraft key = %q (len %d), want 64 hex", want, len(want))
	}

	if err := Complete(context.Background(), dataDir, d); err != nil {
		t.Fatalf("complete: %v", err)
	}

	got := strings.TrimSpace(seccrypto.ReadSecretEnvValue(seccrypto.SecretEncryptionKeyName))
	if got != want {
		t.Fatalf(".env.secret 密钥 = %q, 与向导展示的 %q 不一致（下载的备份将无法解密）", got, want)
	}
	if b, err := os.ReadFile(".env.secret"); err != nil || !strings.Contains(string(b), seccrypto.SecretEncryptionKeyName+"="+want) {
		t.Fatalf(".env.secret 内容异常: %v %q", err, string(b))
	}
}

// reset-init 只删 .env、保留数据目录；重新初始化必须复用 .env.secret 里
// 已有的主密钥，否则新随机密钥会把库里所有 enc: 密文变成永久不可解。
func TestNewDraftReusesExistingEncryptionKey(t *testing.T) {
	chdir(t)
	const oldKey = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if err := os.WriteFile(".env.secret", []byte(seccrypto.LegacySecretEncryptionKeyName+"="+oldKey+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	d := NewDraft(t.TempDir())
	if d.SecretEncryptionKey != oldKey {
		t.Fatalf("NewDraft generated a new key %q, want existing %q", d.SecretEncryptionKey, oldKey)
	}
}

// 老 .env.secret 只有旧键名时，初始化保存后新旧键名必须同时存在且值不变。
func TestSaveEnvKeepsExistingKeyAndWritesBothNames(t *testing.T) {
	chdir(t)
	const oldKey = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	if err := os.WriteFile(".env.secret", []byte(seccrypto.LegacySecretEncryptionKeyName+"="+oldKey+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	d := NewDraft(t.TempDir())
	if d.SecretEncryptionKey != oldKey {
		t.Fatalf("draft key = %q, want %q", d.SecretEncryptionKey, oldKey)
	}
	if err := SaveEnv(t.TempDir(), d); err != nil {
		t.Fatalf("SaveEnv: %v", err)
	}
	if got := seccrypto.ReadSecretEnvValue(seccrypto.SecretEncryptionKeyName); got != oldKey {
		t.Fatalf("new key = %q, want %q", got, oldKey)
	}
	if got := seccrypto.ReadSecretEnvValue(seccrypto.LegacySecretEncryptionKeyName); got != oldKey {
		t.Fatalf("legacy key = %q, want %q", got, oldKey)
	}
}
