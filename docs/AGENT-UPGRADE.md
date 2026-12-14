# TERVION Agent 升级指南

> 语言： 简体中文 · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> 本文面向通过面板升级 Agent 的运维人员，重点说明**非 linux/amd64、linux/arm64** 平台以及**自己编译 Agent** 时怎么做。官方 Release 只包含 linux/amd64 与 linux/arm64 两个产物；其它平台需要自行编译和分发。

## 最短路径（自编译、非官方平台）

```bash
# 1) 编译（版本号自定，必须与下面请求里的 version 一致）
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# 2) 托管到面板主机或 GitHub Release，并计算校验和
sha256sum tervion-agent-linux-arm

# 3) 通过面板接口推送（TOKEN 获取方式见 3.5）
curl -sS -X POST 'https://<面板地址>/api/v1/node-servers/<节点ID>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'
```

详细约束（托管白名单、版本确认、回滚）见第 3 节。

---

## 1. 先确认平台与可用方式

Agent 在心跳里上报自己的 `GOOS` / `GOARCH`，面板按这个值选择升级包。先在节点上确认：

```bash
uname -s -m
```

面板推送时会在日志里打印实际使用的平台，例如：

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| 平台 | 官方 Release 产物 | 面板本地二进制推送 | 自定义 URL 推送 | 手动替换 |
|------|------------------|-------------------|----------------|----------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| linux 其它 GOARCH（arm、386、riscv64、loong64、ppc64le、s390x 等） | ❌ | ❌（下载接口限制） | ✅ | ✅ |
| darwin/amd64、darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd 等 Unix | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> **为什么“面板本地”有平台限制**：面板的 `/api/v1/agent/download` 只放行 `os=linux` 且 `arch=amd64|arm64`，并只接受 ELF 文件。即使目录里放了 `tervion-agent-linux-arm`，该下载接口也会返回 `400 unsupported os/arch`。其它平台请走第 3 节的自定义 URL，或第 5 节的手动替换。
>
> Agent 当前也不能交叉编译 Windows（存在平台相关代码未适配），因此表中 Windows 标为不支持。

---

## 2. 方式一：面板 UI 在线升级（官方 linux/amd64、linux/arm64）

### 2.1 前置条件

- 节点在面板中为 **online**；
- 二选一：
  - 面板本地有对应平台的 Agent 二进制（见第 4 节）；或
  - 面板能访问 GitHub Releases（或已在「系统设置 → GitHub 加速」中配置可用通道）。

### 2.2 操作步骤

1. 进入「节点管理」，打开目标节点详情；
2. 找到「Agent 更新」卡片，确认「当前 Agent 版本」；
3. 选择升级源：
   - **从面板更新**：使用面板本地二进制（同一行会显示「面板本地版本」）；
   - **从 GitHub 更新**：选择一个 Release 版本（面板会按节点平台解析 `tervion-agent-{os}-{arch}` 资产）；
4. 点击更新。Agent 会下载新包、校验 SHA-256、备份当前二进制为 `<二进制>.bak`，然后重启自身；
5. 等待 Agent 短暂断线后自动重连。已在运行的节点核心/代理不会被一并回收（systemd 单元使用 `KillMode=process`）；
6. 页面上的「当前 Agent 版本」变为目标版本即完成。

### 2.3 批量升级

```bash
curl -sS -X POST 'https://<面板地址>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`：每个节点按自己的 os/arch 选官方资产；
- `source=panel`：使用面板本地二进制；
- **不要**在批量升级里带 `download_url`：一个 URL 会被所有节点使用，只适合全部节点同平台的场景。

---

## 3. 方式二：自己编译 Agent，通过面板推送（推荐给其它平台）

面板的 `update-agent` 接口支持直接指定 `download_url` + `checksum`，因此任意能编译、能下载的平台都可以走面板推送。

### 3.1 编译

