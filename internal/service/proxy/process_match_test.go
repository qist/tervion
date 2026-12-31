package proxy

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSameExecutableHandlesDeletedSuffix(t *testing.T) {
	target := "/opt/example/binaries/proxy/caddy-linux-amd64"
	if !sameExecutable(target+" (deleted)", target) {
		t.Fatal("升级替换后 /proc/<pid>/exe 带 (deleted) 后缀仍应匹配同一路径")
	}
	if sameExecutable("/usr/bin/sleep", target) {
		t.Fatal("不同可执行文件不能匹配")
	}
}

func TestFindLivePIDsByExeMatchesSelf(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("/proc based detection only on linux")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Skipf("cannot resolve test executable: %v", err)
	}
	pids := findLivePIDsByExe(exe)
	if !containsPID(pids, os.Getpid()) {
		t.Fatalf("self pid %d not found in %v (exe=%s)", os.Getpid(), pids, exe)
	}
}

// 命令行里含目标二进制名、但实际可执行文件不同的进程不能被算作代理进程
// （这正是旧 pgrep -f 误判 nginx/caddy 在运行的场景）。
func TestFindLivePIDsByExeIgnoresCommandLineSubstring(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("/proc based detection only on linux")
	}
	tmp := t.TempDir()
	target := filepath.Join(tmp, "caddy-linux-amd64")
	cmd := exec.Command("/bin/sh", "-c", "sleep 30", target)
	if err := cmd.Start(); err != nil {
		t.Skipf("cannot spawn helper: %v", err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()

	if pids := findLivePIDsByExe(target); len(pids) != 0 {
		t.Fatalf("cmdline substring process must not match exe path, got %v", pids)
	}
}

func TestGetVersionCachedUntilBinaryChanges(t *testing.T) {
	tmp := t.TempDir()
	counter := filepath.Join(tmp, "count")
	bin := filepath.Join(tmp, "caddy-linux-amd64")
	writeScript := func(extra string) {
		script := "#!/bin/sh\n" +
			"echo x >> '" + counter + "'\n" +
			extra +
			"echo 'v9.9.9'\n"
		if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	countRuns := func() int {
		data, err := os.ReadFile(counter)
		if err != nil {
			return 0
		}
		return strings.Count(string(data), "x")
	}

	writeScript("")
	m := NewManager(tmp, nil, nil)
	if v := m.getVersion(bin); v != "v9.9.9" {
		t.Fatalf("version = %q, want v9.9.9", v)
	}
	if v := m.getVersion(bin); v != "v9.9.9" {
		t.Fatalf("cached version = %q, want v9.9.9", v)
	}
	if n := countRuns(); n != 1 {
		t.Fatalf("cached getVersion should exec binary once, got %d runs", n)
	}

	// 二进制内容变化（大小/mtime 改变）后缓存失效并重新探测
	writeScript("# updated\n")
	if v := m.getVersion(bin); v != "v9.9.9" {
		t.Fatalf("after change version = %q, want v9.9.9", v)
	}
	if n := countRuns(); n != 2 {
		t.Fatalf("changed binary should be re-probed, got %d runs", n)
	}
}

func TestPickProxyPIDPrefersNginxMaster(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("cmdline inspection uses /proc")
	}
	if got := pickProxyPID(nil); got != 0 {
		t.Fatalf("empty pids should yield 0, got %d", got)
	}
	master := exec.Command("/bin/sh", "-c", "sleep 30", "master process")
	if err := master.Start(); err != nil {
		t.Skipf("cannot spawn helper: %v", err)
	}
	defer func() {
		_ = master.Process.Kill()
		_, _ = master.Process.Wait()
	}()
	worker := exec.Command("/bin/sh", "-c", "sleep 30", "worker process")
	if err := worker.Start(); err != nil {
		t.Skipf("cannot spawn helper: %v", err)
	}
	defer func() {
		_ = worker.Process.Kill()
		_, _ = worker.Process.Wait()
	}()
	// 传入顺序故意把 worker（较大 PID）放前面
	if got := pickProxyPID([]int{worker.Process.Pid, master.Process.Pid}); got != master.Process.Pid {
		t.Fatalf("pickProxyPID = %d, want master %d", got, master.Process.Pid)
	}
}
