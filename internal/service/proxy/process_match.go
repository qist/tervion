package proxy

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// 为什么不用 pgrep -f：
//
// 以前 DetectProxy/getProcessStatus/findProxyPID 都用 `pgrep -f <二进制名>` 判断
// 代理进程是否在跑，`-f` 会匹配**任意命令行包含该字符串的进程**：
//   - 版本探测 `caddy-linux-amd64 version`、`nginx-linux-amd64 -v`
//   - 配置校验 `nginx-linux-amd64 -t -c ...`
//   - reload 命令 `nginx-linux-amd64 -c ... -s reload`
//   - 甚至运维自己执行的 `ps|grep nginx-linux-amd64` 之类
//
// 这些瞬时进程会让「nginx/caddy 正在运行」误判：证书刷新重启 caddy 时被
// “nginx is running”的端口冲突守卫拦下，caddy 被杀后起不来；用户点启动也被
// “already running, skipping start”吞掉（接口仍返回 200）。pgrep 还会抢占
// 并发调用，状态轮询与启动请求互相误判。
//
// 这里改为在 Linux 上直接扫描 /proc/<pid>/exe，比对**真实可执行文件路径**（支持
// 软链与升级后旧进程 ` (deleted)` 后缀），只认真正由该二进制启动的进程。

// normalizeExePath 规范化可执行文件路径：去掉内核追加的 " (deleted)" 后缀、
// 解析软链并转绝对路径，便于比较「同一可执行文件」。
func normalizeExePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	p = strings.TrimSuffix(p, " (deleted)")
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		p = resolved
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	return filepath.Clean(p)
}

// sameExecutable 判断 /proc/<pid>/exe 指向的文件是否就是 target。
func sameExecutable(procExe, target string) bool {
	if procExe == "" || target == "" {
		return false
	}
	return normalizeExePath(procExe) == normalizeExePath(target)
}

// isZombiePID 判断 PID 是否为僵尸进程（/proc/<pid>/stat 第三列状态 Z）。
func isZombiePID(pid int) bool {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return false
	}
	str := string(data)
	idx := strings.LastIndex(str, ")")
	if idx < 0 || idx+2 >= len(str) {
		return false
	}
	return str[idx+2:idx+3] == "Z"
}

// findLivePIDsByExe 在 Linux 上扫描 /proc，找出可执行文件与 exePath 匹配的存活进程。
// 结果按 PID 升序（master 通常是最早启动的最小 PID）。
func findLivePIDsByExe(exePath string) []int {
	if exePath == "" {
		return nil
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	target := normalizeExePath(exePath)
	seen := make(map[string]bool, 2)
	pids := make([]int, 0, 4)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid <= 0 {
			continue
		}
		exe, err := os.Readlink(filepath.Join("/proc", e.Name(), "exe"))
		if err != nil {
			continue
		}
		if normalizeExePath(exe) != target {
			continue
		}
		if isZombiePID(pid) {
			continue
		}
		// 同一路径只保留一个 PID（etc /proc 里不会重复，但避免极端情况）
		key := strconv.Itoa(pid)
		if seen[key] {
			continue
		}
		seen[key] = true
		pids = append(pids, pid)
	}
	sort.Ints(pids)
	return pids
}

// isProcessRunningExe 判断某个 PID 是否存活且可执行文件匹配 target。
func isProcessRunningExe(pid int, target string) bool {
	if pid <= 0 {
		return false
	}
	exe, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
	if err != nil {
		return false
	}
	if !sameExecutable(exe, target) {
		return false
	}
	return !isZombiePID(pid)
}

// pickProxyPID 从匹配到的进程列表中选主进程（nginx 优先 master process；
// caddy 只有一个进程；其余取最小 PID）。
func pickProxyPID(pids []int) int {
	if len(pids) == 0 {
		return 0
	}
	if len(pids) > 1 {
		for _, pid := range pids {
			if cmdlineContains(pid, "master process") {
				return pid
			}
		}
	}
	return pids[0]
}

// cmdlineContains 检查 /proc/<pid>/cmdline 是否包含子串。
func cmdlineContains(pid int, sub string) bool {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return false
	}
	return strings.Contains(string(data), sub)
}

// terminateProxyPIDs 向精确匹配到的进程组发送 SIGTERM，等待退出，超时后 SIGKILL。
// 传入列表通常同时含 master 与 worker；一次全部通知即可，master 负责回收 worker。
func terminateProxyPIDs(pids []int) error {
	for _, pid := range pids {
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		anyAlive := false
		for _, pid := range pids {
			if isProcessAlive(pid) && !isZombiePID(pid) {
				anyAlive = true
				break
			}
		}
		if !anyAlive {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	for _, pid := range pids {
		if isProcessAlive(pid) && !isZombiePID(pid) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	}
	return nil
}

// proxyExePath 返回目标代理二进制的绝对路径（托管目录优先，找不到则系统路径/PATH）。
func (m *Manager) proxyExePath(proxyType ProxyType) string {
	path, _, _ := m.detectBinary(string(proxyType))
	return path
}

// findProxyPIDs 返回当前真正在运行的代理进程 PID 列表。
func (m *Manager) findProxyPIDs(proxyType ProxyType) []int {
	exe := m.proxyExePath(proxyType)
	if runtime.GOOS == "linux" {
		if exe == "" {
			return nil
		}
		return findLivePIDsByExe(exe)
	}
	if name := m.proxyProcessName(proxyType); name != "" {
		if pid := m.findProxyPID(name); pid > 0 {
			return []int{pid}
		}
	}
	return nil
}

// containsPID 判断 pids 是否已包含 pid。
func containsPID(pids []int, pid int) bool {
	for _, p := range pids {
		if p == pid {
			return true
		}
	}
	return false
}

// getProxyStatusByExe 判断代理是否在运行。Linux 按可执行文件精确匹配；
// 其他平台回退到名称匹配（pgrep/tasklist）。
func (m *Manager) getProxyStatusByExe(proxyType ProxyType, exePath string) string {
	if runtime.GOOS == "linux" {
		if exePath != "" && len(findLivePIDsByExe(exePath)) > 0 {
			return "running"
		}
		return "stopped"
	}
	return m.getProcessStatus(m.proxyProcessName(proxyType))
}
