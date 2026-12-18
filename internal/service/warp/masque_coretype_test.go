package warp

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	crand "crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/qist/tervion/internal/model/entity"
)

func masqueCfgWithValidKeys(t *testing.T) *entity.WarpConfig {
	t.Helper()
	clientKey, err := ecdsa.GenerateKey(elliptic.P256(), crand.Reader)
	if err != nil {
		t.Fatalf("generate client key: %v", err)
	}
	clientDER, err := x509.MarshalECPrivateKey(clientKey)
	if err != nil {
		t.Fatalf("marshal client key: %v", err)
	}
	edgeKey, err := ecdsa.GenerateKey(elliptic.P256(), crand.Reader)
	if err != nil {
		t.Fatalf("generate edge key: %v", err)
	}
	edgeDER, err := x509.MarshalPKIXPublicKey(&edgeKey.PublicKey)
	if err != nil {
		t.Fatalf("marshal edge key: %v", err)
	}
	return &entity.WarpConfig{
		ServerID:      6,
		CoreType:      "singbox",
		Status:        "registered",
		PrivateKey:    base64.StdEncoding.EncodeToString(clientDER),
		PublicKey:     base64.StdEncoding.EncodeToString(edgeDER),
		TunnelType:    "masque",
		Endpoint:      "162.159.198.2",
		EndpointPorts: "443, 500, 8443",
		AddressIPv4:   "172.16.0.2",
		AddressIPv6:   "2606:4700:110:8a36::2",
	}
}

// MASQUE 只接受明确的核心类型：空类型/未知核心会被拒绝。
func TestRegisterMasqueRejectsUnknownCore(t *testing.T) {
	svc, _ := newMasqueTestService(t)

	for _, coreType := range []string{"", "MIHOMO", "XRAY-WRONG"} {
		if _, err := svc.RegisterMasque(1, coreType, ""); err == nil {
			t.Errorf("core_type=%q 应被拒绝", coreType)
		} else if !strings.Contains(err.Error(), "仅支持 xray 或 singbox") {
			t.Errorf("core_type=%q 错误信息不明确: %v", coreType, err)
		}
	}
}

// sing-box 的 MASQUE 记录必须写到 endpoint_configs，不能污染 xray 出站表。
func TestCreateMasqueOutboundSingboxWritesEndpoint(t *testing.T) {
	svc, outRepo := newMasqueTestService(t)
	ctx := context.Background()

	cfg := masqueCfgWithValidKeys(t)
	if err := svc.repo.Create(ctx, cfg); err != nil {
		t.Fatalf("create masque cfg: %v", err)
	}

	first, err := svc.CreateMasqueOutbound(6, cfg.ID, MasqueOutboundInput{Tag: "warp-masque"})
	if err != nil {
		t.Fatalf("create singbox masque endpoint: %v", err)
	}
	if first.CoreType != "singbox" {
		t.Errorf("result core_type = %q", first.CoreType)
	}
	outList, err := outRepo.List(ctx, 6, "xray")
	if err != nil {
		t.Fatalf("list outbounds: %v", err)
	}
	if len(outList) != 0 {
		t.Fatalf("不应写入 xray 出站表，实际 %d 条", len(outList))
	}
	eps, err := svc.endpointRepo.List(ctx, 6, "singbox")
	if err != nil {
		t.Fatalf("list endpoints: %v", err)
	}
	if len(eps) != 1 {
		t.Fatalf("endpoint 数量 = %d, want 1", len(eps))
	}
	if eps[0].EndpointType != "masque-client" || eps[0].Tag != "warp-masque" || !eps[0].Enabled {
		t.Errorf("endpoint = %+v", eps[0])
	}
	if !strings.Contains(eps[0].ConfigJSON, `"masque-client"`) || !strings.Contains(eps[0].ConfigJSON, `"172.16.0.2/32"`) {
		t.Errorf("endpoint config missing expected fields: %s", eps[0].ConfigJSON)
	}

	second, err := svc.CreateMasqueOutbound(6, cfg.ID, MasqueOutboundInput{Tag: "warp-masque"})
	if err != nil {
		t.Fatalf("create second endpoint: %v", err)
	}
	if second.Tag != "warp-masque-2" {
		t.Errorf("duplicate tag not resolved: %q", second.Tag)
	}
}

