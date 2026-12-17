# TERVION 交接文档

> 面向在 `/opt/corefusion`（当前工作区；历史兼容旧安装目录 `/opt/tervion`）继续工作的 AI 或维护者。最后更新：2026-12-17。
> 涉及发布、在线升级、`.env.secret`、改名时，先读完本文件。
> 阶段计划与验收清单见 `docs/TERVION-REBRAND-PLAN.md`。

## 0. 一分钟状态

| 项 | 值 |
|---|---|
| 仓库 | `/opt/corefusion`（当前工作区，兼容旧安装目录） → `https://github.com/qist/tervion.git` |
| 当前分支 | `main`（`rebrand/tervion` 同步） |
| 当前提交 | `f3b22c195`（tag `v1.1.4`，以 `git log -1` 为准） |
| 版本 | `v1.1.4`（2026-12-16 发布；`internal/constants/version`） |
| 构建 | 发布版本 `v1.1.4`；本轮改进（Webhook/资源告警/订阅线路路由/文档同步）尚未提交、未推送、未打 tag |
| 远端 | `qist/tervion` 已创建（Public）；`main` 已推送；tag `v1.0.0`–`v1.1.4` 与 Release 已发布 |
| 线上验证 | v1.0.0 → v1.1.0 面板在线自更新通过；v0.17.1 旧面板数据/密钥原地切换通过；v0.17.1 Agent 在线升级到 v1.1.0 通过 |
| 旧仓库桥接 | `qist/corefusion` 的 `v0.17.2` 桥接 Release 已发布；旧 v0.17.1 面板实测更新到 `tervion v1.1.0` 通过（§5.5） |
| 旧仓库状态 | `qist/corefusion` 已归档为只读；远端仅保留 `v0.17.1`（回滚）与 `v0.17.2`（桥接），旧 Release/Artifacts 已清理 |
| 本地旧代码 | `/opt/corefusion` @ `657f4529b` 保留；归档 bundle：`/opt/corefusion-v0.17.1-20261212.bundle`（74 MB，含 `v0.17.2` tag，附 `.sha256`） |
| 主密钥 | `.env.secret` 加固已完成：新旧键名同值，禁止静默换钥 |

当前没有待确认的发布动作；旧仓库桥接、远端清理与本地代码归档均已完成。发布顺序见 §5。

## 1. 仓库、身份与备份

- 新仓库 `origin`：`https://github.com/qist/tervion.git`。该远端仓库已于 2026-12-12 创建为 Public，`main` 已推送，tag `v1.0.0` 与 `v1.1.0` 已发布。
- 旧仓库 `qist/corefusion`：已于 2026-12-12 归档为只读，桥接 Release `v0.17.2` 已发布并验证（§5.5）。远端仅保留 `v0.17.1` 与 `v0.17.2`，其余 Release 与 Actions Artifacts 已清理。`/opt/corefusion` 本地目录按用户要求保留，不再改、不 rebase、不 push。
- 提交身份固定：

  ```text
  qist <7844620+qist@users.noreply.github.com>
  ```

- 新仓库历史已做过匿名化重写（个人邮箱、AI `Co-Authored-By` trailer、重复历史 tag）。**不要再改写历史**，否则已确认的匿名身份和提交哈希都会变。
- 可用备份（`/tmp` 是临时目录，可能被系统清理，重要数据请转存）：

  | 路径 | 内容 |
  |---|---|
  | `/tmp/tervion-before-identity-rewrite.bundle` | 身份重写前的完整仓库（约 74 MB） |
  | `/tmp/tervion-refs-before-cleanup.txt` | 清理前的 refs 列表 |

  计划文档里提到的 `/tmp/tervion-before-cleanup.bundle` 已不存在。

## 2. 已完成且已验证

### 2.1 品牌与运行时迁移

- Go module、import、LDFLAGS → `github.com/qist/tervion`。
- 命令目录 `cmd/corefusion` → `cmd/tervion`；面板二进制 `tervion`；Agent 产物 `tervion-agent-linux-*`。
- 服务与目录：`tervion.service`、`/opt/tervion`、`/opt/tervion-agent`、`tervion.db`、`.tervion_init`。
- 安装脚本默认仓库 `qist/tervion`、默认目录 `/opt/tervion`，16 语言帮助文本同步。
- 前端、16 语言 README/USER-GUIDE/LEGAL/THIRD_PARTY、面板标题、PWA、通知模板、证书包标题全部改为 TERVION。
- 版本 `v1.1.0`。

