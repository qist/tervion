package agent

import (
	"os"
	"path/filepath"
	"strings"
)

// agentSystemdUnit returns the systemd unit that currently manages this Agent.
//
// The binary path is intentionally irrelevant: an in-place online update keeps
// the old CoreFusion install directory and unit (corefusion-agent.service),
// while a fresh TERVION install uses tervion-agent.service. Both must restart
// themselves through the unit that actually owns the process.
func agentSystemdUnit() string {
	if unit := systemdUnitFromCgroup(); unit != "" {
		return unit
	}
	for _, name := range []string{"tervion-agent.service", "corefusion-agent.service"} {
		if _, err := os.Stat(filepath.Join("/etc/systemd/system", name)); err == nil {
			return name
		}
	}
	return ""
}

// systemdUnitFromCgroup parses /proc/self/cgroup for the innermost .service
// segment. Containers/scopes do not match, preserving the re-exec fallback.
func systemdUnitFromCgroup() string {
	data, err := os.ReadFile("/proc/self/cgroup")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		idx := strings.LastIndex(line, "/")
		if idx < 0 {
			continue
		}
		name := strings.TrimSpace(line[idx+1:])
		if strings.HasSuffix(name, ".service") {
			return name
		}
	}
	return ""
}
