package agent

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/qist/tervion/internal/model/entity"
	seccrypto "github.com/qist/tervion/internal/security/crypto"
	"github.com/qist/tervion/internal/store/repository"
)

const (
	// AgentCertValidity defines the validity period for Agent mTLS certificates.
	//
	// ⚠ 数字证书有效期是安全参数，**不要为了运维方便擅自拉长**。短有效期让泄露的
	// Agent 证书很快自然失效；配合 3 天前的自动续签窗口，面板只要一周内运行过一次
	// 就不会断。若面板停机超过约 7 天导致证书过期，只能重新 Bootstrap（见 SKILL.md）。
	AgentCertValidity = 10 * 24 * time.Hour // 10 天有效期

	// AgentCertRenewBefore defines how long before expiry to start renewal.
	// 3 天前开始续签，确保证书在过期前有充足时间完成推送。
	AgentCertRenewBefore = 3 * 24 * time.Hour // 到期前 3 天开始续签

	// AgentCertRenewInterval defines the renewal check frequency.
	// 每 1 小时检查一次，确保及时续签并重试推送失败的证书。
	AgentCertRenewInterval = 1 * time.Hour // 每 1 小时检查一次

	// CAValidity defines the CA root certificate validity period.
	CAValidity = 10 * 365 * 24 * time.Hour // 10 年

	// CAOverlapWindow defines how long before the current CA expires a new CA
	// root is generated. During this window both the old (outgoing) and new
	// (incoming) CA roots are valid and trusted, so Agents keep working while
	// their short-lived (AgentCertValidity) certificates naturally rotate onto
	// the new CA. The old CA is dropped from the trust pool only once it expires.
	CAOverlapWindow = 90 * 24 * time.Hour // 提前 90 天开始生成新 CA
)

// CA algorithms supported for the panel's private mTLS PKI.
//
// ECDSA P-256 is the legacy/compatibility CA. ML-DSA-65 is the post-quantum
// authentication CA; both coexist during the migration window.
const (
	CAAlgorithmECDSA = "ecdsa-p256"
	CAAlgorithmMLDSA = "ml-dsa-65"
)

var caAlgorithms = []string{CAAlgorithmECDSA, CAAlgorithmMLDSA}

// AgentCertResult holds the result of issuing an Agent mTLS certificate.
type AgentCertResult struct {
	Serial    string    `json:"serial"`
	CertPEM   []byte    `json:"cert_pem"`
	KeyPEM    []byte    `json:"key_pem"`
	CACertPEM []byte    `json:"ca_cert_pem"` // CA 根证书 bundle（Agent 需要用于验证面板，含所有有效 CA）
	ExpiresAt time.Time `json:"expires_at"`

	// Post-quantum (ML-DSA-65) fallback certificate. The ECDSA fields above
	// remain the primary/legacy certificate so older Agents and rollbacks keep
	// working; new Agents also receive and use this pair.
	PQCertPEM    []byte     `json:"pq_cert_pem,omitempty"`
	PQKeyPEM     []byte     `json:"pq_key_pem,omitempty"`
	PQExpiresAt  *time.Time `json:"pq_expires_at,omitempty"`
	PQKeyAlgo    string     `json:"pq_key_algorithm,omitempty"`
	KeyAlgorithm string     `json:"key_algorithm,omitempty"`
}

// caEntry is a single loaded CA root (cert + decrypted key) held in memory.
type caEntry struct {
	algorithm string
	cert      *x509.Certificate
	key       crypto.Signer
	certPEM   []byte
	keyPEM    []byte
}

// CertificateAuthority manages the panel's internal CA roots used to sign
// Agent mTLS certificates. It may hold multiple concurrent CA roots during a
// rotation: the outgoing (old) CA and the incoming (new) CA are both trusted so
// existing Agents keep working while they re-enroll onto the new CA.
//
// The CA private keys are stored encrypted in the database (ca_roots table,
// via crypto.EncryptSecret); the plaintext PEM files under dataDir/certs/mtls/
// are only materialized for Agent bootstrap downloads and are never the source
// of truth.
type CertificateAuthority struct {
	caDir string
	// entries holds all currently valid CA roots, ordered by NotAfter ascending.
	entries []caEntry
}