### 2.2 在线升级与回滚兼容

- 环境变量：`TERVION_*` 为主，旧 `CF_*` / `COREFUSION_*` 由 `internal/util/envcompat` 自动识别；启动时在 `.env` 里补新键并保留旧键，旧二进制回滚仍能读取同一份配置。
- 面板自更新：`os.Executable()` 原地替换，不依赖文件名叫 `corefusion` 还是 `tervion`；unit 名从 `/proc/self/cgroup` 动态解析。
- Agent 自更新：新 Agent 用 `/opt/tervion-agent` 与 `tervion-agent.service`；同时识别旧 `corefusion-agent.service` 和旧目录，在线更新原地替换二进制。
- 安装脚本与 release workflow 的资产名已统一为 `tervion-linux-*` / `tervion-agent-linux-*`，与 `internal/runtime/agent` 的下载逻辑一致。

### 2.3 加密主密钥加固（提交 `a5f5f389`）

这是本轮最重要的改动，目标是：**升级、回滚、重新初始化都绝不丢钥、绝不静默换钥**。

- `internal/security/crypto/secretfile.go`
  - 写入主密钥时，`TERVION_SECRET_ENCRYPTION_KEY` 与 `CF_SECRET_ENCRYPTION_KEY` **始终写同一个值**，并读回校验。
  - 存量文件只有旧键名时，原值复用并补出新键名；绝不生成第二把密钥。
  - 文件存在但不可读时，返回错误让调用方终止。
- `cmd/tervion/main.go`
  - `ensureEncryptionKey` 先读 `.env.secret`；文件存在但不可读/不可写 → `log.Fatalf`，拒绝生成新钥。
  - `.env` 与 `.env.secret` 主密钥冲突时，保持历史行为：**`.env` 优先**；只打 CRITICAL 日志，不改写任何一边。
- `internal/service/bootstrap/`
  - `reset-init` 后 `NewDraft` 复用 `.env.secret` 里已有的合法密钥。
  - `SaveEnv` 在 `.env.secret` 已存在但写失败时初始化失败，不再退回 `.env` 静默换钥。
  - 下载 `.env.secret` 的接口同时输出新旧两个键名，恢复到旧二进制也能用。
- `internal/util/envcompat/`
  - 新增 `SetPairValue`（两键同值原子写入）与 `MigrateFileExcept`（禁止把主密钥顺带复制进 `.env`）。
- 新增 8 组回归测试，覆盖双键同值、旧文件迁移、全新节点、`reset-init`、`.env` 优先级、搬家补别名等。

### 2.4 Agent mTLS ML-DSA-65 双栈（v1.1.0）

- **CA**：`ca_roots` 新增 `algorithm` 列；启动时确保 `ecdsa-p256` 与 `ml-dsa-65` 两套 CA 都存在（旧库首次升级会自动补 ML-DSA CA）。CA 私钥仍以 AES-256-GCM 加密存库。
- **证书签发**：`IssueAgentCertificatePair` 同时签发 ECDSA 与 ML-DSA-65 证书，二者共享 serial（吊销一次即覆盖两套）；ECDSA 字段保持为主证书，旧 Agent 与回滚路径不变。
- **面板 gRPC**：同时持有 ECDSA + ML-DSA-65 服务证书。新 Agent 通过 ALPN `tervion-mtls-pq` 显式选择 ML-DSA 服务证书；旧 Agent 不声明该 ALPN，继续走 ECDSA。不能仅依赖 Go 的多证书自动选择（会打断只信任旧 CA 的新客户端）。
- **Agent 端**：新增 `certs/agent-pq-cert.pem` / `agent-pq-key.pem`，与旧 `agent-cert.pem` / `agent-key.pem` 并存；连接时优先携带 ML-DSA 客户端证书，同时保留 ECDSA 供旧面板选择。收到续期命令后写盘并立即重连，使 PQ 认证生效。
- **续期与信任锚**：`RenewCertCommand` 新增 ML-DSA 证书/私钥、双 CA bundle 字段；旧 Agent 忽略未知字段。PQ 材料只通过已认证的 mTLS 流下发，不经 bootstrap HTTP（避免 CDN 替换信任锚）。Agent 的 CA bundle 包含新旧两套 CA。
- **兼容矩阵**：新 Agent/新面板走 ML-DSA；新 Agent/旧面板回退 ECDSA；旧 Agent/新面板保持 ECDSA；回滚旧 Agent 仍读 ECDSA 主证书。
- **测试**：`internal/runtime/agent/pq_mtls_test.go` 覆盖双 CA 生成、证书对签发、ALPN 选择、生产配置下的真实 mTLS 握手（新 Agent 选 ML-DSA、旧 Agent 选 ECDSA、新 Agent 连旧面板回退 ECDSA）；`cmd/agent/pq_cert_test.go` 覆盖 PQ 证书加载与续期落盘。线上已验证 v0.17.1 Agent 连接 v1.1.0 面板并可在线升级到 v1.1.0。

