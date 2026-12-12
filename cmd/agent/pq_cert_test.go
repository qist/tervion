package main

import (
	"crypto/mldsa"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	agentpb "github.com/qist/tervion/internal/runtime/agent/proto"
)

func TestLoadPanelPQCertificate(t *testing.T) {
	dir := t.TempDir()
	pqCertPath := filepath.Join(dir, "agent-pq-cert.pem")
	pqKeyPath := filepath.Join(dir, "agent-pq-key.pem")

	caKey, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	caTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "ML-DSA Test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, caKey.Public(), caKey)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}

	key, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	leafTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "agent-1", OrganizationalUnit: []string{"server-1"}},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTmpl, ca, key.Public(), caKey)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pqCertPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER}), 0640); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pqKeyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0600); err != nil {
		t.Fatal(err)
	}

	a := &AgentApp{dataDir: dir, pqCertPath: pqCertPath, pqKeyPath: pqKeyPath}
	cert, ok := a.loadPanelPQCertificate()
	if !ok {
		t.Fatal("ML-DSA 证书应能加载")
	}
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := leaf.PublicKey.(*mldsa.PublicKey); !ok {
		t.Fatalf("加载到的不是 ML-DSA 证书：%T", leaf.PublicKey)
	}

	// 缺失文件时必须回退 ECDSA，而不是 fatal。
	a.pqCertPath = filepath.Join(dir, "missing.pem")
	if _, ok := a.loadPanelPQCertificate(); ok {
		t.Error("缺失 PQ 证书时应回退 ECDSA")
	}
}

func TestHandleRenewCertWritesDualCertsAndCA(t *testing.T) {
	dir := t.TempDir()
	a := &AgentApp{
		dataDir:    dir,
		certPath:   filepath.Join(dir, "agent-cert.pem"),
		keyPath:    filepath.Join(dir, "agent-key.pem"),
		pqCertPath: filepath.Join(dir, "agent-pq-cert.pem"),
		pqKeyPath:  filepath.Join(dir, "agent-pq-key.pem"),
		caPath:     filepath.Join(dir, "ca-cert.pem"),
	}
	now := time.Now().Add(time.Hour).Unix()
	cmd := &agentpb.PanelCommand{
		Command: &agentpb.PanelCommand_RenewCert{
			RenewCert: &agentpb.RenewCertCommand{
				NewCertPem:     []byte("ecdsa-cert"),
				NewKeyPem:      []byte("ecdsa-key"),
				ExpiresAt:      now,
				NewPqCertPem:   []byte("pq-cert"),
				NewPqKeyPem:    []byte("pq-key"),
				PqExpiresAt:    now,
				NewCaBundlePem: []byte("ca-bundle"),
			},
		},
	}
	a.handlePanelCommand(cmd, nil)

	cases := map[string]string{
		a.certPath:   "ecdsa-cert",
		a.keyPath:    "ecdsa-key",
		a.pqCertPath: "pq-cert",
		a.pqKeyPath:  "pq-key",
		a.caPath:     "ca-bundle",
	}
	for path, want := range cases {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("读取 %s 失败：%v", filepath.Base(path), err)
			continue
		}
		if string(got) != want {
			t.Errorf("%s = %q, want %q", filepath.Base(path), got, want)
		}
	}
}
