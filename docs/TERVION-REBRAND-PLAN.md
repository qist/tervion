# TERVION 改名与迁移计划

- 状态：执行中
- 基线：CoreFusion `v0.17.1` / `657f4529b`
- 新仓库：`qist/tervion`（本地 `/opt/tervion`）
- 旧仓库：`qist/corefusion`（冻结，不再改动）
- 当前分支：`rebrand/tervion`
- 目标首版：`v0.18.0`（建议，可改为 `v0.1.0`）

## 1. 目标

1. 用 **TERVION** 作为新的统一品牌，覆盖 Panel、Agent、Client、Server、Core。
2. 新仓库独立发展，旧 `corefusion` 仓库保持原样，作为历史与旧安装的参考。
3. 先把构建身份改成 TERVION，再改运行身份，最后改界面、文档和发布流程。
4. 每一步都可构建、可测试、可回滚；不在旧仓库上做任何修改。

## 2. 非目标

- 不在第一版做 `corefusion` → `tervion` 的自动升级。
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
| 环境变量前缀 | `COREFUSION_*` | `TERVION_*` | P3 |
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
- [x] 备份完整仓库：`/tmp/tervion-before-cleanup.bundle`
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

- [ ] `deploy/corefusion.service` → `deploy/tervion.service`，描述、`WorkingDirectory`、`ExecStart`、日志路径改为 TERVION
- [ ] 安装目录 `/opt/corefusion` → `/opt/tervion`
- [ ] Agent 目录 `/opt/corefusion-agent` → `/opt/tervion-agent`
- [ ] 数据库默认名 `corefusion.db` → `tervion.db`
- [ ] 初始化标记 `.corefusion_init` → `.tervion_init`
- [ ] `COREFUSION_*` → `TERVION_*`，至少覆盖 ACME、Caddy、Nginx、测试开关
- [ ] Agent 服务名、自更新路径、配置路径、日志路径
- [ ] 安装脚本的 `REPO`、`DEFAULT_DIR`、服务名、卸载路径、raw URL、release asset 名
- [ ] 所有硬编码 `/opt/corefusion*` 的测试和脚本改为临时目录或 `/opt/tervion*`

验收：在临时目录跑安装脚本 dry-run；不触碰 `/opt/corefusion`；`systemd-analyze verify` 通过。

### P4：界面、文档与品牌资产

- [ ] `web/admin/index.html` 标题、favicon、PWA 名称
- [ ] `web/admin/package.json` name
- [ ] 16 语言 locales 中的品牌名、数据目录提示、Agent 路径提示
- [ ] `NodeServerDetail.vue` 里的 Agent 重启命令、配置路径、日志命令
- [ ] 16 语言 README / USER-GUIDE / LEGAL / THIRD_PARTY_LICENSES
- [ ] `docs/` 索引、截图、安装示例、版本号
- [ ] Logo、wordmark、favicon、社交预览图
- [ ] 保留历史 CHANGELOG，不改旧版本内容

验收：前端 `npm run build` 通过；文档链接检查通过；页面无 CoreFusion 残留（历史 CHANGELOG 除外）。

### P5：CI、发布与安装

- [ ] `.github/workflows/ci.yml`、`release.yml` 的 artifact 名、路径、二进制名
- [ ] Release 资产：`tervion-linux-amd64`、`tervion-linux-arm64`、`tervion-agent-linux-*`
- [ ] 安装脚本 raw URL 改为 `qist/tervion`
- [ ] 版本号 `internal/constants/version` 改为 `v0.18.0`
- [ ] `CHANGELOG/v0.18.md` 写 TERVION 首版说明
- [ ] GitHub Release、tag、校验和、许可证附件
- [ ] 可选：Docker 镜像、包管理器、官网下载页

验收：在测试机用安装脚本装到 `/opt/tervion`，Panel/Agent 能启动；旧 `/opt/corefusion` 不受影响。

### P6：迁移与兼容（可选）

- [ ] 写 `scripts/migrate-corefusion-to-tervion.sh`
- [ ] 停旧服务、备份数据、复制到新目录、改库名/标记/环境变量、装新服务
- [ ] Agent 重新 Bootstrap 或迁移证书
- [ ] 在文档中明确：不迁移也可以，旧 CoreFusion 继续可用

验收：测试数据目录完成迁移，回滚脚本可用。

## 7. 风险与回滚

| 风险 | 处理 |
|---|---|
| 旧用户 `systemctl restart corefusion` 失效 | 旧仓库保持原样；TERVION 作为新安装，不覆盖旧服务 |
| 数据目录/数据库名变化导致读不到数据 | 第一版不自动迁移；P6 提供显式迁移脚本 |
| Agent 服务名/路径变化导致断连 | 新 Agent 用新路径；旧 Agent 继续连旧 Panel |
| 环境变量改名导致启动失败 | 启动时同时接受 `TERVION_*` 和 `COREFUSION_*` 一个版本，文档标记 deprecated |
| 16 语言文档漏改 | 用 `scripts/translate-docs.py` 和 i18n audit；发布前跑链接检查 |
| CI/Release 产物名不一致 | 以 `internal/runtime/agent/install_script.go` 和 release workflow 为准，双向核对 |
| 商标风险 | TERVION 已有 `tervion.ai` 等在用产品；使用差异化 Logo，并在正式发布前完成 CNIPA/USPTO/EUIPO 检索 |

回滚：删除 `/opt/tervion` 即可；旧仓库和旧安装完全不受影响。

## 8. 验证清单

```bash
cd /opt/tervion
go test ./...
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

- [ ] `git grep -n 'corefusion'` 只剩历史 CHANGELOG/迁移说明/兼容代码
- [ ] `git grep -n '/opt/corefusion'` 无生产路径残留
- [ ] `git grep -n 'COREFUSION_'` 只剩兼容读取
- [ ] Release 资产名与 Agent 自更新代码一致
- [ ] 安装脚本在干净测试机通过
- [ ] 旧仓库 `/opt/corefusion` 的 `git status` 仍为空

## 9. 待确认

1. 首版版本号用 `v0.18.0` 还是 `v0.1.0`？默认 `v0.18.0`。
2. 是否需要在第一版保留 `COREFUSION_*` 环境变量兼容？默认保留一个版本。
3. 是否需要 P6 迁移脚本？默认第一版不做，旧 CoreFusion 继续独立运行。
4. 是否购买 `tervion.com` / `tervion.net`？默认不阻塞，先使用 `tervion.io`。