## 3. 验证证据（当前源码）

以下命令均在 `/opt/tervion` 当前提交上执行过：

```bash
gofmt -l <changed files>          # 无输出
go vet ./...                      # 通过
go test -count=1 ./internal/security/crypto ./internal/util/envcompat \
  ./internal/service/bootstrap ./cmd/tervion   # 全部 ok
go test -count=1 -skip 'TestPrepareHTTP01TempServerWhenPortFree' ./...  # 退出码 0，无 FAIL
make backend && make agent        # 成功
./tervion --version               # tervion v1.1.0
```

此前还验证过：

```bash
npm --prefix web/admin ci
npm --prefix web/admin run build
make frontend && make backend && make agent
systemd-analyze verify deploy/tervion.service
bash -n scripts/install.sh
python3 scripts/gen-install-i18n.py --check
```

`TestPrepareHTTP01TempServerWhenPortFree` 因测试机端口占用被跳过，不是代码失败；如要在干净环境跑全量，可去掉 `-skip` 再试。

二进制位置：

- 面板：`/opt/tervion/tervion`
- Agent：`data/binaries/active/tervion-agent/tervion-agent-linux-amd64`

最终发布前如再改 Go 代码，必须重新执行 `make backend && make agent`，不要直接使用旧二进制。

## 4. 发布状态与剩余事项

| 事项 | 状态 | 需要 |
|---|---|---|
| 推送到 `qist/tervion` | 已完成（Public，`main` = `a5033adc`） | — |
| `CHANGELOG/v1.1.md` | 已完成 | — |
| tag `v1.1.0` + GitHub Release | 已发布 | — |
| Release 资产与校验和 | 已发布并验证（amd64/arm64 + sha256） | — |
| 干净测试机安装验证 | 已完成（Docker ubuntu:22.04，v1.1.0 `install.sh` + 首启向导） | — |
| v1.0.0 → v1.1.0 在线升级 | 已完成（面板自更新；`.env`/`.env.secret` 不变，CA 自动补 ML-DSA-65） | — |
| CoreFusion v0.17.1 → TERVION v1.1.0 | 已完成（二进制原位替换模拟桥接；旧目录/旧 `.env`/旧 `.env.secret`/旧数据库/旧 CA 原地切换；管理员登录正常） | — |
| v0.17.1 Agent → v1.1.0 | 已完成（旧 Agent 连接新面板后由面板在线升级；二进制 SHA 与 Release 一致） | — |
| 旧仓库桥接 Release | 已完成：`qist/corefusion` `v0.17.2`，旧 v0.17.1 面板实测更新到 `tervion v1.1.0` | — |
| 旧仓库清理与归档 | 已完成：保留 `v0.17.1`/`v0.17.2`；删除其余 134 个 Release 与 52 个 Artifacts；仓库已归档 | — |
| 本地旧代码归档 | 已完成：`/opt/corefusion-v0.17.1-20261212.bundle`（74 MB，含 `v0.17.2` tag） | — |
| Logo / wordmark / 社交预览图 | 未完成 | 设计资源 |
| `tervion.ai` 等商标检索 | 未完成 | 发布前人工检索 |
| 可选 Docker / 包管理器 / 官网 | 未开始 | 后续版本 |

## 5. 发布步骤（建议顺序）

### 5.1 创建远端仓库并 push（已完成）

2026-12-12 已按 **Public** 可见性创建 `qist/tervion` 并推送 `main`；以下命令保留作复盘：

```bash
gh repo create qist/tervion --public
```

然后推送：