// EnsureCA loads all valid CA roots from the database, generating and persisting
// a new CA root when none exist, or when the current CA is within CAOverlapWindow
// of expiry and no incoming CA already covers that window.
func EnsureCA(dataDir string, caRepo *repository.CARootRepository) (*CertificateAuthority, error) {
	ctx := context.Background()
	ca := &CertificateAuthority{caDir: filepath.Join(dataDir, "certs", "mtls")}

	rows, err := caRepo.ListValid(ctx)
	if err != nil {
		return nil, fmt.Errorf("list CA roots: %w", err)
	}

	for i := range rows {
		entry, err := loadEntryFromDB(&rows[i])
		if err != nil {
			return nil, fmt.Errorf("load CA root %d: %w", rows[i].ID, err)
		}
		ca.entries = append(ca.entries, *entry)
	}
	ca.sortEntries()

	// Ensure every supported algorithm has a CA root. Existing installations
	// only have the ECDSA CA; the ML-DSA-65 CA is created on the first start
	// after upgrading, without disturbing the legacy CA.
	for _, algorithm := range caAlgorithms {
		entries := ca.entriesFor(algorithm)
		if len(entries) == 0 {
			if _, err := ca.generateAndPersist(ctx, caRepo, algorithm); err != nil {
				return nil, fmt.Errorf("create initial %s CA: %w", algorithm, err)
			}
			continue
		}
		if !needsNewCAFor(entries) {
			continue
		}
		// A new CA is needed only if no existing CA of this algorithm already
		// extends past the overlap window of the soonest-expiring one.
		threshold := time.Now().Add(CAOverlapWindow)
		if !hasCAValidAfter(entries, threshold) {
			if _, err := ca.generateAndPersist(ctx, caRepo, algorithm); err != nil {
				return nil, fmt.Errorf("rotate %s CA: %w", algorithm, err)
			}
		}
	}

	// Re-materialize the plaintext CA bundle for Agent bootstrap downloads.
	if err := ca.writePEMToDisk(); err != nil {
		return nil, fmt.Errorf("materialize CA PEM: %w", err)
	}

	if len(ca.entries) == 1 {
		log.Printf("[CA] loaded CA root certificate (expires %v)", ca.entries[0].cert.NotAfter)
	} else {
		exps := make([]string, 0, len(ca.entries))
		for _, e := range ca.entries {
			exps = append(exps, e.cert.NotAfter.Format("2006-01-02"))
		}
		log.Printf("[CA] loaded %d CA roots (expiry: %v) — rotation in progress", len(ca.entries), exps)
	}

	return ca, nil
}

// caEntryAlgorithm returns the entry's algorithm, treating entries created
// before the algorithm field existed as the legacy ECDSA CA.
func caEntryAlgorithm(e caEntry) string {
	if e.algorithm == "" {
		return CAAlgorithmECDSA
	}
	return e.algorithm
}

// entriesFor returns the loaded CA roots for one algorithm, oldest first.
func (ca *CertificateAuthority) entriesFor(algorithm string) []caEntry {
	out := make([]caEntry, 0, len(ca.entries))
	for _, e := range ca.entries {
		if caEntryAlgorithm(e) == algorithm {
			out = append(out, e)
		}
	}
	return out
}

// needsNewCAFor reports whether the soonest-expiring CA of an algorithm is
// within CAOverlapWindow of expiry (i.e. it is time to start rotating it).
func needsNewCAFor(entries []caEntry) bool {
	if len(entries) == 0 {
		return true
	}
	return time.Until(entries[0].cert.NotAfter) <= CAOverlapWindow
}