func TestBuildSingboxMasqueEndpointConfig(t *testing.T) {
	cfg := masqueCfgWithValidKeys(t)
	cfg.ID = 42

	ep, tag, err := BuildSingboxMasqueEndpointConfig(cfg, MasqueOutboundInput{Tag: "warp-masque"})
	if err != nil {
		t.Fatalf("build config: %v", err)
	}
	if tag != "warp-masque" {
		t.Errorf("tag = %q", tag)
	}
	if ep["type"] != "masque-client" || ep["server"] != "162.159.198.2" || ep["server_port"] != 443 {
		t.Errorf("basic fields = %#v", ep)
	}
	if ep["protocol"] != "cf-connect-ip" || ep["path"] != "/" || ep["version"] != 3 {
		t.Errorf("masque fields = %#v", ep)
	}
	headers, _ := ep["headers"].(map[string]string)
	if headers["Host"] != masqueConnectSNI {
		t.Errorf("headers = %#v", ep["headers"])
	}
	addresses, _ := ep["address"].([]string)
	if len(addresses) != 2 || addresses[0] != "172.16.0.2/32" || addresses[1] != "2606:4700:110:8a36::2/128" {
		t.Errorf("address = %#v", ep["address"])
	}
	tls, ok := ep["tls"].(map[string]interface{})
	if !ok {
		t.Fatalf("tls missing: %#v", ep["tls"])
	}
	if tls["enabled"] != true || tls["server_name"] != masqueConnectSNI {
		t.Errorf("tls basic = %#v", tls)
	}
	alpn, _ := tls["alpn"].([]string)
	if len(alpn) != 1 || alpn[0] != "h3" {
		t.Errorf("tls alpn = %#v", tls["alpn"])
	}
	certLines, _ := tls["client_certificate"].([]string)
	if len(certLines) < 2 || !strings.Contains(strings.Join(certLines, "\n"), "BEGIN CERTIFICATE") {
		t.Errorf("client_certificate = %#v", tls["client_certificate"])
	}
	keyLines, _ := tls["client_key"].([]string)
	if len(keyLines) < 2 || !strings.Contains(strings.Join(keyLines, "\n"), "EC PRIVATE KEY") {
		t.Errorf("client_key = %#v", tls["client_key"])
	}
	pins, _ := tls["certificate_public_key_sha256"].([]string)
	if len(pins) != 1 || pins[0] == "" {
		t.Errorf("certificate_public_key_sha256 = %#v", tls["certificate_public_key_sha256"])
	}

	// h2 回退：version=2 + plain CONNECT + 关闭 Context ID + Cloudflare 专用头
	epH2, _, err := BuildSingboxMasqueEndpointConfig(cfg, MasqueOutboundInput{ALPN: []string{"h2"}, Port: 8443})
	if err != nil {
		t.Fatalf("build h2 config: %v", err)
	}
	if epH2["version"] != 2 || epH2["server_port"] != 8443 || epH2["http2_connect_mode"] != "plain" {
		t.Errorf("h2 config = %#v", epH2)
	}
	if epH2["capsule_include_context_id"] != false {
		t.Errorf("h2 capsule_include_context_id = %#v, want false", epH2["capsule_include_context_id"])
	}
	headersH2, _ := epH2["headers"].(map[string]string)
	if headersH2["Host"] != masqueConnectSNI || headersH2["Cf-Connect-Proto"] != "cf-connect-ip" || headersH2["Pq-Enabled"] != "false" {
		t.Errorf("h2 headers = %#v", epH2["headers"])
	}
	tlsH2 := epH2["tls"].(map[string]interface{})
	alpnH2, _ := tlsH2["alpn"].([]string)
	if len(alpnH2) != 1 || alpnH2[0] != "h2" {
		t.Errorf("h2 alpn = %#v", tlsH2["alpn"])
	}

	// 没有分配地址时不能生成（WARP 不下发 ADDRESS_ASSIGN，sing-box 会永远不 ready）
	noAddr := masqueCfgWithValidKeys(t)
	noAddr.AddressIPv4 = ""
	noAddr.AddressIPv6 = ""
	if _, _, err := BuildSingboxMasqueEndpointConfig(noAddr, MasqueOutboundInput{}); err == nil {
		t.Error("expected error when assigned addresses missing")
	}
}

// EnsureOutbound(singbox, masque) 已存在同 tag 端点时直接复用，不重复注册。
func TestEnsureSingboxMasqueReusesEndpoint(t *testing.T) {
	svc, _ := newMasqueTestService(t)
	ctx := context.Background()

	ep := &entity.EndpointConfig{
		ServerID: 8, CoreType: "singbox", EndpointType: "masque-client",
		Tag: MasqueOutboundTag, ConfigJSON: `{"type":"masque-client","tag":"warp-masque"}`,
		Enabled: true,
	}
	if err := svc.endpointRepo.Create(ctx, ep); err != nil {
		t.Fatalf("create endpoint: %v", err)
	}
	res, err := svc.EnsureOutbound(ctx, 8, "singbox", "masque")
	if err != nil {
		t.Fatalf("EnsureOutbound: %v", err)
	}
	if res.Tag != MasqueOutboundTag || res.Created || res.Mode != "masque" {
		t.Errorf("result = %+v", res)
	}
}

func TestGetMasqueStatusDerivesSingboxTLS(t *testing.T) {
	svc, _ := newMasqueTestService(t)
	ctx := context.Background()

	cfg := masqueCfgWithValidKeys(t)
	if err := svc.repo.Create(ctx, cfg); err != nil {
		t.Fatalf("create masque cfg: %v", err)
	}
	// 再放一条 xray 记录，按 core_type 隔离
	other := masqueCfgWithValidKeys(t)
	other.CoreType = "xray"
	if err := svc.repo.Create(ctx, other); err != nil {
		t.Fatalf("create xray masque cfg: %v", err)
	}

	status, err := svc.GetMasqueStatus(6, "singbox")
	if err != nil {
		t.Fatalf("GetMasqueStatus: %v", err)
	}
	if !status.Registered || status.TunnelType != "masque" || status.CoreType != "singbox" {
		t.Errorf("status = %+v", status)
	}
	if status.MasqueClientCertificate == "" || status.MasqueClientKey == "" || status.MasqueCertificatePublicKeySHA256 == "" {
		t.Errorf("missing derived TLS material: %+v", status)
	}
	// /warp/status 仍只返回 WireGuard（没有时 not_registered）
	wgStatus, err := svc.GetStatus(6, "singbox")
	if err != nil {
		t.Fatalf("GetStatus: %v", err)
	}
	if wgStatus.Registered {
		t.Errorf("GetStatus should ignore MASQUE records: %+v", wgStatus)
	}
}
