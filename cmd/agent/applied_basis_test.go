package main

import (
	"os"
	"path/filepath"
	"testing"
)

// basis 信任戳绑定 Agent 版本：跨版本升级后旧基准一律作废（v1.5.1 曾把「只写盘不重启」
// 场景写下的说谎基准洗白 —— 线上实测节点升级后 xray 仍未重启），读取时按「无基准」处理，
// 下一次下发触发一次对齐重启。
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

	// 带当前版本信任戳的 basis → 可信。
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

	// 其它 Agent 版本的信任戳（升级前的旧基准）→ 不可信。
	if err := os.WriteFile(appliedBasisStampPath(rt), []byte(`{"agent_version":"v0.0.1-other"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := readAppliedBasisFile(rt, []byte("fallback")); string(got) != "fallback" {
		t.Fatalf("basis stamped by another agent version must be untrusted, got %q", got)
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

