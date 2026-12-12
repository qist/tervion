package agent

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/qist/tervion/internal/constants"
	"github.com/qist/tervion/internal/model/entity"
	storedb "github.com/qist/tervion/internal/store/db"
	"github.com/qist/tervion/internal/store/repository"
)

func makeTestCAEntry(t *testing.T, algorithm string) caEntry {
	t.Helper()

	var (
		signer crypto.Signer
		pub    any
		keyPEM []byte
	)
	switch algorithm {
	case CAAlgorithmECDSA:
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		keyDER, err := x509.MarshalECPrivateKey(key)
		if err != nil {
			t.Fatal(err)
		}
		signer, pub = key, &key.PublicKey
		keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	case CAAlgorithmMLDSA:
		key, err := mldsa.GenerateKey(mldsa.MLDSA65())
		if err != nil {
			t.Fatal(err)
		}
		keyDER, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			t.Fatal(err)
		}
		signer, pub = key, key.Public()
		keyPEM = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	default:
		t.Fatalf("unsupported algorithm %q", algorithm)
	}

	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{Organization: []string{"TERVION"}, CommonName: "Test " + algorithm + " CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, signer)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return caEntry{
		algorithm: algorithm,
		cert:      cert,
		key:       signer,
		certPEM:   pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		keyPEM:    keyPEM,
	}
}