以 linux/arm（armv7）为例：

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` 与仓库 Makefile 的 Agent 构建保持一致；
- linux/arm64 用 `GOARCH=arm64`，linux/386 用 `GOARCH=386`，其余同理；
- macOS：`GOOS=darwin GOARCH=arm64`（Agent 可编译，但防火墙/限速/核心等 Linux 专属能力不可用，运行未官方验证）；
- **版本号必须可控**：不传 `-X ...Version=` 时，二进制报告的是仓库内嵌版本（见 `internal/constants/version`）。建议自编译包加后缀，避免与节点当前版本相同。

### 3.2 版本号必须与面板参数一致

面板在下发升级任务时使用请求里的 `version` 作为目标版本，并在 Agent 重连后用**二进制实际上报的版本**确认成功。因此：

- 请求里的 `version` 必须等于新二进制启动日志中的 `version=`：

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- 如果目标版本与节点当前版本相同，面板会直接拒绝：`server N already on version ...`；
- 自编译时用 `-ldflags "-X ...Version=v1.1.2+custom.1"`，请求里也写 `v1.1.2+custom.1`，这样既能强制推送，也能被正确确认。

### 3.3 托管二进制（节点必须能下载，且地址在允许列表内）

Agent 只允许从以下主机下载更新包：

- 面板自身主机：`panel.host`、`panel.public_host`、`panel.grpc_host`（见节点上的 `/opt/tervion-agent/config.yaml`）；
- 回环地址（本地测试）；
- GitHub 域名（必须 HTTPS）：`github.com`、`api.github.com`、`objects.githubusercontent.com`、`raw.githubusercontent.com`、`codeload.github.com`、`release-assets.githubusercontent.com`。

其它第三方域名会被拒绝：

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> 不要把 GitHub 加速域名（如 `https://gh-proxy.com/https://github.com/...`）直接作为 `download_url`：它的主机不在白名单里。请使用 `https://github.com/...` 原始地址，Agent 会按节点自身的 GitHub 加速设置重写下载地址。

两种常用托管方式：

**A. GitHub Release（推荐给能访问 GitHub 的节点）**

在任意**公开**仓库创建一个 Release，上传二进制和同名 `.sha256` 文件，然后使用资产的下载地址（不是 Release 页面地址）：

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

**B. 面板同一主机**

在与 Agent 配置中 `panel.host` / `public_host` / `grpc_host` 相同的主机上提供静态文件即可，例如临时验证：

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

下载地址：`http://<面板主机>:18080/tervion-agent-linux-arm`。
注意：主机名必须与 Agent 配置里的值一致（IP 和域名不能混用），并确保节点防火墙放行该端口。

### 3.4 计算校验和

Agent **拒绝没有 SHA-256 的更新**。计算（macOS 用 `shasum -a 256`）：

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

请求里直接带 `checksum` 最省事；也可以不传，由 Agent 去取 `<download_url>.sha256`（文件内容只包含 64 位 hex 或 `sha256sum` 格式均可）。

### 3.5 调用面板接口

```bash
TOKEN=$(curl -sS -X POST 'https://<面板地址>/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"<密码>"}' | jq -r '.data.access_token')

curl -sS -X POST 'https://<面板地址>/api/v1/node-servers/<节点ID>/update-agent' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "version": "v1.1.2+custom.1",
    "download_url": "https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm",
    "checksum": "<64位sha256>",
    "source": "custom"
  }'
```

说明：

- `download_url` 非空时 `version` 必填；`source` 此时只作为标签，不参与选包；
- 每个平台的 URL 不同，**逐个节点**推送；不要用批量接口分发平台专属包；
- 如果节点配置了 `update.public_key`，面板会自动对 checksum 签名，无需手工处理；手工伪造的 gRPC 指令会因签名不符被拒绝。

### 3.6 观察进度

```bash
curl -sS 'https://<面板地址>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

任务状态：`pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`。

- `done` 以 Agent 重连后上报的版本为准；
- 面板侧任务超时 40 分钟，最多尝试 3 次（首次 + 2 次重试）；
- 页面上的「当前 Agent 版本」也会在心跳后更新，也可以直接查节点列表：

  ```bash
  curl -sS 'https://<面板地址>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. 方式三：面板本地二进制目录（仅 linux/amd64、linux/arm64）

适合内网/离线环境。目录：

```text
<面板数据目录>/binaries/active/tervion-agent/
```

默认安装时数据目录是 `<安装目录>/data`，因此通常是：

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

目录内容示例：

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

规则：

- 文件名必须是 `tervion-agent-{GOOS}-{GOARCH}`（`GOARCH` 取 `go env GOARCH` 的值；`arm` 不区分 armv6/v7）；
- `VERSION` 里写目标版本，必须与二进制实际上报的版本一致；该目录只有一个 VERSION，所有平台共用；
- 每次推送都会重新扫描目录，**新增/替换二进制后不需要重启面板**；
- 面板会自动计算 SHA-256，无需手工填写；
- 面板 UI 的「从面板更新」是否显示，取决于面板自身平台（linux/amd64）是否有本地二进制；节点是其它架构时按钮可能出现但下载会失败，请改用第 3 节。
- 选择 `source=panel` 时，目标版本以 `VERSION` 文件为准，请求里的 `version` 不会改变它。

