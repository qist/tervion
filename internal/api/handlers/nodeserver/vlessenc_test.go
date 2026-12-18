package nodeserver

import "testing"

func TestRewriteVlessEncRtt(t *testing.T) {
	const (
		encMlkem  = "mlkem768x25519plus.native.0rtt.zMfP19axGGW5nooaknK5HAoQI5Kcyqek8qlLyNNHJPM6W8yKErCoQygjzg"
		decMlkem  = "mlkem768x25519plus.native.600s.PHv3kVBTnSli_Rui3ePwrozIqXbMW5Kfqfr5D7ddUKNgPRFYmKY89C24JpkxwSAq48wjhdO9X8L1ONZr5h5r0A"
		encX25519 = "mlkem768x25519plus.native.0rtt.uY4nrHoMmsvezzCE0Xk02Z-EuxcI6EEdeMRYmomgi1E"
	)

	if got := rewriteVlessEncRtt(encMlkem, "1rtt"); got != "mlkem768x25519plus.native.1rtt.zMfP19axGGW5nooaknK5HAoQI5Kcyqek8qlLyNNHJPM6W8yKErCoQygjzg" {
		t.Fatalf("0rtt -> 1rtt mismatch: %q", got)
	}
	if got := rewriteVlessEncRtt("mlkem768x25519plus.native.1rtt.k", "0rtt"); got != "mlkem768x25519plus.native.0rtt.k" {
		t.Fatalf("1rtt -> 0rtt mismatch: %q", got)
	}
	if got := rewriteVlessEncRtt(encX25519, "1rtt"); got != "mlkem768x25519plus.native.1rtt.uY4nrHoMmsvezzCE0Xk02Z-EuxcI6EEdeMRYmomgi1E" {
		t.Fatalf("x25519 mismatch: %q", got)
	}
	// decryption 串不应被改写（调用方只传 encryption，但 helper 也要保守处理）。
	if got := rewriteVlessEncRtt(decMlkem, "1rtt"); got != decMlkem {
		t.Fatalf("decryption string must stay unchanged: %q", got)
	}
	for _, bad := range []string{"", "none", "mlkem768x25519plus.native.0rtt"} {
		if got := rewriteVlessEncRtt(bad, "1rtt"); got != bad {
			t.Fatalf("malformed %q changed to %q", bad, got)
		}
	}
	if got := rewriteVlessEncRtt(encMlkem, "2rtt"); got != encMlkem {
		t.Fatalf("invalid rtt must not rewrite: %q", got)
	}
}

func TestParseVlessEncAuths(t *testing.T) {
	out := `Choose one Authentication to use, do not mix them.

Authentication: X25519, not Post-Quantum
"decryption": "mlkem768x25519plus.native.600s.server-x25519-key"
"encryption": "mlkem768x25519plus.native.0rtt.client-x25519-key"

Authentication: ML-KEM-768, Post-Quantum
"decryption": "mlkem768x25519plus.native.600s.server-mlkem-key"
"encryption": "mlkem768x25519plus.native.0rtt.client-mlkem-key"
`
	auths := parseVlessEncAuths(out)
	if len(auths) != 2 {
		t.Fatalf("auth count = %d, want 2", len(auths))
	}
	if auths[0]["id"] != "x25519" || auths[1]["id"] != "mlkem768" {
		t.Fatalf("ids = %q, %q", auths[0]["id"], auths[1]["id"])
	}
	if got := rewriteVlessEncRtt(auths[1]["encryption"], "1rtt"); got != "mlkem768x25519plus.native.1rtt.client-mlkem-key" {
		t.Fatalf("rewritten encryption = %q", got)
	}
	if auths[1]["decryption"] != "mlkem768x25519plus.native.600s.server-mlkem-key" {
		t.Fatalf("decryption changed: %q", auths[1]["decryption"])
	}
}
