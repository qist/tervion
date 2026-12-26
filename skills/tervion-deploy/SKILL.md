---
name: tervion-deploy
description: TERVION 面板安装部署、首启初始化、节点 Agent 部署与升级/卸载工作流。当用户要求在新服务器部署 TERVION、源码或离线安装、初始化管理员与数据库、给面板加远程节点、或升级/卸载面板时使用。
---

# TERVION 部署与升级

本 Skill 涉及**在目标主机上执行安装/变更命令**，需要具备目标主机 root/sudo 权限的 shell 终端。
本部署工作流只使用 TERVION MCP Server 的只读工具，只能用于**部署后的验证与巡检**，不用于执行安装或修改配置；需要变更时按本流程给出命令并让用户在目标主机执行。

## 前置与确认
1. 先问清（或从上下文确认）：目标主机地址/发行版/架构、部署目录（默认 `/opt/tervion`）、版本（默认 `latest`）、是否已有安装、是否需要初始化向导还是 CLI 非交互初始化、是否启用代理与 HTTPS、域名与邮箱。
2. 只读检查现状（不修改任何东西）：
   ```bash
   # 是否已安装 / 是否已有数据
   ls -la /opt/tervion 2>/dev/null; systemctl status tervion --no-pager 2>/dev/null || true
   [ -f /opt/tervion/.env ] && echo "existing .env" || true
   [ -f /opt/tervion/.env.secret ] && echo "existing .env.secret" || true
   # 环境与依赖识别
   uname -s -m; cat /etc/os-release | head -5; command -v systemctl || echo "no systemd"
   df -h /opt; free -m; ss -lntp | head -30
   ```
3. 以下操作必须先获得用户**明确确认**，并先备份数据库与 `.env.secret`：覆盖已有安装/升级、`reset-init`、`--uninstall --purge`、数据库切换/恢复。
4. 绝不删除、覆盖或重新生成 `.env.secret`；不把密钥、口令、初始化令牌打印到聊天记录或日志文件。安装脚本默认只安装程序，不修改防火墙；需要放行端口时给出命令由用户确认后执行。

## 第 1 步：预检
- 支持环境：Debian/Ubuntu、RHEL/CentOS/Rocky/Alma/Fedora、Alpine、Arch、openSUSE；systemd 优先，无 systemd 自动回落 `nohup`。
- 官方 Release 仅提供 `amd64` / `arm64`；其它架构用 `--source` 或自行交叉编译后 `--local`。
- 建议 ≥1 GB 内存、≥10 GB 磁盘。端口规划：
  - 初始化向导：`18000–18999` 随机端口（仅首启阶段使用，完成后关闭）；
  - 正式面板端口：向导中选择（默认随机空闲端口，可填 `8080` 等）；订阅/门户可选独立端口（`0` 表示与主面板共用端口）；
  - 节点 Agent gRPC：默认 `18443`（不要对公网无谓开放，节点主机需能连到面板该端口/或按实际链路放行）；
  - HTTPS 反向代理：`80` / `443`；ACME `HTTP-01` 需 `80` 可达，`DNS-01` 不需要。
- 获取安装脚本（任选其一）：
  - 在线：`curl -fsSL https://raw.githubusercontent.com/qist/tervion/main/scripts/install.sh -o install.sh`
  - 使用仓库内已有脚本：`scripts/install.sh`
- 可先运行只读环境检查：`sudo bash install.sh --cpu-info`

## 第 2 步：安装面板
按场景选择一种方式，并记录实际执行的参数：

1. **在线二进制（推荐）**
   ```bash
   curl -fsSL https://raw.githubusercontent.com/qist/tervion/main/scripts/install.sh -o install.sh
   sudo bash install.sh --version <版本，如 v1.2.0>
   ```
   可选：`--mirror https://ghproxy.net`（GitHub 下载加速）、`--lang zh|en|fa|ru`、`-d /opt/tervion`、`--no-start`（只安装不启动）。
2. **离线 / 本地二进制（含非官方架构自行编译）**
   ```bash
   sudo bash install.sh --local ./tervion-linux-arm64 --arch arm64
   ```
3. **源码编译安装**（脚本自动准备匹配的 Go 1.27+ / Node 24，必要时下载工具链）
   ```bash
   sudo bash install.sh --source --version <版本>
   ```
   国内可设 `TERVION_GO_MIRROR=https://golang.google.cn/dl`、`TERVION_GO_VERSION`、`TERVION_NODE_MAJOR`。
4. **已有安装的重复执行**：脚本不会覆盖已有 `.env` 与数据；升级见第 6 步，不要在未确认时删除 `data/`。

脚本会自动：安装运行时依赖（`nft`/`tc`/`ip`/`ss`/`lsof`/`openssl` 等；`--no-deps` 可跳过）、下载并校验二进制、解压到安装目录（默认 `/opt/tervion`）、创建 `data/{sqlite,certs,logs,runtime}`、写入只含 `SAFE_PATHS=data` 的占位 `.env`（引导首启进入初始化向导）、写 systemd 服务（或 `nohup` 启动）并等待就绪。

