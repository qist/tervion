# TERVION 改名与迁移计划

- 状态：P0–P5 已完成；v1.0.0 / v1.1.0 已发布，v1.1.0 完成在线自更新验证
- 基线：CoreFusion `v0.17.1` / `657f4529b`
- 新仓库：`qist/tervion`（本地 `/opt/tervion`，Public）
- 旧仓库：`qist/corefusion`（冻结，不再改动）
- 当前分支：`main`（`rebrand/tervion` 同步）
- 当前提交：`4658c34e`
- 目标首版：`v1.0.0`（已确认）
- 最后更新：2026-12-12

## 1. 目标

1. 用 **TERVION** 作为新的统一品牌，覆盖 Panel、Agent、Client、Server、Core。
2. 新仓库独立发展，旧 `corefusion` 仓库保持原样，作为历史与旧安装的参考。
3. 先把构建身份改成 TERVION，再改运行身份，最后改界面、文档和发布流程。
4. 每一步都可构建、可测试、可回滚；不在旧仓库上做任何修改。

## 2. 非目标

- 不迁移旧数据目录/数据库：旧安装保留原目录、原 systemd 单元继续运行；新安装使用新路径。
- 二进制在线更新原地替换当前可执行文件（无论文件名叫 corefusion 还是 tervion），不要求改启动路径。
- 不复制旧仓库的 `data/`、`.env.secret`、证书、数据库、构建产物或 `node_modules`。
- 不一次性全仓盲替换；先分类，再按阶段替换。
- 不把 `tervion.com` / `tervion.net` 作为发布前提；当前只有 `tervion.io` 可用。

## 3. 品牌与命名

| 项目 | 取值 |
|---|---|
| 主品牌 | TERVION |
| Tagline | CONNECT EVERYTHING. CONTROL ANYWHERE. |
| 产品线 | TERVION Panel / Agent / Client / Server / Core |
| 域名 | `tervion.io`（`tervion.com`、`tervion.net` 已被占用） |
| GitHub | `https://github.com/qist/tervion` |
| Go Module | `github.com/qist/tervion` |
| 中文名 | 建议主品牌保留 TERVION；如需中文，可用“泰维恩”，但不要作为唯一品牌 |
| 许可证 | AGPL-3.0，版权仍为 `Copyright (C) 2026 qist` |

Logo 方向：以 `T` 的横竖结构做“节点 + 路径”，或用 `V` 做两条汇聚的连接线；整体偏几何、基础设施感，避免消费级 AI 产品的渐变风格。

## 4. 仓库策略

```bash
# 已执行
git clone --no-hardlinks /opt/corefusion /opt/tervion
cd /opt/tervion
git remote rename origin upstream
git remote add origin https://github.com/qist/tervion.git
git switch -c rebrand/tervion
```

- `origin`：新仓库 `qist/tervion`，暂时不 push。
- `upstream`：已移除，避免旧 ref 重新带入个人邮箱；需要对比时直接用 `/opt/corefusion` 或临时加回。
- 旧仓库 `/opt/corefusion` 不改、不 rebase、不 push。
- 新仓库保留历史；本地三个改名提交已压成一个匿名提交，历史对象已 gc。

## 5. 改名矩阵

| 类型 | 旧值 | 新值 | 阶段 |
|---|---|---|---|
| Go module | `corefusion` | `github.com/qist/tervion` | P1 |
| Go import | `corefusion/...` | `github.com/qist/tervion/...` | P1 |
| LDFLAGS | `-X corefusion/internal/constants.Version` | `-X github.com/qist/tervion/internal/constants.Version` | P1 |
| 面板命令目录 | `cmd/corefusion` | `cmd/tervion` | P2 |
| 面板二进制 | `corefusion` | `tervion` | P2 |
| 面板产物 | `corefusion-linux-*` | `tervion-linux-*` | P2 |
| Agent 产物 | `corefusion-agent-*` | `tervion-agent-*` | P2 |
| 面板服务 | `corefusion.service` | `tervion.service` | P3 |
| Agent 服务 | `corefusion-agent.service` | `tervion-agent.service` | P3 |
| 面板目录 | `/opt/corefusion` | `/opt/tervion` | P3 |
| Agent 目录 | `/opt/corefusion-agent` | `/opt/tervion-agent` | P3 |
| 数据库 | `corefusion.db` | `tervion.db` | P3 |
| 初始化标记 | `.corefusion_init` | `.tervion_init` | P3 |
| 环境变量前缀 | `CF_*` / `COREFUSION_*` | `TERVION_*`（旧名自动兼容并写回 .env） | P3 |
| 日志 | `/var/log/corefusion.log`、`/tmp/corefusion.log` | `/var/log/tervion.log`、`/tmp/tervion.log` | P3 |
| 安装脚本 | `qist/corefusion`、`/opt/corefusion` | `qist/tervion`、`/opt/tervion` | P3/P5 |
| 前端包名 | `corefusion-admin` | `tervion-admin` | P4 |
| UI 标题 | `CoreFusion` | `TERVION` | P4 |
| 文档 | 16 语言 CoreFusion | 16 语言 TERVION | P4 |
| CI/Release | `corefusion-*` 资产 | `tervion-*` 资产 | P5 |
| 测试/脚本路径 | `/opt/corefusion*` | `/opt/tervion*` 或临时目录 | P3/P5 |