部署示例（文件权限保持 `0755`）：

```bash
scp tervion-agent-linux-arm64 root@<面板主机>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<面板主机> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # 改成二进制实际版本
```

从旧版本升级上来的安装可能仍使用 `corefusion-agent` 目录和文件名。面板的扫描逻辑兼容旧目录，但 `/api/v1/agent/download` 只从 `tervion-agent` 目录取文件；如果从面板本地源升级返回 404，请把二进制复制到 `tervion-agent` 目录并更新 `VERSION`。

---

## 5. 方式四：手动替换（任意平台、离线、面板不可用）

手动替换不经过面板推送，适合一次性处理或非 Linux 系统。替换前先备份。

### 5.1 Linux（systemd，新装）

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

旧安装的目录、单元和二进制名可能是 `/opt/corefusion-agent`、`corefusion-agent.service`、`corefusion-agent`，以 `systemctl cat corefusion-agent` 的实际内容为准。

### 5.2 容器

Agent 在容器内运行时通常没有 systemd：

1. 找到挂载进容器的 Agent 二进制路径；
2. 停止容器；
3. 替换二进制并保留 `.bak`；
4. 启动容器，检查日志中的 `version=`。

### 5.3 macOS / FreeBSD

按实际进程管理方式（launchd、rc.d、supervisor 等）停止、替换、启动。Agent 在这些平台可以编译，但面板的节点核心、防火墙、限速、体检等功能依赖 Linux 工具，运行未官方验证。

### 5.4 替换后确认

Agent 重连后，面板的「当前 Agent 版本」会更新。手动替换不会在面板产生升级任务记录，这是正常现象。

---

## 6. 回滚

- **面板推送的升级**：替换前会自动生成 `<二进制>.bak`，并写入 `.update-pending` 标记。新二进制启动后版本与标记不一致时，Agent 会尝试用 `.bak` 回滚；如果新二进制完全无法启动，则需按第 5 节手动恢复 `.bak`；
- **手动替换**：保留自己的 `.bak.<时间>`，需要时停服务、覆盖回去、再启动；
- 面板 UI 的「回滚」只针对**面板自身**二进制，不回滚 Agent。

---

## 7. 常见问题

| 现象 / 错误 | 原因 | 处理 |
|-------------|------|------|
| `400 unsupported os/arch` | 用面板本地源升级非 linux/amd64、linux/arm64 节点 | 改用第 3 节自定义 URL，或第 5 节手动替换 |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | 面板本地目录没有该平台文件 | 放入对应命名的二进制，或改用自定义 URL |
| `release vX has no asset tervion-agent-linux-arm` | 官方 Release 没有该平台产物 | 自编译后用 `download_url` |
| `refuse agent update from untrusted host` | 下载地址不在面板主机/GitHub 白名单 | 改为面板同主机地址或 GitHub Release 地址 |
| `refuse agent update ... over http (https required)` | GitHub 域名必须 HTTPS | 使用 HTTPS 地址 |
| `checksum unavailable, refusing update` | 没传 checksum，且 `<url>.sha256` 取不到 | 传 `checksum`，或托管同名 `.sha256` |
| `version mismatch: expected X, got Y` | 请求 `version` 与二进制实际上报版本不一致 | 用 `-ldflags -X ...Version=` 统一版本，或改请求参数 |
| `server N already on version X` | 目标版本与节点当前版本相同 | 自编译包加自定义后缀，或确认确实需要升级 |
| `update signature rejected` | 节点已配置 `update.public_key`，但指令签名无效 | 通过面板接口正常下发；不要手工伪造指令 |
| `server N is offline, cannot push update` | 节点不在线 | 先恢复 Agent 连接 |
| `server N already has an update in progress` | 同一节点已有进行中的任务 | 等待完成或超时（面板侧 40 分钟） |
| Agent 重启后一直不重连 | 二进制无法启动、配置错误、端口/证书问题 | 看 `journalctl -u tervion-agent`；恢复 `.bak` 后启动 |

---

## 8. 速查

```bash
# 节点平台
uname -s -m

# 编译 linux/armv7（版本号按需修改）
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# 校验和
sha256sum tervion-agent-linux-arm

# 面板推送
curl -sS -X POST 'https://<面板地址>/api/v1/node-servers/<节点ID>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'

# 查看任务
curl -sS 'https://<面板地址>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN"

# 节点本地验证
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```