```bash
cd /opt/tervion
git status --short                 # 必须为空
git push -u origin main
git push origin rebrand/tervion    # 可选，保留工作分支
```

若用户已手动创建仓库，跳过创建命令直接 push。不要 force push。

### 5.2 写首版 CHANGELOG（已完成）

新建 `CHANGELOG/v1.0.md`，可参考 `CHANGELOG/v0.17.md` 的格式。至少写清：

- TERVION 首次发布，替代 CoreFusion 品牌。
- 新仓库、新安装路径、新服务名；旧安装不受影响。
- 环境变量与自更新兼容策略。
- `.env.secret` 主密钥安全保证（新旧键同值、拒绝静默换钥）。
- 不提供数据迁移脚本；旧安装可继续运行。

### 5.3 打 tag 并发布（已完成）

release workflow 会校验 **tag 必须等于 `internal/constants/version`**（当前是 `v1.1.0`）：

```bash
cd /opt/tervion
git tag -a v1.1.0 -m "TERVION v1.1.0"
git push origin v1.1.0
```

workflow 会构建并上传：

- `tervion-linux-amd64` / `tervion-linux-arm64`
- `tervion-agent-linux-amd64` / `tervion-agent-linux-arm64`
- 对应 `.sha256` 与 `SHA256SUMS.txt`

发布后检查 Release 页面资产完整、`./tervion --version` 为 `tervion v1.1.0`。
2026-12-12 已验证：Release 非 draft、资产齐全（面板/Agent 双架构 + sha256 + 许可证），匿名下载与校验和通过。

### 5.4 干净机器安装验证（已完成）

2026-12-12 已在 Docker `ubuntu:22.04` 完成 v1.1.0 干净安装：release 下载、sha256、安装到 `/opt/tervion`、`tervion v1.1.0`、首启初始化向导均通过。另已验证：

- v1.0.0 面板通过 `/api/v1/system/update` 在线自更新到 v1.1.0：`.env`/`.env.secret` 校验和不变、管理员可重新登录、`ca_roots` 自动补出 `ml-dsa-65` CA。
- CoreFusion v0.17.1 旧面板的数据、`.env`（仅 `CF_*`）、`.env.secret`（仅 `CF_SECRET_ENCRYPTION_KEY`）和旧数据库原位切换到 TERVION v1.1.0：旧管理员登录正常、旧 web_path 正常、`.env.secret` 保留旧键并补出同值 `TERVION_SECRET_ENCRYPTION_KEY`、旧 `CoreFusion Agent CA` 保留并补出 ML-DSA-65 CA。
- v0.17.1 Agent 连接 v1.1.0 面板成功；从面板触发在线升级后二进制 SHA 与 `tervion-agent-linux-amd64` Release 完全一致，版本上报 `v1.1.0`，面板同时签发 ECDSA + ML-DSA-65 证书。

```bash
curl -fsSL https://raw.githubusercontent.com/qist/tervion/main/scripts/install.sh | sudo bash
systemctl status tervion --no-pager
journalctl -u tervion -n 100 --no-pager
```

确认：

- 安装目录 `/opt/tervion`，服务 `tervion.service`。
- 首次启动生成 `.env.secret`（0600），其中新旧两个键名同值。
- 旧 `/opt/corefusion` 与 `corefusion.service` 完全不受影响。

### 5.5 旧仓库桥接 Release（已完成）

目的：让仍在跑旧 CoreFusion 面板的机器自动升级到 TERVION。

原因：旧面板写死 `PanelGitHubRepo = qist/corefusion`，资产名写死 `corefusion-linux-<arch>`；它只跳过 draft，取 releases 列表第一条作为最新版本，并用**字符串比较**判断是否有更新。因此必须在旧仓库发布一个比 `v0.17.1` 新的非 draft Release，资产名沿用旧名。

执行结果（2026-12-12）：

