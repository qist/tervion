package main

import (
	"os"
	"path/filepath"
	"testing"
)

// 旧版 agent（≤v1.5.0 / 旧 CoreFusion）写下的 basis 没有信任戳 —— 只写盘不重启的场景
// 也会更新它，不可信。读取时必须按「无基准」处理，否则「文件已更新、进程没重启」会被
// 误判为已生效（线上实测：配置转换后核心从未重启，一直跑旧配置）。
func TestAppliedBasisTrustStamp(t *testing.T) {
	dir := t.TempDir()
	rt := filepath.Join(dir, "xray.jsonc")
	cfg := []byte(`{"inbounds":[],"outbounds":[]}`)

	// 无戳的 basis（旧版写入）→ 不可信，读取回退 fallback。
	if err := os.WriteFile(appliedBasisPathFor(rt), cfg, 0640); err != nil {
		t.Fatal(err)
	}
	if got := readAppliedBasisFile(rt, []byte("fallback")); string(got) != "fallback" {
		t.Fatalf("legacy basis without stamp must be untrusted, got %q", got)
	}

	// 带正确信任戳的 basis → 可信。
	if err := os.WriteFile(appliedBasisPathFor(rt), cfg, 0640); err != nil {
		t.Fatal(err)
	}
	writeAppliedBasisFile(rt, cfg)
	if got := readAppliedBasisFile(rt, []byte("fallback")); string(got) != string(cfg) {
		t.Fatalf("stamped basis must be trusted, got %q", got)
	}
	if !appliedBasisStampValid(rt) {
		t.Fatal("stamp file must exist and validate after writeAppliedBasisFile")
	}

	// 版本不符的信任戳（未来/损坏）→ 不可信。
	if err := os.WriteFile(appliedBasisStampPath(rt), []byte(`{"basis_version":999}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := readAppliedBasisFile(rt, []byte("fallback")); string(got) != "fallback" {
		t.Fatalf("basis with mismatched stamp version must be untrusted, got %q", got)
	}
}

// basis 文件缺失 → 回退 fallback（读取方据此判定「运行态未知 → 需要重启对齐」）。
func TestAppliedBasisMissingFallsBack(t *testing.T) {
	dir := t.TempDir()
	rt := filepath.Join(dir, "xray.jsonc")
	if got := readAppliedBasisFile(rt, []byte("fallback")); string(got) != "fallback" {
		t.Fatalf("missing basis must fall back, got %q", got)
	}
	_ = rt
}

// writeAppliedBasisFile 空内容 / 空路径不应写任何文件（含信任戳）。
func TestWriteAppliedBasisFileSkipsEmpty(t *testing.T) {
	dir := t.TempDir()
	rt := filepath.Join(dir, "xray.jsonc")
	writeAppliedBasisFile(rt, nil)
	if _, err := os.Stat(rt + ".applied"); !os.IsNotExist(err) {
		t.Fatal("empty content must not write a basis file")
	}
	writeAppliedBasisFile("", []byte(`{}`))
	if _, err := os.Stat(appliedBasisPathFor("") + ".meta"); !os.IsNotExist(err) {
		t.Fatal("empty path must not write anything")
	}
}
