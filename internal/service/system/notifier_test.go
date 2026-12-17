package system

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/qist/tervion/internal/model/entity"
	"github.com/qist/tervion/internal/store/repository"

	sqlite "github.com/qist/sqlite"
	"gorm.io/gorm"
)

func newNotifierTestService(t *testing.T) *SettingService {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&entity.SystemSetting{}, &entity.NotificationTemplate{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return NewSettingService(repository.NewSystemSettingRepository(db), repository.NewNotificationTemplateRepository(db))
}

func TestSendWebhookPayloadAndSignature(t *testing.T) {
	t.Setenv("CF_SECRET_ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	var (
		gotBody   []byte
		gotSig    string
		gotUA     string
		gotMethod string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotUA = r.Header.Get("User-Agent")
		gotSig = r.Header.Get("X-Tervion-Signature-256")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	svc := newNotifierTestService(t)
	ctx := context.Background()
	if err := svc.UpdateNotificationConfig(ctx, &NotificationConfig{
		WebhookEnabled: true,
		WebhookURL:     srv.URL,
		WebhookSecret:  "s3cret",
	}); err != nil {
		t.Fatalf("save config: %v", err)
	}
	n := NewNotifier(svc)
	tmpl := &entity.NotificationTemplate{
		Name:    "节点资源告警",
		Type:    "webhook",
		Subject: "告警：{node}",
		Content: "节点 {node} 的 {metric} 达到 {value}%",
	}
	if err := n.SendTemplateNotification(ctx, tmpl, map[string]string{
		"node": "node-01", "metric": "CPU", "value": "95.2",
	}); err != nil {
		t.Fatalf("send template: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q, want POST", gotMethod)
	}
	if gotUA != "TERVION-Notifier/1" {
		t.Fatalf("User-Agent = %q", gotUA)
	}
	if want := signWebhookBody("s3cret", gotBody); gotSig != want {
		t.Fatalf("signature = %q, want %q", gotSig, want)
	}
	var payload webhookPayload
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("decode body: %v (%s)", err, string(gotBody))
	}
	if payload.Source != "tervion" || payload.Event != "节点资源告警" ||
		payload.Title != "告警：node-01" || payload.Message != "节点 node-01 的 CPU 达到 95.2%" {
		t.Fatalf("unexpected payload: %+v", payload)
	}
	if payload.Time == "" {
		t.Fatal("payload time is empty")
	}
}

func TestSendWebhookNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()
	svc := newNotifierTestService(t)
	ctx := context.Background()
	if err := svc.UpdateNotificationConfig(ctx, &NotificationConfig{WebhookEnabled: true, WebhookURL: srv.URL}); err != nil {
		t.Fatalf("save config: %v", err)
	}
	err := NewNotifier(svc).SendWebhook(ctx, "test", "title", "message")
	if err == nil || !strings.Contains(err.Error(), "HTTP 500") || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected HTTP 500 error with body, got %v", err)
	}
}

func TestSendWebhookDisabled(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	svc := newNotifierTestService(t)
	ctx := context.Background()
	if err := svc.UpdateNotificationConfig(ctx, &NotificationConfig{WebhookEnabled: false, WebhookURL: srv.URL}); err != nil {
		t.Fatalf("save config: %v", err)
	}
	err := NewNotifier(svc).SendWebhook(ctx, "test", "title", "message")
	if err == nil || !strings.Contains(err.Error(), "not enabled") {
		t.Fatalf("expected not enabled error, got %v", err)
	}
	if atomic.LoadInt32(&calls) != 0 {
		t.Fatal("disabled webhook must not call HTTP endpoint")
	}
}

func TestValidateWebhookURL(t *testing.T) {
	for _, good := range []string{"https://example.com/hook", "http://127.0.0.1:9000/hook"} {
		if _, err := validateWebhookURL(good); err != nil {
			t.Errorf("%q should be valid, got %v", good, err)
		}
	}
	for _, bad := range []string{"", "ftp://example.com/hook", "file:///etc/passwd", "https://", "javascript:alert(1)"} {
		if _, err := validateWebhookURL(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestValidateTemplateType(t *testing.T) {
	for _, good := range []string{"telegram", "email", "webhook"} {
		if err := validateTemplateType(&entity.NotificationTemplate{Type: good}); err != nil {
			t.Errorf("%q should be valid: %v", good, err)
		}
	}
	if err := validateTemplateType(&entity.NotificationTemplate{Type: "sms"}); err == nil {
		t.Error("unknown template type must be rejected")
	}
}