// hasCAValidAfter reports whether any CA in entries expires after t.
func hasCAValidAfter(entries []caEntry, t time.Time) bool {
	for _, e := range entries {
		if e.cert.NotAfter.After(t) {
			return true
		}
	}
	return false
}

// generateAndPersist self-signs a new CA root for the given algorithm, encrypts
// its key, persists it to the database, and loads it into memory.
func (ca *CertificateAuthority) generateAndPersist(ctx context.Context, caRepo *repository.CARootRepository, algorithm string) (*caEntry, error) {
	var (
		signer crypto.Signer
		pub    any
		keyPEM []byte
		cn     string
	)

	switch algorithm {
	case CAAlgorithmECDSA:
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("generate ECDSA CA key: %w", err)
		}
		keyDER, err := x509.MarshalECPrivateKey(key)
		if err != nil {
			return nil, fmt.Errorf("marshal ECDSA CA key: %w", err)
		}
		signer, pub = key, &key.PublicKey
		keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
		cn = "TERVION Agent CA (ECDSA P-256)"
	case CAAlgorithmMLDSA:
		key, err := mldsa.GenerateKey(mldsa.MLDSA65())
		if err != nil {
			return nil, fmt.Errorf("generate ML-DSA CA key: %w", err)
		}
		keyDER, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			return nil, fmt.Errorf("marshal ML-DSA CA key: %w", err)
		}
		signer, pub = key, key.Public()
		keyPEM = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
		cn = "TERVION Agent CA (ML-DSA-65)"
	default:
		return nil, fmt.Errorf("unsupported CA algorithm %q", algorithm)
	}

	serialNumber, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return nil, fmt.Errorf("generate CA serial: %w", err)
	}

	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"TERVION"},
			CommonName:   cn,
		},
		NotBefore:             time.Now().Add(-5 * time.Minute),
		NotAfter:              time.Now().Add(CAValidity),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}

	caCertDER, err := x509.CreateCertificate(rand.Reader, template, template, pub, signer)
	if err != nil {
		return nil, fmt.Errorf("create %s CA cert: %w", algorithm, err)
	}

	caCert, err := x509.ParseCertificate(caCertDER)
	if err != nil {
		return nil, fmt.Errorf("parse %s CA cert: %w", algorithm, err)
	}

	caCertPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caCertDER})

	encKey, err := seccrypto.EncryptSecret(string(keyPEM))
	if err != nil {
		return nil, fmt.Errorf("encrypt %s CA key: %w", algorithm, err)
	}

	if err := caRepo.Create(ctx, &entity.CARoot{
		Algorithm:  algorithm,
		CommonName: template.Subject.CommonName,
		CertPEM:    string(caCertPEM),
		KeyPEMEnc:  encKey,
		ExpiresAt:  template.NotAfter,
	}); err != nil {
		return nil, fmt.Errorf("persist %s CA to DB: %w", algorithm, err)
	}

	entry := &caEntry{
		algorithm: algorithm,
		cert:      caCert,
		key:       signer,
		certPEM:   caCertPEM,
		keyPEM:    keyPEM,
	}
	ca.entries = append(ca.entries, *entry)
	ca.sortEntries()

	log.Printf("[CA] created %s CA root (serial=%s, expires %v)", algorithm, serialNumber, template.NotAfter)
	return entry, nil
}

// sortEntries orders CA roots by NotAfter ascending so entries[0] is the
// soonest-expiring (outgoing) CA and the last entry is the newest (incoming) CA.
func (ca *CertificateAuthority) sortEntries() {
	sort.Slice(ca.entries, func(i, j int) bool {
		return ca.entries[i].cert.NotAfter.Before(ca.entries[j].cert.NotAfter)
	})
}

// latest returns the newest CA root (used to sign new certificates).
func (ca *CertificateAuthority) latest() *caEntry {
	if len(ca.entries) == 0 {
		return nil
	}
	return &ca.entries[len(ca.entries)-1]
}