- Release：`qist/corefusion` `v0.17.2`，官方 Release（非 prerelease，Latest），tag 指向旧 HEAD `657f4529b93d1e3c4a37da9d8ee789566e05bcf9`，不改源码历史。
- 资产：`corefusion-linux-{amd64,arm64}`、`corefusion-agent-linux-{amd64,arm64}`，附同名 `.sha256`、`SHA256SUMS.txt`、`BUILD-INFO.txt`、许可证文件。资产内容与 Tervion `v1.1.0` 官方二进制 SHA256 完全一致。
- 实测：用旧 `v0.17.1` 面板在容器中检查更新，识别到 `v0.17.2`，下载并校验成功，原地替换二进制并重启；`/api/v1/system/stats` 返回 `version: v1.1.0`，旧管理员账号可登录。
- 数据：旧数据库、`.env`、`.env.secret` 保留；`.env` 自动补出 `TERVION_*` 同义键，`.env.secret` 双键同值；`ca_roots` 自动补出 `ml-dsa-65` CA，旧 `ecdsa-p256` CA 保留。
- 清理：删除其余 134 个 Release（约 33 GB）与 52 个 Actions Artifacts（约 2.1 GB），仅保留 `v0.17.1`（回滚）与 `v0.17.2`（桥接，约 685 MB）；随后仓库归档为只读。
- 归档后再次验证：`releases/latest` 仍为 `v0.17.2`，资产可匿名下载，`SHA256SUMS.txt` 正常。
- 本地归档：`/opt/corefusion` 保留，代码 bundle 为 `/opt/corefusion-v0.17.1-20261212.bundle`（74 MB，含全部分支与 `v0.17.2` tag），校验和见同名 `.sha256`。

关键命令（复盘）：

```bash
# 下载并校验 Tervion 官方资产后，按旧名生成桥接资产
cp tervion-linux-amd64 corefusion-linux-amd64
sha256sum corefusion-linux-amd64 > corefusion-linux-amd64.sha256

# 先发 prerelease 做旧面板测试，通过后转正
gh release create v0.17.2 --repo qist/corefusion \
  --target 657f4529b93d1e3c4a37da9d8ee789566e05bcf9 \
  --prerelease --latest=false --title "v0.17.2 bridge to TERVION v1.1.0" ...
gh release edit v0.17.2 --repo qist/corefusion --prerelease=false --latest ...

# 清理旧 Release/Artifacts，最后归档
gh release delete <old-tag> --repo qist/corefusion --yes
gh api -X DELETE repos/qist/corefusion/actions/artifacts/<id>
gh api -X PATCH repos/qist/corefusion -F archived=true

# 本地代码归档
cd /opt/corefusion
git bundle create /opt/corefusion-v0.17.1-20261212.bundle --all
git bundle verify /opt/corefusion-v0.17.1-20261212.bundle
```

说明：

- 旧面板更新会保留 `.bak`，出问题可回滚；回滚后的旧二进制仍读旧键名，`.env.secret` 双键同值正是为此准备。
- 归档仓库不影响 Release 资产下载；旧面板仍能检查并安装 `v0.17.2`。
- 后续如需在旧仓库做任何写入，必须先取消归档并重新获得用户明确授权。

### 5.6 品牌资产与商标

- Logo / wordmark / favicon / 社交预览图仍是占位状态，发布前替换。
- `tervion.ai` 等已有同名产品，正式商用前做 CNIPA / USPTO / EUIPO 检索，并保持视觉差异化。

## 6. 加密主密钥操作规范

### 6.1 不变量

1. `.env.secret` 是唯一主密钥文件，权限必须 `0600`。
2. 文件内新旧两个键名必须同时存在且值相同：

   ```text
   TERVION_SECRET_ENCRYPTION_KEY=<64 位 hex>
   CF_SECRET_ENCRYPTION_KEY=<同一个值>
   ```

3. 丢失 `.env.secret` = 库内所有 `enc:` 密文永久不可解。备份数据库时必须一起备份该文件。
4. 不允许为了“修复”启动问题删除 `.env.secret` 让程序重新生成；那会直接报废历史密文。

### 6.2 启动行为

| 场景 | 行为 |
|---|---|
| `.env.secret` 不存在 | 生成新密钥，新旧键名同时写入 |
| `.env.secret` 只有旧键 | 原值复用，补出新键，不换钥 |
| `.env.secret` 只有新键 | 原值复用，补出旧键 |
| `.env.secret` 存在但不可读 | 拒绝启动（`log.Fatalf`），不生成新钥 |
| `.env.secret` 存在但不可写 | 拒绝继续使用未落盘的新钥 |
| `.env` 与 `.env.secret` 都有且不同 | 保持 `.env` 优先；打 CRITICAL；不改写任何一边 |
| `reset-init` | 保留 `.env.secret`，重新初始化复用已有密钥 |

### 6.3 两边密钥冲突时的处理 SOP