func parseCertPEM(t *testing.T, pemBytes []byte) *x509.Certificate {
	t.Helper()
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		t.Fatal("证书 PEM 解析失败")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

func parseCertDER(t *testing.T, der []byte) *x509.Certificate {
	t.Helper()
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

func TestEnsureCACreatesBothAlgorithms(t *testing.T) {
	db, cleanup, err := storedb.OpenDBPublic(storedb.Config{
		Type: "sqlite",
		DSN:  filepath.Join(t.TempDir(), "ca.db"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if err := db.AutoMigrate(&entity.CARoot{}); err != nil {
		t.Fatal(err)
	}

	repo := repository.NewCARootRepository(db)
	ca, err := EnsureCA(t.TempDir(), repo)
	if err != nil {
		t.Fatalf("EnsureCA: %v", err)
	}
	status := ca.ListCAStatus()
	seen := map[string]bool{}
	for _, st := range status {
		seen[st.Algorithm] = true
	}
	if !seen[CAAlgorithmECDSA] || !seen[CAAlgorithmMLDSA] {
		t.Fatalf("应同时生成 %s 与 %s CA，实际：%+v", CAAlgorithmECDSA, CAAlgorithmMLDSA, status)
	}

	// The persisted rows must carry the algorithm and reload correctly.
	ca2, err := EnsureCA(t.TempDir(), repo)
	if err != nil {
		t.Fatalf("EnsureCA reload: %v", err)
	}
	if len(ca2.entriesFor(CAAlgorithmECDSA)) == 0 || len(ca2.entriesFor(CAAlgorithmMLDSA)) == 0 {
		t.Fatal("重新加载后两种 CA 都应存在")
	}
}

func TestIssueAgentCertificatePair(t *testing.T) {
	ca := &CertificateAuthority{
		caDir: t.TempDir(),
		entries: []caEntry{
			makeTestCAEntry(t, CAAlgorithmECDSA),
			makeTestCAEntry(t, CAAlgorithmMLDSA),
		},
	}

	res, err := ca.IssueAgentCertificatePair(context.Background(), 7, "node-7", "192.0.2.7")
	if err != nil {
		t.Fatalf("IssueAgentCertificatePair: %v", err)
	}
	if res.PQExpiresAt == nil {
		t.Fatal("PQExpiresAt 不应为空")
	}
	if res.KeyAlgorithm != CAAlgorithmECDSA || res.PQKeyAlgo != CAAlgorithmMLDSA {
		t.Fatalf("算法标记不对：primary=%q pq=%q", res.KeyAlgorithm, res.PQKeyAlgo)
	}

	legacy := parseCertPEM(t, res.CertPEM)
	pq := parseCertPEM(t, res.PQCertPEM)
	if _, ok := legacy.PublicKey.(*ecdsa.PublicKey); !ok {
		t.Errorf("legacy 证书不是 ECDSA：%T", legacy.PublicKey)
	}
	if _, ok := pq.PublicKey.(*mldsa.PublicKey); !ok {
		t.Errorf("PQ 证书不是 ML-DSA：%T", pq.PublicKey)
	}
	if legacy.SerialNumber.Cmp(pq.SerialNumber) != 0 {
		t.Errorf("两套证书应共享 serial：%s vs %s", legacy.SerialNumber, pq.SerialNumber)
	}
	for _, cert := range []*x509.Certificate{legacy, pq} {
		if _, err := cert.Verify(x509.VerifyOptions{
			Roots:     ca.ClientCAPool(),
			KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		}); err != nil {
			t.Errorf("证书校验失败（%T）：%v", cert.PublicKey, err)
		}
		found := false
		for _, ou := range cert.Subject.OrganizationalUnit {
			if ou == "server-7" {
				found = true
			}
		}
		if !found {
			t.Errorf("证书缺少 server-7 OU：%v", cert.Subject.OrganizationalUnit)
		}
	}

	// CA bundle 必须同时含两套 CA，供 Agent 信任双栈服务证书。
	blocks := 0
	rest := ca.GetCABundlePEM()
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		blocks++
	}
	if blocks != 2 {
		t.Errorf("CA bundle 应含 2 张 CA，实际 %d", blocks)
	}
}

func TestIssueServerCertificatesAndSelection(t *testing.T) {
	ca := &CertificateAuthority{
		caDir: t.TempDir(),
		entries: []caEntry{
			makeTestCAEntry(t, CAAlgorithmECDSA),
			makeTestCAEntry(t, CAAlgorithmMLDSA),
		},
	}

	ecdsaCert, pqCert, err := ca.IssueServerCertificates()
	if err != nil {
		t.Fatalf("IssueServerCertificates: %v", err)
	}
	legacy := parseCertDER(t, ecdsaCert.Certificate[0])
	pq := parseCertDER(t, pqCert.Certificate[0])
	if _, ok := legacy.PublicKey.(*ecdsa.PublicKey); !ok {
		t.Errorf("legacy 服务证书不是 ECDSA：%T", legacy.PublicKey)
	}
	if _, ok := pq.PublicKey.(*mldsa.PublicKey); !ok {
		t.Errorf("PQ 服务证书不是 ML-DSA：%T", pq.PublicKey)
	}

	if got := selectServerCertificate(&tls.ClientHelloInfo{SupportedProtos: []string{"h2", constants.AgentPQALPN}}, &ecdsaCert, &pqCert); got != &pqCert {
		t.Error("声明 PQ ALPN 的客户端应拿到 ML-DSA 服务证书")
	}
	if got := selectServerCertificate(&tls.ClientHelloInfo{SupportedProtos: []string{"h2"}}, &ecdsaCert, &pqCert); got != &ecdsaCert {
		t.Error("未声明 PQ ALPN 的客户端应拿到 ECDSA 服务证书")
	}
}

func tlsHandshake(t *testing.T, serverCfg, clientCfg *tls.Config) (tls.ConnectionState, error) {
	t.Helper()
	ln, err := tls.Listen("tcp", "127.0.0.1:0", serverCfg)
	if err != nil {
		return tls.ConnectionState{}, err
	}
	defer ln.Close()

	type srvOut struct {
		st  tls.ConnectionState
		err error
	}
	ch := make(chan srvOut, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			ch <- srvOut{err: err}
			return
		}
		defer conn.Close()
		if err := conn.(*tls.Conn).Handshake(); err != nil {
			ch <- srvOut{err: err}
			return
		}
		ch <- srvOut{st: conn.(*tls.Conn).ConnectionState()}
	}()

	dialer := &net.Dialer{Timeout: 3 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", ln.Addr().String(), clientCfg)
	if err != nil {
		<-ch
		return tls.ConnectionState{}, err
	}
	defer conn.Close()
	sr := <-ch
	if sr.err != nil {
		return tls.ConnectionState{}, sr.err
	}
	return conn.ConnectionState(), nil
}

func TestProductionPQHandshake(t *testing.T) {
	ca := &CertificateAuthority{
		caDir: t.TempDir(),
		entries: []caEntry{
			makeTestCAEntry(t, CAAlgorithmECDSA),
			makeTestCAEntry(t, CAAlgorithmMLDSA),
		},
	}
	ecdsaServer, pqServer, err := ca.IssueServerCertificates()
	if err != nil {
		t.Fatal(err)
	}
	pair, err := ca.IssueAgentCertificatePair(context.Background(), 1, "panel", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	legacyClient, err := tls.X509KeyPair(pair.CertPEM, pair.KeyPEM)
	if err != nil {
		t.Fatal(err)
	}
	pqClient, err := tls.X509KeyPair(pair.PQCertPEM, pair.PQKeyPEM)
	if err != nil {
		t.Fatal(err)
	}

	serverCfg := &tls.Config{
		Certificates: []tls.Certificate{ecdsaServer},
		GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
			return selectServerCertificate(hello, &ecdsaServer, &pqServer), nil
		},
		MinVersion: tls.VersionTLS13,
		ClientAuth: tls.RequireAndVerifyClientCert,
		ClientCAs:  ca.ClientCAPool(),
		NextProtos: []string{"h2"},
	}

	// New Agent: PQ client cert + PQ ALPN -> ML-DSA server certificate.
	state, err := tlsHandshake(t, serverCfg, &tls.Config{
		Certificates: []tls.Certificate{pqClient, legacyClient},
		RootCAs:      ca.ClientCAPool(),
		ServerName:   "tervion-panel",
		MinVersion:   tls.VersionTLS13,
		NextProtos:   []string{"h2", constants.AgentPQALPN},
	})
	if err != nil {
		t.Fatalf("PQ handshake: %v", err)
	}
	if _, ok := state.PeerCertificates[0].PublicKey.(*mldsa.PublicKey); !ok {
		t.Errorf("新 Agent 应协商到 ML-DSA 服务证书，实际 %T", state.PeerCertificates[0].PublicKey)
	}

	// Old Agent: ECDSA client cert, no PQ ALPN -> ECDSA server certificate.
	state, err = tlsHandshake(t, serverCfg, &tls.Config{
		Certificates: []tls.Certificate{legacyClient},
		RootCAs:      ca.ClientCAPool(),
		ServerName:   "tervion-panel",
		MinVersion:   tls.VersionTLS13,
		NextProtos:   []string{"h2"},
	})
	if err != nil {
		t.Fatalf("legacy handshake: %v", err)
	}
	if _, ok := state.PeerCertificates[0].PublicKey.(*ecdsa.PublicKey); !ok {
		t.Errorf("旧 Agent 应保持 ECDSA 服务证书，实际 %T", state.PeerCertificates[0].PublicKey)
	}
}

// New Agent (holding both certs) talking to a legacy ECDSA-only Panel must
// still select the ECDSA client certificate and complete the handshake.
func TestNewAgentAgainstLegacyPanelSelectsECDSA(t *testing.T) {
	ca := &CertificateAuthority{
		caDir: t.TempDir(),
		entries: []caEntry{
			makeTestCAEntry(t, CAAlgorithmECDSA),
			makeTestCAEntry(t, CAAlgorithmMLDSA),
		},
	}
	ecdsaEntries := ca.entriesFor(CAAlgorithmECDSA)
	legacyPool := x509.NewCertPool()
	legacyPool.AddCert(ecdsaEntries[0].cert)

	ecdsaServer, _, err := ca.IssueServerCertificates()
	if err != nil {
		t.Fatal(err)
	}
	pair, err := ca.IssueAgentCertificatePair(context.Background(), 1, "panel", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	legacyClient, err := tls.X509KeyPair(pair.CertPEM, pair.KeyPEM)
	if err != nil {
		t.Fatal(err)
	}
	pqClient, err := tls.X509KeyPair(pair.PQCertPEM, pair.PQKeyPEM)
	if err != nil {
		t.Fatal(err)
	}

	serverCfg := &tls.Config{
		Certificates: []tls.Certificate{ecdsaServer},
		MinVersion:   tls.VersionTLS13,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    legacyPool,
		NextProtos:   []string{"h2"},
	}
	_, err = tlsHandshake(t, serverCfg, &tls.Config{
		Certificates: []tls.Certificate{pqClient, legacyClient},
		RootCAs:      legacyPool,
		ServerName:   "tervion-panel",
		MinVersion:   tls.VersionTLS13,
		NextProtos:   []string{"h2", constants.AgentPQALPN},
	})
	if err != nil {
		t.Fatalf("新 Agent 连接旧 ECDSA 面板应回退成功：%v", err)
	}
}
