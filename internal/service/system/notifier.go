package system

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"github.com/qist/tervion/internal/model/entity"
)

const (
	webhookTimeout     = 15 * time.Second
	webhookMaxRespBody = 512
)

// webhookPayload 是通用 Webhook 通知的 JSON 请求体。
type webhookPayload struct {
	Source  string `json:"source"`
	Event   string `json:"event"`
	Title   string `json:"title"`
	Message string `json:"message"`
	Time    string `json:"time"`
}

// Notifier handles sending notifications via Telegram, Email and Webhook.
type Notifier struct {
	settingSvc *SettingService
}

// NewNotifier creates a new notifier.
func NewNotifier(settingSvc *SettingService) *Notifier {
	return &Notifier{settingSvc: settingSvc}
}

// SendTelegram sends a message via Telegram bot.
func (n *Notifier) SendTelegram(ctx context.Context, message string) error {
	config, err := n.settingSvc.GetNotificationConfig(ctx)
	if err != nil {
		return fmt.Errorf("get config: %w", err)
	}
	if !config.TelegramEnabled {
		return fmt.Errorf("telegram not enabled")
	}
	if config.TelegramBotToken == "" || config.TelegramChatID == "" {
		return fmt.Errorf("telegram not configured")
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", config.TelegramBotToken)
	payload := fmt.Sprintf(`{"chat_id":"%s","text":"%s"}`, config.TelegramChatID, escapeJSON(message))

	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("telegram API returned %d", resp.StatusCode)
	}
	return nil
}

// SendEmail sends an email via SMTP.
func (n *Notifier) SendEmail(ctx context.Context, to, subject, body string) error {
	config, err := n.settingSvc.GetNotificationConfig(ctx)
	if err != nil {
		return fmt.Errorf("get config: %w", err)
	}
	if !config.SMTPEnabled {
		return fmt.Errorf("smtp not enabled")
	}
	if config.SMTPHost == "" {
		return fmt.Errorf("smtp not configured")
	}

	addr := config.SMTPHost + ":" + config.SMTPPort

	var auth smtp.Auth
	if config.SMTPUser != "" && config.SMTPPass != "" {
		auth = smtp.PlainAuth("", config.SMTPUser, config.SMTPPass, config.SMTPHost)
	}

	from := config.SMTPFrom
	if from == "" {
		from = config.SMTPUser
	}

	msg := []byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s", from, to, subject, body))

	return smtp.SendMail(addr, auth, from, []string{to}, msg)
}

// SendTemplateNotification sends a notification using a template.
func (n *Notifier) SendTemplateNotification(ctx context.Context, tmpl *entity.NotificationTemplate, vars map[string]string) error {
	content := tmpl.Content
	subject := tmpl.Subject
	for k, v := range vars {
		content = strings.ReplaceAll(content, "{"+k+"}", v)
		subject = strings.ReplaceAll(subject, "{"+k+"}", v) // 标题同样渲染变量
	}

	if tmpl.Type == "webhook" {
		title := subject
		if title == "" {
			title = tmpl.Name
		}
		return n.SendWebhook(ctx, tmpl.Name, title, content)
	}
	if tmpl.Type == "telegram" {
		// Send to configured chat ID
		return n.SendTelegram(ctx, content)
	}
	if tmpl.Type == "email" {
		if subject == "" {
			subject = "TERVION Notification"
		}
		// Get recipients from template
		recipients := parseRecipients(tmpl.Recipients)
		if len(recipients) == 0 {
			// Fallback to SMTP from address
			config, err := n.settingSvc.GetNotificationConfig(ctx)
			if err != nil {
				return err
			}
			recipients = []string{config.SMTPFrom}
		}
		// Send to each recipient
		var errs []string
		for _, to := range recipients {
			to = strings.TrimSpace(to)
			if to == "" {
				continue
			}
			if err := n.SendEmail(ctx, to, subject, content); err != nil {
				errs = append(errs, err.Error())
			}
		}
		if len(errs) > 0 {
			return fmt.Errorf("email errors: %s", strings.Join(errs, "; "))
		}
		return nil
	}

	return fmt.Errorf("unknown template type: %s", tmpl.Type)
}

// validateWebhookURL 只接受带 host 的 http/https 地址；内网/回环地址允许（自建 Webhook 常见）。
func validateWebhookURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("invalid webhook url: must be http(s) with a host")
	}
	return u.String(), nil
}

// signWebhookBody 计算 HMAC-SHA256 签名（十六进制，前缀 sha256=）。
func signWebhookBody(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// postWebhook 执行一次 Webhook POST；secret 非空时附带 X-Tervion-Signature-256 头。
func postWebhook(ctx context.Context, targetURL, secret string, payload webhookPayload) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "TERVION-Notifier/1")
	if secret != "" {
		req.Header.Set("X-Tervion-Signature-256", signWebhookBody(secret, body))
	}
	client := &http.Client{Timeout: webhookTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, webhookMaxRespBody))
		hint := strings.TrimSpace(string(msg))
		if hint != "" {
			return fmt.Errorf("webhook returned HTTP %d: %s", resp.StatusCode, hint)
		}
		return fmt.Errorf("webhook returned HTTP %d", resp.StatusCode)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return nil
}

// SendWebhook 按设置里的 Webhook 渠道发送一条通知（需 notify.webhook_enabled=true）。
func (n *Notifier) SendWebhook(ctx context.Context, event, title, message string) error {
	config, err := n.settingSvc.GetNotificationConfig(ctx)
	if err != nil {
		return fmt.Errorf("get config: %w", err)
	}
	if !config.WebhookEnabled {
		return fmt.Errorf("webhook not enabled")
	}
	targetURL, err := validateWebhookURL(config.WebhookURL)
	if err != nil {
		return err
	}
	return postWebhook(ctx, targetURL, config.WebhookSecret, webhookPayload{
		Source:  "tervion",
		Event:   event,
		Title:   title,
		Message: message,
		Time:    time.Now().Format(time.RFC3339),
	})
}

// TestWebhook 用给定配置发送一条测试 Webhook（不依赖已保存的启停开关）。
func (s *SettingService) TestWebhook(ctx context.Context, config *NotificationConfig) error {
	targetURL, err := validateWebhookURL(config.WebhookURL)
	if err != nil {
		return err
	}
	return postWebhook(ctx, targetURL, config.WebhookSecret, webhookPayload{
		Source:  "tervion",
		Event:   "test",
		Title:   "TERVION Webhook Test",
		Message: "This is a test message from TERVION.",
		Time:    time.Now().Format(time.RFC3339),
	})
}

// parseRecipients splits comma-separated recipients.
func parseRecipients(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// escapeJSON escapes special characters for JSON string.
func escapeJSON(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, "\r", `\r`)
	s = strings.ReplaceAll(s, "\t", `\t`)
	return s
}