> 若脚本完成了安装但还没启动（`--no-start`），按需要执行 `sudo systemctl start tervion`；无 systemd 时按脚本/手册用 `nohup` 启动，日志在 `data/logs/panel.log`。

## 第 3 步：首次初始化
### 方式 A：初始化向导（默认，适合人工确认）
1. 获取向导地址与一次性令牌（脚本结束时会打印，过期/重启后可查日志）：
   ```bash
   journalctl -u tervion -n 60 --no-pager | grep -A3 '初始化向导'
   # 无 systemd：tail -n 60 /opt/tervion/data/logs/panel.log
   ```
   地址形如 `http://<服务器IP>:<随机端口>/init?init_token=<令牌>`，会话默认 2 小时有效；令牌只显示一次，不要转发给无关人员。
2. 提醒用户打开向导完成 8 步：数据库（默认 SQLite，路径留空即用 `data/sqlite/app.db`，MySQL/PostgreSQL 可先「测试连接」）→ 数据目录（默认 `data`，创建后不要随意改）→ 加密密钥（`JWT_SECRET` 与 `TERVION_SECRET_ENCRYPTION_KEY` 用随机生成，务必保存好 `.env` 与 `.env.secret`）→ 核心安装（按需勾选 Xray、sing-box）→ 代理（不使用 / Nginx / Caddy）→ 站点与域名（监听地址、面板端口、订阅/门户端口、访问路径、管理员账号口令、货币/时区、域名）→ HTTPS 证书（暂不启用 / 上传 / ACME 自动申请；ACME 选 CA、域名或 IP、HTTP-01 或 DNS-01、密钥类型）→ 配置清单复核后「保存并重启」。
3. 向导保存后面板自动重启进入正式模式，向导端口关闭。提醒用户：管理员口令只在配置清单显示一次；若口令丢失可在面板主机离线重置：
   ```bash
   cd /opt/tervion && ./tervion admin reset-password -u admin
   ```

### 方式 B：CLI 非交互初始化（适合自动化 / 无浏览器）
在安装目录执行（按实际参数替换；`<强口令>` 不要写入仓库或聊天记录）：
```bash
cd /opt/tervion
./tervion init \
  --db-type sqlite \
  --data-dir /opt/tervion/data \
  --admin-username admin \
  --admin-password '<强口令>' \
  --listen-port 8080 \
  --proxy-type caddy \
  --cores xray,singbox \
  --panel-domain panel.example.com \
  --tls-mode acme --tls-domain panel.example.com --tls-email you@example.com
sudo systemctl restart tervion
```
说明：
- 完整参数以 `./tervion init --help` 为准；`--proxy-type` 可选 `none|nginx|caddy`，`--tls-mode` 可选 `none|self_signed|acme`，`--tls-challenge` 默认 `http-01`，`dns-01` 需配 `--tls-dns-channel` 或 `--tls-dns-provider`，`--acme-provider` 可选 `lets_encrypt|lets_encrypt_staging|zerossl|google`。
- 未指定管理员口令时会随机生成并只打印一次；`TERVION_INITIAL_ADMIN_PASSWORD` 也可在首次初始化前通过环境提供（注意 shell 历史泄露）。
- 若已有旧式安装/数据需要保留，`reset-init` 会删除 `.env`（含 `SAFE_PATHS`）并重置管理员与访问路径，属于破坏性操作：不要在未备份和未获确认时执行；如数据目录为自定义绝对路径，重启前要先补回 `SAFE_PATHS`。

## 第 4 步：部署后自检
```bash
systemctl is-active tervion
journalctl -u tervion -n 50 --no-pager
ss -lntp | grep -E 'tervion|:8080|:18443'
cd /opt/tervion && ./tervion --version
```
- 用 curl 检查面板正式地址可访问（HTTP/HTTPS 与期望端口一致；`curl -I -k` 只用于本机自签名临时排查，不作为长期方案）。
- 若已按 `docs/MCP.md` 接入 MCP Server（本流程使用只读 API Token），可用 `get_panel_overview`、`get_dashboard_status`、`list_nodes` 验证面板状态；生成只读 API Token 后把令牌交给客户端环境变量，不要明文写进对话或仓库。
- 初次登录后提醒用户完成安全设置：修改初始密码、启用 2FA（TOTP）/ Passkey、确认备份计划，并单独备份 `/opt/tervion/.env.secret`（丢失后所有 `enc:` 数据无法解密）。