### 不能盲替换的内容

- 外部依赖、第三方许可证里的 `CoreFusion` 引用先人工确认。
- 旧版本 CHANGELOG、历史文档中的 CoreFusion 属于历史记录，不改。
- 数据库已有值、用户数据、证书路径、mTLS CN/SAN 需要迁移策略，不能只改字符串。
- API 路由、Cookie、JWT issuer、localStorage key 等运行时标识先审计再改；避免用户登录态和 Agent 连接失效。

## 6. 分阶段执行

### P0：新仓库与计划（已完成）

- [x] 克隆到 `/opt/tervion`
- [x] `origin` 指向 `qist/tervion`，`upstream` 指向 `/opt/corefusion`
- [x] 创建 `rebrand/tervion` 分支
- [x] 写本计划

验收：旧仓库 `git status --short` 为空；新仓库可正常 `git log`。

### P0.5：历史清理（已完成）

- [x] 备份 refs：`/tmp/tervion-refs-before-cleanup.txt`
- [x] 备份完整仓库：`/tmp/tervion-before-cleanup.bundle`（临时文件已不存在；当前可用备份见 §10）
- [x] 删除旧重复历史线上的 10 个 `v0.13.0-alpha.1`–`alpha.16` tag
- [x] 验证 `git rev-list --all` 从 2245 降到 1455，重复历史不再可见
- [x] 删除临时 `.mailmap`，将个人邮箱与 `codebuddy` 作者统一重写到 qist GitHub noreply 身份
- [x] 清理 commit message 中的 Claude/Copilot `Co-Authored-By` trailer
- [x] 本地默认提交身份改为指定的 qist GitHub noreply
- [x] 重写历史中的 author/committer；旧 hash 已变化，改名前备份保留在 `/tmp/tervion-before-identity-rewrite.bundle`

### P1：构建身份（Go module）

- [x] `go mod edit -module github.com/qist/tervion`
- [x] 将所有 Go import 从 `corefusion/...` 改为 `github.com/qist/tervion/...`
- [x] 更新 `Makefile` 的 `LDFLAGS` 和帮助文本
- [x] 更新 `internal/constants/version.go` 里的示例路径
- [x] 准备 `internal/app/embed/dist` 占位，保证 `go test ./...` 可运行
- [x] `go test ./...`、`go vet ./...`
- [x] 构建面板二进制并检查 `--version`

验收：`go test ./...` 通过；`go build ./cmd/corefusion` 通过；二进制版本仍为 `v0.17.1`。

### P2：二进制与命令目录

- [x] `git mv cmd/corefusion cmd/tervion`
- [x] `Makefile`：`BINARY=tervion`、`./cmd/tervion`、`dist/tervion-linux-*`
- [x] Agent 产物改为 `tervion-agent-*`，`AGENT_DIR` 改为 `data/binaries/active/tervion-agent`
- [x] 更新 `internal/api/handlers/agent` 里的产物名前缀、下载路径和测试
- [x] 更新 `.github/workflows/ci.yml`、`release.yml` 的构建路径与产物名
- [x] 更新安装脚本、面板自更新、Agent 自更新与 `cmd/corefusion` 引用

验收：`make backend` 生成 `tervion`；`make agent` 生成 `tervion-agent-*`；`go test ./...`、`go vet ./...` 通过；下载/自更新路径一致。systemd 服务名与 `/opt/corefusion` 仍留到 P3。

### P3：运行身份