// latestFor returns the newest CA root for one algorithm.
func (ca *CertificateAuthority) latestFor(algorithm string) *caEntry {
	for i := len(ca.entries) - 1; i >= 0; i-- {
		if caEntryAlgorithm(ca.entries[i]) == algorithm {
			return &ca.entries[i]
		}
	}
	return nil
}

// loadEntryFromDB decrypts a single CA root row and parses it.
func loadEntryFromDB(row *entity.CARoot) (*caEntry, error) {
	certPEM := []byte(row.CertPEM)

	keyPEM, err := seccrypto.DecryptSecret(row.KeyPEMEnc)
	if err != nil {
		return nil, fmt.Errorf("decrypt CA key: %w", err)
	}

	certBlock, _ := pem.Decode(certPEM)
	if certBlock == nil {
		return nil, fmt.Errorf("failed to decode CA cert PEM")
	}
	caCert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse CA cert: %w", err)
	}

	keyBlock, _ := pem.Decode([]byte(keyPEM))
	if keyBlock == nil {
		return nil, fmt.Errorf("failed to decode CA key PEM")
	}
	var key any
	switch keyBlock.Type {
	case "EC PRIVATE KEY":
		key, err = x509.ParseECPrivateKey(keyBlock.Bytes)
	case "PRIVATE KEY":
		key, err = x509.ParsePKCS8PrivateKey(keyBlock.Bytes)
	default:
		return nil, fmt.Errorf("unsupported CA private key type %q", keyBlock.Type)
	}
	if err != nil {
		return nil, fmt.Errorf("parse CA key: %w", err)
	}
	signer, ok := key.(crypto.Signer)
	if !ok {
		return nil, fmt.Errorf("CA key type %T does not implement crypto.Signer", key)
	}

	algorithm := row.Algorithm
	switch caCert.PublicKey.(type) {
	case *ecdsa.PublicKey:
		algorithm = CAAlgorithmECDSA
	case *mldsa.PublicKey:
		algorithm = CAAlgorithmMLDSA
	default:
		return nil, fmt.Errorf("unsupported CA public key type %T", caCert.PublicKey)
	}
	if !samePublicKey(caCert.PublicKey, signer.Public()) {
		return nil, fmt.Errorf("CA certificate and private key do not match (algorithm=%s)", algorithm)
	}

	return &caEntry{
		algorithm: algorithm,
		cert:      caCert,
		key:       signer,
		certPEM:   certPEM,
		keyPEM:    []byte(keyPEM),
	}, nil
}

// samePublicKey compares two public keys in their PKIX encoding.
func samePublicKey(a, b any) bool {
	aDER, err := x509.MarshalPKIXPublicKey(a)
	if err != nil {
		return false
	}
	bDER, err := x509.MarshalPKIXPublicKey(b)
	if err != nil {
		return false
	}
	return string(aDER) == string(bDER)
}

// writePEMToDisk materializes the CA certificate bundle (all valid CA certs
// concatenated) and the latest CA private key as plaintext PEM files under
// dataDir/certs/mtls/. Agents download the bundle during bootstrap to verify the
// panel; the private key file is never the source of truth (the encrypted DB is)
// and is written with restrictive permissions.
func (ca *CertificateAuthority) writePEMToDisk() error {
	if err := os.MkdirAll(ca.caDir, 0750); err != nil {
		return fmt.Errorf("create CA dir: %w", err)
	}

	// ca-cert.pem holds the full CA bundle (all valid roots) for Agent bootstrap.
	bundle := ca.GetCABundlePEM()
	if err := os.WriteFile(filepath.Join(ca.caDir, "ca-cert.pem"), bundle, 0640); err != nil {
		return fmt.Errorf("write CA bundle: %w", err)
	}

	// ca-key.pem holds the legacy ECDSA CA private key (used by the panel
	// process and external compatibility tooling only; on rotation the newest
	// ECDSA key is the one that signs new legacy certificates).
	latest := ca.latestFor(CAAlgorithmECDSA)
	if latest == nil {
		latest = ca.latest()
	}
	if latest != nil {
		if err := os.WriteFile(filepath.Join(ca.caDir, "ca-key.pem"), latest.keyPEM, 0600); err != nil {
			return fmt.Errorf("write CA key: %w", err)
		}
	}
	return nil
}

