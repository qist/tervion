package nodecheckup

import (
	"strings"
	"testing"

	"github.com/qist/tervion/internal/model/nodecheckup"
)

func TestBuildGuideForNodeWithoutIPv6OmitsIPv6(t *testing.T) {
	env := nodecheckup.Env{OS: "Rocky Linux 9", Kernel: "5.14.0", Kind: "host"}
	md := BuildGuideForNode(env, 22, "iptables", nil, false)

	if strings.Contains(md, "net.ipv6") {
		t.Fatalf("no-IPv6 guide must not contain IPv6 sysctl:\n%s", md)
	}
	if strings.Contains(md, "ip6tables") || strings.Contains(md, "<YOUR_IPV6>") {
		t.Fatalf("no-IPv6 guide must not contain IPv6 firewall commands:\n%s", md)
	}
	if !strings.Contains(md, "net.ipv4.ip_forward") {
		t.Fatal("IPv4 tuning should still be present")
	}
	if !strings.Contains(md, "--dport 22") {
		t.Fatal("SSH port should still be mentioned")
	}
}

func TestBuildGuideForNodeWithIPv6IncludesV6(t *testing.T) {
	env := nodecheckup.Env{OS: "Rocky Linux 9", Kernel: "5.14.0", Kind: "host"}
	md := BuildGuideForNode(env, 2222, "iptables", nil, true)

	for _, want := range []string{
		"net.ipv6.conf.all.forwarding",
		"ip6tables",
		"<YOUR_IPV6>",
		"--dport 2222",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("IPv6 guide missing %q:\n%s", want, md)
		}
	}
}

func TestSSHRestrictCommandsIptablesWithoutIPv6(t *testing.T) {
	cmds := sshRestrictCommands("iptables", 22, false)
	if len(cmds) != 1 {
		t.Fatalf("commands = %d, want 1", len(cmds))
	}
	txt := cmds[0].Text
	if strings.Contains(txt, "ip6tables") {
		t.Fatalf("no-IPv6 node must not get ip6tables command:\n%s", txt)
	}
	if !strings.Contains(txt, "--dport 22") || !strings.Contains(txt, "-j ACCEPT") {
		t.Fatalf("SSH allow/drop rules missing:\n%s", txt)
	}
}

func TestSSHRestrictCommandsFirewalldIPv6(t *testing.T) {
	cmds := sshRestrictCommands("firewalld", 22, true)
	if len(cmds) != 1 {
		t.Fatalf("commands = %d, want 1", len(cmds))
	}
	txt := cmds[0].Text
	if !strings.Contains(txt, `family="ipv4"`) || !strings.Contains(txt, `family="ipv6"`) {
		t.Fatalf("firewalld must contain both IPv4 and IPv6 rich rules:\n%s", txt)
	}
}

func TestSSHAllowCommandsIptablesWithoutIPv6(t *testing.T) {
	cmds := sshAllowCommands("iptables", 22, false)
	if len(cmds) != 1 {
		t.Fatalf("commands = %d, want 1", len(cmds))
	}
	txt := cmds[0].Text
	if strings.Contains(txt, "ip6tables") {
		t.Fatalf("no-IPv6 node must not get ip6tables allow command:\n%s", txt)
	}
	if !strings.Contains(txt, "--dport 22") || !strings.Contains(txt, "-j ACCEPT") {
		t.Fatalf("SSH allow command missing:\n%s", txt)
	}
}

func TestSSHAllowCommandsIptablesIPv6(t *testing.T) {
	cmds := sshAllowCommands("iptables", 22, true)
	if len(cmds) != 1 || !strings.Contains(cmds[0].Text, "ip6tables") {
		t.Fatalf("IPv6 node should get ip6tables allow command: %+v", cmds)
	}
}
