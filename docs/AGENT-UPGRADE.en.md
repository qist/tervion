<!-- source: AGENT-UPGRADE.md | locale: en | updated: 2026-12-14 -->
# TERVION Agent Upgrade Guide

> Languages: [简体中文](AGENT-UPGRADE.md) · English · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> This guide is for operators who upgrade the Agent through the panel. It focuses on platforms **other than linux/amd64 and linux/arm64**, and on **building the Agent yourself**. Official releases only ship linux/amd64 and linux/arm64 binaries; other platforms must be built and distributed by you.

## Shortest path (self-built, non-official platform)

```bash
# 1) Build (choose a version; it must match the version in the request below)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# 2) Host on the panel host or a GitHub Release, then compute the checksum
sha256sum tervion-agent-linux-arm

# 3) Push through the panel API (see 3.5 for how to get TOKEN)
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'
```

See section 3 for the detailed constraints (host allowlist, version confirmation, rollback).

---

## 1. Check the platform and the available methods

The Agent reports `GOOS` / `GOARCH` in its heartbeat, and the panel selects the upgrade package based on those values. On the node, run:

```bash
uname -s -m
```

The panel logs the platform it actually uses when pushing an update:

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| Platform | Official release asset | Panel-local binary | Custom URL | Manual replacement |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| Other linux GOARCH (arm, 386, riscv64, loong64, ppc64le, s390x, …) | ❌ | ❌ (download endpoint restricted) | ✅ | ✅ |
| darwin/amd64, darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd and other Unix | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> **Why panel-local distribution is limited**: the panel endpoint `/api/v1/agent/download` only accepts `os=linux` with `arch=amd64|arm64`, and only serves ELF files. Even if `tervion-agent-linux-arm` is placed in the directory, the endpoint returns `400 unsupported os/arch`. For other platforms use the custom URL flow in section 3, or manual replacement in section 5.
>
> The Agent currently cannot be cross-compiled for Windows either (some platform-specific code is not adapted), so Windows is marked unsupported.

---

## 2. Method 1: upgrade from the panel UI (official linux/amd64, linux/arm64)

### 2.1 Prerequisites

- The node is **online** in the panel.
- Either:
  - the panel has a local Agent binary for the node's platform (see section 4); or
  - the panel can reach GitHub Releases (or you have configured a working channel under **System Settings → GitHub Acceleration**).

### 2.2 Steps