// GetCABundlePEM returns all valid CA root certificates concatenated as PEM.
// ECDSA roots come first so older parsers that only understand the first
// certificate keep working; ML-DSA roots follow for upgraded Agents.
func (ca *CertificateAuthority) GetCABundlePEM() []byte {
	var bundle []byte
	for _, algorithm := range caAlgorithms {
		for _, e := range ca.entries {
			if caEntryAlgorithm(e) == algorithm {
				bundle = append(bundle, e.certPEM...)
			}
		}
	}
	return bundle
}

// ClientCAPool returns an x509.CertPool containing all valid CA roots, used by
// the panel gRPC server to verify incoming Agent client certificates. Both the
// outgoing and incoming CA are trusted during a rotation.
func (ca *CertificateAuthority) ClientCAPool() *x509.CertPool {
	pool := x509.NewCertPool()
	for _, e := range ca.entries {
		pool.AddCert(e.cert)
	}
	return pool
}

// GetCACertPEM returns the CA root certificate bundle PEM (Agents need this to
// verify the panel).
// CAFingerprint 返回当前 CA 证书的 SHA-256 指纹（hex）。安装脚本会把它随 CA 证书一起
// 下发给 Agent，Agent 引导阶段据此**真正校验面板身份** —— 全程自动，不需要任何人手工填。
func (ca *CertificateAuthority) CAFingerprint() string {
	latest := ca.latestFor(CAAlgorithmECDSA)
	if latest == nil {
		latest = ca.latest()
	}
	if latest == nil {
		return ""
	}
	sum := sha256.Sum256(latest.cert.Raw)
	return hex.EncodeToString(sum[:])
}

func (ca *CertificateAuthority) GetCACertPEM() []byte {
	return ca.GetCABundlePEM()
}

// CAStatus describes a single CA root for observability/ops.
type CAStatus struct {
	Subject      string    `json:"subject"`
	Algorithm    string    `json:"algorithm"`
	NotBefore    time.Time `json:"not_before"`
	NotAfter     time.Time `json:"not_after"`
	ExpiresIn    string    `json:"expires_in"`  // human-readable remaining validity
	IsOutgoing   bool      `json:"is_outgoing"` // soonest-expiring (being replaced) during rotation
	IsIncoming   bool      `json:"is_incoming"` // newest CA (signs new certificates)
	InOverlap    bool      `json:"in_overlap"`  // within CAOverlapWindow of expiry
	SerialNumber string    `json:"serial_number"`
}

// ListCAStatus returns the status of all loaded (valid) CA roots, grouped by
// algorithm and soonest-expiring first within each group.
func (ca *CertificateAuthority) ListCAStatus() []CAStatus {
	out := make([]CAStatus, 0, len(ca.entries))
	for _, algorithm := range caAlgorithms {
		entries := ca.entriesFor(algorithm)
		for i, e := range entries {
			remaining := time.Until(e.cert.NotAfter)
			out = append(out, CAStatus{
				Subject:      e.cert.Subject.CommonName,
				Algorithm:    caEntryAlgorithm(e),
				NotBefore:    e.cert.NotBefore,
				NotAfter:     e.cert.NotAfter,
				ExpiresIn:    remaining.Round(time.Hour).String(),
				IsOutgoing:   i == 0 && len(entries) > 1,
				IsIncoming:   i == len(entries)-1,
				InOverlap:    remaining <= CAOverlapWindow,
				SerialNumber: e.cert.SerialNumber.String(),
			})
		}
	}
	return out
}