- [x] `deploy/corefusion.service` → `deploy/tervion.service`，描述、`WorkingDirectory`、`ExecStart`、日志路径改为 TERVION
- [x] 安装目录 `/opt/corefusion` → `/opt/tervion`
- [x] Agent 目录 `/opt/corefusion-agent` → `/opt/tervion-agent`
- [x] 数据库默认名 `corefusion.db` → `tervion.db`
- [x] 初始化标记 `.corefusion_init` → `.tervion_init`
- [x] `CF_*` / `COREFUSION_*` → `TERVION_*`，`.env` / `.env.secret` 启动时自动补齐新键并保留旧键，支持回滚，至少覆盖 ACME、Caddy、Nginx、测试开关
- [x] Agent 服务名、自更新路径、配置路径、日志路径（旧单元/旧目录自动识别）
- [x] 安装脚本的 `REPO`、`DEFAULT_DIR`、服务名、卸载路径、raw URL、release asset 名
- [x] 所有硬编码 `/opt/corefusion*` 的测试和脚本改为临时目录或 `/opt/tervion*`

验收：安装脚本可安装到 `/opt/tervion`；旧 `/opt/corefusion` 与 `corefusion.service` 不被改写；`systemd-analyze verify` 通过。

补充（已实现）：

- 面板/Agent 自更新使用 `os.Executable()` 原地替换，旧路径与旧单元名不影响更新。
- 面板 unit 名从 `/proc/self/cgroup` 动态解析；Agent 同时识别 `tervion-agent.service` 与 `corefusion-agent.service`。
- `.env` 自动补 `TERVION_*` 键并保留 `CF_*` 旧键，回滚旧二进制仍可读取同一份配置。

### P4：界面、文档与品牌资产

- [x] `web/admin/index.html` 标题、favicon、PWA 名称
- [x] `web/admin/package.json` name
- [x] 16 语言 locales 中的品牌名、数据目录提示、Agent 路径提示
- [x] `NodeServerDetail.vue` 里的 Agent 重启命令、配置路径、日志命令（自动适配新旧目录）
- [x] 16 语言 README / USER-GUIDE / LEGAL / THIRD_PARTY_LICENSES
- [x] `docs/` 索引、截图、安装示例、版本号
- [ ] Logo、wordmark、favicon、社交预览图
- [ ] 保留历史 CHANGELOG，不改旧版本内容

验收：前端 `npm run build` 通过；文档链接检查通过；页面无 CoreFusion 残留（历史 CHANGELOG 除外）。

### P5：CI、发布与安装

- [x] `.github/workflows/ci.yml`、`release.yml` 的 artifact 名、路径、二进制名
- [x] Release 资产发布：`tervion-linux-amd64`、`tervion-linux-arm64`、`tervion-agent-linux-*`（已发布并验证）
- [x] 安装脚本 `REPO`、默认目录、raw URL 改为 `qist/tervion`
- [x] 版本号构建参数改为 `v1.0.0`
- [x] `CHANGELOG/v1.0.md` 写 TERVION 首版说明
- [x] GitHub Release、tag、校验和、许可证附件
- [ ] 旧面板在线升级桥接（唯一需要旧仓库参与的动作）：在 `qist/corefusion` 发布一个桥接 Release，资产名沿用旧名 `corefusion-linux-{amd64,arm64}`（内容为 TERVION `v1.1.0` 面板二进制）及 `.sha256`；旧 Agent 同理可提供 `corefusion-agent-linux-*`。旧面板下载并原地替换后即切到 `qist/tervion`，后续版本不再需要桥接。**需要用户再次明确授权。**
- [ ] 可选：Docker 镜像、包管理器、官网下载页

验收（已完成）：Docker `ubuntu:22.04` 干净容器使用 `install.sh --version v1.0.0` 安装到 `/opt/tervion`，面板 `v1.0.0` 启动并进入首启向导；旧 `/opt/corefusion` 不受影响。

### P6：迁移与兼容（不做数据迁移）

- [x] 决定：不提供 `scripts/migrate-corefusion-to-tervion.sh`；旧安装保留原目录、原服务、原数据继续运行
- [x] 环境变量改名由程序启动时自动完成，不需要停机手动迁移
- [x] Agent 在线更新原地替换二进制，继续使用原目录与原证书
- [x] 文档明确：不迁移也可以，旧 CoreFusion 继续可用（见 `docs/TERVION-HANDOFF.md`）