1. Open **Node Management** and then the target node's details.
2. In the **Agent Update** card, check the **Current Agent version**.
3. Choose a source:
   - **Update from panel**: uses the panel-local binary (the **Panel local version** is shown next to it).
   - **Update from GitHub**: pick a release (the panel resolves the `tervion-agent-{os}-{arch}` asset for the node's platform).
4. Click update. The Agent downloads the package, verifies SHA-256, backs up the current binary as `<binary>.bak`, and restarts itself.
5. Wait for the Agent to reconnect. Cores/proxies already running on the node are not recycled (the systemd unit uses `KillMode=process`).
6. The **Current Agent version** changes to the target version when the update is complete.

### 2.3 Batch upgrade

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: each node resolves the official asset for its own os/arch.
- `source=panel`: uses the panel-local binaries.
- **Do not** pass `download_url` to the batch endpoint: one URL is used for every node and only fits clusters where all nodes share the same platform.

---

## 3. Method 2: build the Agent yourself and push it through the panel (recommended for other platforms)

The panel's `update-agent` API accepts an explicit `download_url` + `checksum`, so any platform you can build and host can be upgraded through the panel.

### 3.1 Build

Example for linux/arm (armv7):

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` matches the Agent build in the repository Makefile.
- For linux/arm64 use `GOARCH=arm64`; for linux/386 use `GOARCH=386`, and so on.
- macOS: `GOOS=darwin GOARCH=arm64` (the Agent builds, but Linux-only features such as firewall, rate limiting and core management are unavailable; running it is not officially validated).
- **You must control the version string**: without `-X ...Version=`, the binary reports the version embedded in the repository (see `internal/constants/version`). Add a suffix for custom builds to avoid colliding with the node's current version.

### 3.2 The version must match the panel request

The panel uses the `version` in the request as the target version, then confirms success by the version the new Agent reports after reconnecting. Therefore:

- The request `version` must equal the `version=` value in the new binary's startup log:

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- If the target version equals the node's current version, the panel refuses the push: `server N already on version ...`.
- For custom builds, use `-ldflags "-X ...Version=v1.1.2+custom.1"` and send `v1.1.2+custom.1` in the request. This both forces the push and lets the panel confirm it.

### 3.3 Host the binary (the node must be able to download it, from an allowed host)

The Agent only downloads updates from:

- The panel's own hosts: `panel.host`, `panel.public_host`, `panel.grpc_host` (see `/opt/tervion-agent/config.yaml` on the node).
- Loopback addresses (local testing).
- GitHub hosts (HTTPS required): `github.com`, `api.github.com`, `objects.githubusercontent.com`, `raw.githubusercontent.com`, `codeload.github.com`, `release-assets.githubusercontent.com`.

Any other third-party host is rejected:

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> Do not use a GitHub acceleration URL (such as `https://gh-proxy.com/https://github.com/...`) directly as `download_url`: its host is not in the allowlist. Use the original `https://github.com/...` URL; the Agent rewrites it according to its own GitHub acceleration settings.

Two common hosting options:

**A. GitHub Release (recommended for nodes that can reach GitHub)**

Create a release in any **public** repository, upload the binary and a matching `.sha256` file, and use the asset download URL (not the release page URL):

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

**B. Same host as the panel**

Serve the file from the same host as `panel.host` / `public_host` / `grpc_host` in the Agent config. For a quick test:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

Download URL: `http://<panel-host>:18080/tervion-agent-linux-arm`.
The hostname must match the Agent configuration exactly (an IP and a domain name are not interchangeable). Make sure the node's firewall allows the port.

### 3.4 Compute the checksum

The Agent **refuses updates without SHA-256**. Compute it (on macOS use `shasum -a 256`):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

Passing `checksum` in the request is the simplest option. If omitted, the Agent fetches `<download_url>.sha256` (a bare 64-hex string or a `sha256sum`-style line both work).

### 3.5 Call the panel API

```bash
TOKEN=$(curl -sS -X POST 'https://<panel-host>/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"<password>"}' | jq -r '.data.access_token')

curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "version": "v1.1.2+custom.1",
    "download_url": "https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm",
    "checksum": "<64-hex sha256>",
    "source": "custom"
  }'
```

Notes:

- When `download_url` is set, `version` is required; `source` is only a label and does not affect asset selection.
- Every platform has a different URL. Push **one node at a time**; do not use the batch endpoint for platform-specific packages.
- If the node has `update.public_key` configured, the panel signs the checksum automatically. Hand-crafted gRPC commands are rejected because the signature cannot be forged.

### 3.6 Watch progress

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

Task states: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- `done` is confirmed by the version the Agent reports after reconnecting.
- Panel-side tasks time out after 40 minutes and allow up to 3 attempts (initial + 2 retries).
- The **Current Agent version** in the UI updates after the heartbeat; you can also query the node list:

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. Method 3: panel-local binary directory (linux/amd64, linux/arm64 only)

Suitable for intranet/offline environments. Directory:

```text
<panel data dir>/binaries/active/tervion-agent/
```

With the default installation the data dir is `<install dir>/data`, so this is usually:

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

Example contents:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

Rules:

- File names must be `tervion-agent-{GOOS}-{GOARCH}` (`GOARCH` is the value from `go env GOARCH`; `arm` does not distinguish armv6/v7).
- `VERSION` contains the target version and must match the version the binaries report. There is only one `VERSION` file for all platforms in the directory.
- The directory is rescanned on every push, so **no panel restart is needed** after adding or replacing binaries.
- The panel computes SHA-256 automatically; you do not need to provide it.
- Whether the UI shows **Update from panel** depends on whether the panel's own platform (linux/amd64) has a local binary. For nodes on other architectures the button may appear but the download will fail; use section 3 instead.
- With `source=panel`, the target version comes from the `VERSION` file; the `version` in the request does not override it.

Deployment example (keep file mode `0755`):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

Installations upgraded from older versions may still use the `corefusion-agent` directory and file names. The panel's scanner is compatible with the legacy directory, but `/api/v1/agent/download` only serves files from `tervion-agent`. If a panel-local upgrade returns 404, copy the binary into the `tervion-agent` directory and update `VERSION`.

---

## 5. Method 4: manual replacement (any platform, offline, panel unavailable)

Manual replacement bypasses panel push. It is suitable for one-off work or non-Linux systems. Back up the current binary first.

### 5.1 Linux (systemd, new install)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

Older installs may use `/opt/corefusion-agent`, `corefusion-agent.service`, and the `corefusion-agent` binary; check `systemctl cat corefusion-agent` for the actual paths.

### 5.2 Containers

The Agent usually has no systemd inside a container:

1. Locate the Agent binary path mounted into the container.
2. Stop the container.
3. Replace the binary and keep a `.bak`.
4. Start the container and check `version=` in the logs.

### 5.3 macOS / FreeBSD

Stop, replace and start the process using the actual process manager (launchd, rc.d, supervisor, …). The Agent builds on these platforms, but panel features such as node cores, firewall, rate limiting and checkups depend on Linux tools, and running it is not officially validated.

### 5.4 Confirm after replacement

After the Agent reconnects, the panel's **Current Agent version** updates. Manual replacement does not create a panel-side update task; this is expected.

---

## 6. Rollback

- **Panel-pushed updates**: the panel creates a `<binary>.bak` and writes an `.update-pending` marker before replacing. If the new binary starts with a version that does not match the marker, the Agent attempts to roll back from `.bak`; if the new binary cannot start at all, restore `.bak` manually as described in section 5.
- **Manual replacement**: keep your own `.bak.<timestamp>`; stop the service, restore it, and start again.
- The panel UI **Rollback** button applies to the **panel** binary, not the Agent.

---

## 7. Troubleshooting

| Symptom / error | Cause | Action |
|-----------------|-------|--------|
| `400 unsupported os/arch` | Using the panel-local source for a node that is not linux/amd64 or linux/arm64 | Use a custom URL (section 3) or manual replacement (section 5) |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | No file for that platform in the panel-local directory | Add a correctly named binary, or use a custom URL |
| `release vX has no asset tervion-agent-linux-arm` | The official release has no asset for that platform | Build it yourself and use `download_url` |
| `refuse agent update from untrusted host` | The download host is not in the panel-host/GitHub allowlist | Use the panel host or a GitHub Release URL |
| `refuse agent update ... over http (https required)` | GitHub hosts must use HTTPS | Use an HTTPS URL |
| `checksum unavailable, refusing update` | No `checksum` provided and `<url>.sha256` is unreachable | Pass `checksum`, or host a matching `.sha256` |
| `version mismatch: expected X, got Y` | Request `version` differs from the version the binary reports | Align them with `-ldflags -X ...Version=` or fix the request |
| `server N already on version X` | Target version equals the node's current version | Add a custom suffix, or confirm the upgrade is really needed |
| `update signature rejected` | The node has `update.public_key`, but the command signature is invalid | Push through the panel API; do not hand-craft commands |
| `server N is offline, cannot push update` | The node is not online | Restore the Agent connection first |
| `server N already has an update in progress` | Another update is running for this node | Wait for it to finish or time out (40 minutes on the panel side) |
| Agent never reconnects after restart | The binary cannot start, bad config, port/certificate issue | Check `journalctl -u tervion-agent`; restore `.bak` and start |

---

## 8. Quick reference

```bash
# Node platform
uname -s -m

# Build linux/armv7 (adjust the version as needed)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# Checksum
sha256sum tervion-agent-linux-arm

# Panel push
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'

# Watch tasks
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN"

# Verify on the node
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```