// GetCACert returns the newest legacy (ECDSA) CA certificate, falling back to
// the newest CA of any algorithm.
func (ca *CertificateAuthority) GetCACert() *x509.Certificate {
	latest := ca.latestFor(CAAlgorithmECDSA)
	if latest == nil {
		latest = ca.latest()
	}
	if latest == nil {
		return nil
	}
	return latest.cert
}

// GetCAKey returns the newest legacy (ECDSA) CA private key (used for CRL
// signing for backward compatibility with existing verifiers).
func (ca *CertificateAuthority) GetCAKey() crypto.Signer {
	latest := ca.latestFor(CAAlgorithmECDSA)
	if latest == nil {
		latest = ca.latest()
	}
	if latest == nil {
		return nil
	}
	return latest.key
}

// GetCAKeyForCA returns the private key matching a specific CA certificate
// (selected by SKI/AKI) so the correct key signs a CRL issued by that CA.
func (ca *CertificateAuthority) GetCAKeyForCA(caCert *x509.Certificate) crypto.Signer {
	for _, e := range ca.entries {
		if e.cert.Equal(caCert) {
			return e.key
		}
	}
	return ca.GetCAKey()
}

// BuildCertSANs 组装证书的 DNS / IP SAN。
//
// 为什么需要：节点证书原来是 `DNSNames: []string{hostname}` + **`IPAddresses: []net.IP{}`（空的）** ✗
// —— 于是"按节点 IP 校验证书"必然失败（TLS 客户端会用**连接地址**做 IP SAN 校验 ✗），
// 面板自己那份服务证书也只带 127.0.0.1/0.0.0.0，局域网 IP 一个都没有 ✗。
//
// 规则：
//   - hostname 本身是 IP（例如节点把 hostname 写成 `192.168.2.50`）→ 进 IPAddresses；否则进 DNSNames；
//   - 额外传入的 IP（节点的 `public_ip` / `internal_ip`）合并进 IPAddresses；
//   - 自动补 `127.0.0.1`（本机自检/回环访问也需要能通过校验）；
//   - 去重、跳过空值与非法 IP（非法值不会静默变成 DNS SAN ✗）。
func BuildCertSANs(hostname string, extraIPs ...string) (dnsNames []string, ipAddrs []net.IP) {
	seenDNS := map[string]bool{}
	seenIP := map[string]bool{}

	addDNS := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || seenDNS[s] {
			return
		}
		seenDNS[s] = true
		dnsNames = append(dnsNames, s)
	}
	addIP := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		ip := net.ParseIP(s)
		if ip == nil {
			return
		}
		key := ip.String()
		if seenIP[key] {
			return
		}
		seenIP[key] = true
		ipAddrs = append(ipAddrs, ip)
	}

	h := strings.TrimSpace(hostname)
	if ip := net.ParseIP(h); ip != nil {
		addIP(h)
	} else {
		addDNS(h)
	}
	for _, s := range extraIPs {
		addIP(s)
	}
	addIP("127.0.0.1")
	return dnsNames, ipAddrs
}

// localIPStrings 返回本机所有非链路本地的 IP（供面板自身证书加 IP SAN，便于按 IP 访问/校验）。
func localIPStrings() []string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(addrs))
	for _, a := range addrs {
		var ip net.IP
		switch v := a.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		}
		if ip == nil || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
			continue
		}
		out = append(out, ip.String())
	}
	return out
}