验收：新安装与旧安装可在同一台机器并存；回滚只需删除 `/opt/tervion`，旧安装不受影响。

## 7. 风险与回滚

| 风险 | 处理 |
|---|---|
| 旧用户 `systemctl restart corefusion` 失效 | 旧仓库保持原样；TERVION 作为新安装，不覆盖旧服务 |
| 数据目录/数据库名变化导致读不到数据 | 不做自动迁移、不提供迁移脚本；新安装用新路径，旧安装照常运行；搬数据由用户手工处理 |
| 升级/回滚丢失或静默更换加密主密钥 | `.env.secret` 中 `TERVION_*`/`CF_*` 始终同值；文件存在但读写失败时拒绝启动；`.env` 与 `.env.secret` 冲突时保持 `.env` 优先且不自动改写；详见 `docs/TERVION-HANDOFF.md` |
| Agent 服务名/路径变化导致断连 | 新 Agent 用新路径；旧 Agent 继续连旧 Panel |
| 环境变量改名导致启动失败 | 启动时同时接受 `TERVION_*` 和 `COREFUSION_*` 一个版本，文档标记 deprecated |
| 16 语言文档漏改 | 用 `scripts/translate-docs.py` 和 i18n audit；发布前跑链接检查 |
| CI/Release 产物名不一致 | 以 `internal/runtime/agent/install_script.go` 和 release workflow 为准，双向核对 |
| 商标风险 | TERVION 已有 `tervion.ai` 等在用产品；使用差异化 Logo，并在正式发布前完成 CNIPA/USPTO/EUIPO 检索 |

回滚：删除 `/opt/tervion` 即可；旧仓库和旧安装完全不受影响。

## 8. 验证清单

```bash
cd /opt/tervion
# 本机 8080 附近端口被占用时跳过该测试；干净环境可去掉 -skip 跑全量
go test -count=1 -skip 'TestPrepareHTTP01TempServerWhenPortFree' ./...
go vet ./...
npm --prefix web/admin ci
npm --prefix web/admin run build
make panel
make agent
./tervion --version
systemd-analyze verify deploy/tervion.service
bash -n scripts/install.sh
```

发布前额外检查：

- [x] `git grep -n 'corefusion'` 只剩历史 CHANGELOG/迁移说明/兼容代码
- [x] `git grep -n '/opt/corefusion'` 无生产路径残留（仅兼容/测试/历史文档）
- [x] `git grep -n 'COREFUSION_'` 只剩兼容读取
- [x] Release 资产名与 Agent 自更新代码一致
- [ ] 安装脚本在干净测试机通过（待发布前执行）
- [x] 旧仓库 `/opt/corefusion` 的 `git status` 仍为空

## 9. 已确认的决定

1. 首版版本号：`v1.0.0`。
2. 环境变量：`TERVION_*` 为主；`CF_*` / `COREFUSION_*` 自动兼容，启动时在 `.env` / `.env.secret` 中补齐新键并保留旧键，保留一个版本。
3. 数据迁移：不写迁移脚本。旧目录、旧启动脚本、旧 systemd 单元保持原样；新安装使用新路径；在线更新原地替换二进制。
4. 域名：暂不在代码/文档里写死 `tervion.io`，只保留 GitHub 链接。
5. 旧仓库：`/opt/corefusion` 不改、不 rebase、不 push；唯一例外是用户明确授权后发布旧面板桥接 Release（需要推一个 tag），不修改源码历史。

## 10. 交接状态

- 发布提交 `a5033adc`：`feat: add ML-DSA-65 mTLS and random panel path (v1.1.0)`。
- `main` 与 `rebrand/tervion` 已同步；`origin` 为 `https://github.com/qist/tervion.git`。
- 远端仓库 `qist/tervion` 已创建（Public），`main` 已推送，tag `v1.1.0` 与 Release 已发布。
- 线上验证：v1.1.0 干净安装、v1.0.0 → v1.1.0 面板在线自更新、CoreFusion v0.17.1 数据/密钥原位切换、v0.17.1 Agent 在线升级、CA 自动迁移、Release 资产与 CI 均通过。
- 详细状态、验证证据、发布步骤、主密钥操作规范见 `docs/TERVION-HANDOFF.md`。
- 下一步：旧仓库桥接 Release（需再次授权）；Logo/wordmark/商标检索等品牌资产。