当前代码只告警、不自动裁决。现场按以下步骤处理：

1. 停止服务，先备份：

   ```bash
   install -m 600 .env /root/tervion-env-backup-$(date +%F)
   install -m 600 .env.secret /root/tervion-env-secret-backup-$(date +%F)
   ```

2. 确认哪把密钥能解开历史数据。可在**副本**环境分别测试，观察已有 `enc:` 值（如数据库 DSN、DNS/支付凭据）是否可正常读取；不要在主环境反复试。
3. 选定正确密钥后，把 `.env.secret` 两个键名都改成该值，并删除 `.env` 里的主密钥行（或也改成同一值），避免 `.env` 优先级把错误密钥带回来。
4. 启动服务，确认历史密文可读，再观察一段时间后清理备份。
5. 绝不能用 `reset-init` 处理密钥冲突；它不是恢复工具。

### 6.4 备份与恢复

- 备份：`.env.secret` + 数据库一起离线保存；不要放进普通 `.env`、截图或日志。
- 恢复：把备份文件放回工作目录，权限 `chmod 600`；确保两个键名都存在且同值。
- 面板初始化向导的“下载 `.env.secret`”已经同时包含新旧键名，可直接用于恢复或回滚。

## 7. 风险与回滚

| 风险 | 处理 |
|---|---|
| 旧安装升级后服务名/路径变化 | 在线升级原地替换二进制，不改 unit 与目录；新安装才用 `/opt/tervion` |
| 二进制回滚后读不到密钥 | `.env.secret` 保留 `CF_SECRET_ENCRYPTION_KEY`，与新键同值 |
| 主密钥文件损坏/权限错误 | 拒绝启动，不生成新钥；按 §6.3 恢复 |
| 旧仓库桥接 Release 发错 | 旧面板保留 `.bak`；删除/撤回 Release 后重新发布正确资产 |
| 旧仓库被误改 | 旧仓库应始终 `git status` 为空；桥接动作只允许新增 tag/Release |
| 商标冲突 | 发布前检索；准备备用名与 Logo |

回滚新安装：删除 `/opt/tervion`、`tervion.service` 即可，旧安装不受影响。

## 8. 关键文件索引

| 文件 | 作用 |
|---|---|
| `internal/util/envcompat/envcompat.go` | 新旧环境变量映射、`.env` 迁移、`SetPairValue`、`MigrateFileExcept` |
| `internal/security/crypto/secretfile.go` | `.env.secret` 读写、双键同值、主密钥读取与迁移 |
| `cmd/tervion/main.go` | `loadEnv` 优先级、`ensureEncryptionKey` 启动保护 |
| `internal/service/bootstrap/bootstrap.go` | `NewDraft` 复用已有密钥 |
| `internal/service/bootstrap/complete.go` | `SaveEnv` 密钥落盘失败处理 |
| `internal/service/bootstrap/server.go` | 下载 `.env.secret` 时输出双键 |
| `internal/runtime/agent/systemd_unit.go` | 新旧 Agent unit/目录识别 |
| `internal/runtime/agent/agent_updater.go` | Agent 自更新仓库与资产名 |
| `scripts/install.sh` | 安装/卸载/升级，默认 `/opt/tervion` |
| `deploy/tervion.service` | 新面板 systemd 单元 |
| `.github/workflows/release.yml` | tag 发布、资产名、校验和 |
| `docs/TERVION-REBRAND-PLAN.md` | 阶段计划与验收清单 |
| `docs/TERVION-HANDOFF.md` | 本文件 |

## 9. 新会话续接清单

在新仓库开始新会话时，按顺序确认：

1. `cd /opt/tervion && git status --short && git log --oneline -3`，确认工作树干净、HEAD 与远端关系符合预期。
2. 读本文件与 `docs/TERVION-REBRAND-PLAN.md`。
3. 远端仓库 `qist/tervion` 已创建并发布；未获得用户明确授权前，仍不要 push、不要打 tag、不要发布 Release。
4. 后续版本按 §5.2 → §5.3 → §5.4 发布并验证。
5. 旧仓库桥接已完成并归档，见 §5.5；如需在旧仓库做新的写入，先取消归档并重新获得用户明确授权。
6. 任何涉及 `.env.secret` 的改动，先对照 §6 的不变量，不要生成、覆盖或删除主密钥。