// generateKeyForAlgorithm creates a fresh key pair for the given CA algorithm
// and returns the signer, public key, and PEM-encoded private key.
func generateKeyForAlgorithm(algorithm string) (crypto.Signer, any, []byte, error) {
	switch algorithm {
	case CAAlgorithmECDSA:
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("generate ECDSA key: %w", err)
		}
		keyDER, err := x509.MarshalECPrivateKey(key)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("marshal ECDSA key: %w", err)
		}
		return key, &key.PublicKey, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), nil
	case CAAlgorithmMLDSA:
		key, err := mldsa.GenerateKey(mldsa.MLDSA65())
		if err != nil {
			return nil, nil, nil, fmt.Errorf("generate ML-DSA key: %w", err)
		}
		keyDER, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("marshal ML-DSA key: %w", err)
		}
		return key, key.Public(), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), nil
	default:
		return nil, nil, nil, fmt.Errorf("unsupported key algorithm %q", algorithm)
	}
}

// IssueAgentCertificate signs a legacy ECDSA mTLS client certificate for an
// Agent. New code should prefer IssueAgentCertificatePair.
func (ca *CertificateAuthority) IssueAgentCertificate(ctx context.Context, serverID int64, hostname string, extraIPs ...string) (*AgentCertResult, error) {
	return ca.IssueAgentCertificateForAlgorithm(ctx, serverID, hostname, CAAlgorithmECDSA, extraIPs...)
}

// IssueAgentCertificateForAlgorithm signs an mTLS client certificate with the
// newest CA of the requested algorithm.
func (ca *CertificateAuthority) IssueAgentCertificateForAlgorithm(ctx context.Context, serverID int64, hostname, algorithm string, extraIPs ...string) (*AgentCertResult, error) {
	serialNumber, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return nil, fmt.Errorf("generate serial number: %w", err)
	}
	return ca.issueAgentCertificateWithSerial(ctx, serverID, hostname, algorithm, serialNumber, extraIPs...)
}

// issueAgentCertificateWithSerial signs one Agent certificate with the given
// serial. Pair issuance reuses the same serial for both algorithms so a single
// revocation entry covers the legacy and post-quantum certificates.
func (ca *CertificateAuthority) issueAgentCertificateWithSerial(ctx context.Context, serverID int64, hostname, algorithm string, serialNumber *big.Int, extraIPs ...string) (*AgentCertResult, error) {
	latest := ca.latestFor(algorithm)
	if latest == nil {
		return nil, fmt.Errorf("no %s CA root available", algorithm)
	}

	_, pub, keyPEM, err := generateKeyForAlgorithm(algorithm)
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(AgentCertValidity)

	// 节点 IP 也要进 SAN（"基于节点 IP 的证书签发"）✓ —— 调用方传节点的 public_ip / internal_ip
	dnsNames, ipAddrs := BuildCertSANs(hostname, extraIPs...)

	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization:       []string{"TERVION"},
			OrganizationalUnit: []string{fmt.Sprintf("server-%d", serverID)},
			CommonName:         hostname,
		},
		NotBefore:   time.Now().Add(-5 * time.Minute), // allow 5 min clock skew
		NotAfter:    expiresAt,
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth},
		DNSNames:    dnsNames,
		IPAddresses: ipAddrs,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, latest.cert, pub, latest.key)
	if err != nil {
		return nil, fmt.Errorf("create %s agent cert: %w", algorithm, err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})

	log.Printf("[CA] agent certificate issued for server-%d (%s), algorithm=%s, serial=%s, expires=%v",
		serverID, hostname, algorithm, serialNumber.String(), expiresAt)

	return &AgentCertResult{
		Serial:       serialNumber.String(),
		CertPEM:      certPEM,
		KeyPEM:       keyPEM,
		CACertPEM:    ca.GetCABundlePEM(),
		ExpiresAt:    expiresAt,
		KeyAlgorithm: algorithm,
	}, nil
}