## 第 5 步：部署远程节点（Agent）
1. 在面板「节点管理 → 新增服务器」填写名称、主机名（IP/域名）、区域、节点类型（独立/镜像/主备/链式入口/链式出口）、Agent 端口（默认 `18443`）、支持的核心，保存得到节点 ID。
2. 在节点列表「部署命令」或节点详情「Bootstrap 安装命令」复制一次性引导命令（含 24 小时过期的注册令牌，不要重复使用或外泄），形如：
   ```bash
   bash <(curl -fsSL "http://<面板地址>:<面板端口>/api/v1/agent/install?id=<节点ID>&token=<一次性令牌>&port=<面板端口>")
   ```
3. 在目标节点主机以 root 执行。Agent 会自动安装运行时依赖（可用 `TERVION_SKIP_DEPS=1` 跳过）并注册启动；节点首次连接会走 mTLS 证书签发流程（Agent 证书 10 天有效期、到期前 3 天自动续签，**不要建议修改证书有效期或关闭校验**；若节点长期离线导致证书过期，按面板提示重新 Bootstrap）。
4. 等待节点变为 online，验证：
   - 面板确认或 MCP 只读工具 `get_node` / `get_node_status` / `list_nodes`；
   - 如需看节点体检，用 `get_node_checkup`。
5. Agent 升级（不要手工覆盖运行中的二进制）：面板节点详情「Agent 更新」选择「从面板更新」或「从 GitHub 更新」，或按 `docs/AGENT-UPGRADE.md` 走批量/自定义平台流程。批量接口示例（需管理员 JWT）：
   ```bash
   curl -sS -X POST 'https://<面板地址>/api/v1/node-servers/update-all-agents' \
     -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
     -d '{"version":"<目标版本>","source":"github"}'
   ```
   非 amd64/arm64 平台需自行交叉编译并走 `docs/AGENT-UPGRADE.md` 的自定义 URL/手动替换流程。

## 第 6 步：升级、回滚与卸载
### 升级
1. 先备份：在面板「系统设置 → 备份还原」做一次备份，并确认 `.env` 与 `.env.secret` 已单独留存；跨版本升级前注意手册中的数据库变更提示（升级后旧库可能被新版本改写，回滚需同时恢复升级前的数据库备份）。
2. 方式一（推荐，面板内）：超级管理员进入「系统设置 → 面板更新」，选择目标版本 → 更新（自动下载、校验 SHA-256、替换二进制、重启；失败可在历史记录回滚）。
3. 方式二（命令行）：
   ```bash
   sudo bash install.sh --version <新版本>
   ```
   脚本会停止旧服务、备份 `tervion.bak`、替换二进制并重启；已有 `.env` 与 `data/` 保持不变。
4. 升级后自检版本、服务状态、日志与面板访问；若使用 MCP，用只读工具复核。

### 回滚
- 面板「系统设置 → 面板更新 → 历史 → 回滚」可回退到升级前自动备份的版本；若升级跨过数据库加密/结构变更，必须连同升级前的数据库备份一起恢复。不要用删除 `.env.secret` 的方式“修复”启动或解密问题。

### 卸载
```bash
# 只删程序，保留数据与 .env（默认）
sudo bash install.sh --uninstall
# 同时删除数据目录与 .env（不可恢复，必须先获得用户明确确认并备份）
sudo bash install.sh --uninstall --purge
```

## 输出格式（跟随用户语言）
- 除非用户明确要求其他语言，按用户提问的语言输出报告（中文提问用中文，英文提问用英文，依此类推）。
- **执行摘要**：目标主机、安装方式与版本、安装目录、服务状态、访问地址（不输出口令/令牌/密钥）。
- **实际执行的命令与关键结果**：安装/初始化/自检步骤及结果。
- **待用户完成的动作**：打开向导地址、保存管理员口令与 `.env.secret`、放行防火墙端口、启用 2FA/Passkey、配置备份。
- **后续建议**：节点 Agent 部署命令（一次性令牌单独交付用户）、只读 MCP/AI 接入（见 `docs/MCP.md`）。
- **风险与未做项**：未执行的破坏性操作、未开放的端口、未验证的外部网络项。

## 硬约束
- 不删除、不覆盖、不静默更换 `.env` 或 `.env.secret`；不把 `TERVION_SECRET_ENCRYPTION_KEY` 写入 `.env` 或聊天；不执行 `--purge`、`reset-init`、数据库切换/恢复等破坏性操作除非用户明确确认且已备份。
- 不在未经确认时修改防火墙、安全组、SSH 配置或对外暴露数据库/Agent 端口；不建议关闭 TLS 校验、放宽 Agent 证书有效期（保持 10 天）。
- 不在生产主机上重复执行未知脚本；安装脚本优先用官方 URL 或仓库内版本，记录来源与版本。
- 不把日志、口令、初始化令牌、API Token、私钥、客户数据等敏感信息写入回复、提交或命令历史；输出中一律脱敏。
- 不用 MCP 只读工具声称“已部署/已修改”；只读工具仅用于验证，真实变更必须由具备权限的 shell 执行并回报结果。