// IssueAgentCertificatePair issues both the legacy ECDSA and the ML-DSA-65
// Agent certificate. The ECDSA fields stay primary so older Agents and
// rollbacks keep working; new Agents additionally receive the PQ fields.
func (ca *CertificateAuthority) IssueAgentCertificatePair(ctx context.Context, serverID int64, hostname string, extraIPs ...string) (*AgentCertResult, error) {
	serialNumber, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return nil, fmt.Errorf("generate serial number: %w", err)
	}

	legacy, err := ca.issueAgentCertificateWithSerial(ctx, serverID, hostname, CAAlgorithmECDSA, serialNumber, extraIPs...)
	if err != nil {
		return nil, err
	}
	pq, err := ca.issueAgentCertificateWithSerial(ctx, serverID, hostname, CAAlgorithmMLDSA, serialNumber, extraIPs...)
	if err != nil {
		return nil, err
	}

	legacy.PQCertPEM = pq.CertPEM
	legacy.PQKeyPEM = pq.KeyPEM
	legacy.PQExpiresAt = &pq.ExpiresAt
	legacy.PQKeyAlgo = pq.KeyAlgorithm
	return legacy, nil
}

// IssueServerCertificate signs a legacy ECDSA TLS server certificate for the
// Panel's gRPC server.
func (ca *CertificateAuthority) IssueServerCertificate() (tls.Certificate, error) {
	return ca.issueServerCertificateForAlgorithm(CAAlgorithmECDSA)
}

// IssueServerCertificates returns both the ECDSA and ML-DSA-65 server
// certificates. The gRPC server picks one based on the Agent's ALPN capability.
func (ca *CertificateAuthority) IssueServerCertificates() (tls.Certificate, tls.Certificate, error) {
	ecdsaCert, err := ca.issueServerCertificateForAlgorithm(CAAlgorithmECDSA)
	if err != nil {
		return tls.Certificate{}, tls.Certificate{}, err
	}
	pqCert, err := ca.issueServerCertificateForAlgorithm(CAAlgorithmMLDSA)
	if err != nil {
		return tls.Certificate{}, tls.Certificate{}, err
	}
	return ecdsaCert, pqCert, nil
}

func (ca *CertificateAuthority) issueServerCertificateForAlgorithm(algorithm string) (tls.Certificate, error) {
	latest := ca.latestFor(algorithm)
	if latest == nil {
		return tls.Certificate{}, fmt.Errorf("no %s CA root available", algorithm)
	}

	_, pub, keyPEM, err := generateKeyForAlgorithm(algorithm)
	if err != nil {
		return tls.Certificate{}, err
	}

	serialNumber, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("generate serial number: %w", err)
	}

	expiresAt := time.Now().Add(CAValidity / 2) // 5 years

	// 面板自身的服务证书：把**本机所有 IP** 都放进 SAN ✓ —— 原来只有 127.0.0.1 / 0.0.0.0 ✗，
	// 于是按局域网 IP 访问面板时证书校验必然失败。
	// SAN 必须同时带新旧两个证书名：
	//   - 新 Agent 优先用 tervion-panel 校验，只有证书名不匹配才回退 corefusion-panel；
	//   - 升级期间的旧 Agent 仍只认 corefusion-panel。
	// 等旧 Agent 全部淘汰后，下一版本再移除 corefusion-panel。
	serverDNSNames, serverIPs := BuildCertSANs("tervion-panel", localIPStrings()...)
	serverDNSNames = append(serverDNSNames, "corefusion-panel", "localhost")
	if ip := net.ParseIP("0.0.0.0"); ip != nil {
		serverIPs = append(serverIPs, ip)
	}

	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"TERVION"},
			CommonName:   "tervion-panel",
		},
		NotBefore:   time.Now().Add(-5 * time.Minute),
		NotAfter:    expiresAt,
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		DNSNames:    serverDNSNames,
		IPAddresses: serverIPs,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, latest.cert, pub, latest.key)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("create %s server cert: %w", algorithm, err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	serverCert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("load %s server key pair: %w", algorithm, err)
	}

	log.Printf("[CA] panel gRPC server certificate issued (algorithm=%s, serial=%s, expires=%v)",
		algorithm, serialNumber.String(), expiresAt)
	return serverCert, nil
}
