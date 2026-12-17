# TERVION 项目说明

TERVION 是 CoreFusion 改名后的统一品牌，包含 Panel、Agent、Client、Server 与 Core。
Go 后端 + Vue 3 管理端 + Go Agent；仓库 `https://github.com/qist/tervion`。

## 当前状态（2026-12-17）

- 分支 `main`，当前发布提交 `f3b22c195`（tag `v1.1.4`）。
- 版本 `v1.1.4`（`internal/constants/version`）；v1.1.1–v1.1.4 变更见 `CHANGELOG/v1.1.md`。
- 远端仓库 `qist/tervion` 已创建（Public），`main` 已推送，tag `v1.0.0`–`v1.1.4` 与 Release 已发布。
- 线上验证：v1.1.0 干净安装、v1.0.0 → v1.1.0 面板在线自更新、CoreFusion v0.17.1 数据/密钥原位切换、v0.17.1 Agent 在线升级到 v1.1.0 均通过。
- 工作区当前有未提交/未推送的本轮改进：Webhook 通知渠道、节点资源告警、订阅线路路由与文档同步（见 `/opt/corefusion-private/design/IMPROVEMENT_PLAN_2026-12.md`）。
- 旧仓库 `qist/corefusion` 的 `v0.17.2` 桥接 Release 已发布并实测通过；远端已清理并归档为只读；本地代码归档 `/opt/corefusion-v0.17.1-20261212.bundle`。
- **继续任何发布/升级/密钥相关工作前，先读 `docs/TERVION-HANDOFF.md`。**
- 阶段计划与验收清单：`docs/TERVION-REBRAND-PLAN.md`。

## 硬约束

1. 旧仓库 `qist/corefusion` 已归档为只读，`/opt/corefusion` 本地目录保留：不改、不 rebase、不 push。
   桥接 Release `v0.17.2` 已完成并验证；如需在旧仓库做新的写入，先取消归档并重新获得用户明确授权。
2. 未获得用户明确授权前，不 push、不打 tag、不发布 Release。
3. 提交身份固定为：

   ```text
   qist <7844620+qist@users.noreply.github.com>
   ```

4. `.env.secret` 是加密主密钥文件，绝不能丢、不能静默更换：
   - `TERVION_SECRET_ENCRYPTION_KEY` 与 `CF_SECRET_ENCRYPTION_KEY` 必须同时存在且同值。
   - 文件存在但不可读/不可写时应拒绝启动，不能生成新钥。
   - `.env` 与 `.env.secret` 冲突时保持 `.env` 优先，只告警，不自动改写。
   - 不得删除 `.env.secret` 来“修复”启动问题。
5. 不做数据迁移脚本。旧安装保留原目录、原服务、原数据继续运行；新安装使用新路径。
6. 首版版本固定 `v1.0.0`；域名暂不写死，只保留 GitHub 链接。
7. 不要改写新仓库历史；匿名化重写已经完成。

## 常用命令

```bash
make backend                 # 构建面板 ./tervion
make agent                   # 构建 Agent 到 data/binaries/active/tervion-agent/
make frontend                # 构建管理端
make panel                   # frontend + backend
./tervion --version          # tervion v1.1.4

go test ./...
go vet ./...
npm --prefix web/admin ci
npm --prefix web/admin run build

systemd-analyze verify deploy/tervion.service
bash -n scripts/install.sh
```

本机全量测试需跳过端口占用测试：

```bash
go test -count=1 -skip 'TestPrepareHTTP01TempServerWhenPortFree' ./...
```

## 代码结构（常用）

- `cmd/tervion/`：面板入口；`loadEnv`、`ensureEncryptionKey` 在 `main.go`。
- `cmd/agent/`：Agent 入口。
- `internal/util/envcompat/`：`TERVION_*` 与旧 `CF_*` / `COREFUSION_*` 兼容、`.env` 迁移。
- `internal/security/crypto/`：`.env.secret` 与主密钥处理。
- `internal/service/bootstrap/`：初始化向导、`reset-init`、密钥落盘。
- `internal/runtime/agent/`：Agent 安装、自更新、新旧 unit 识别。
- `web/admin/`：Vue 管理端。
- `scripts/install.sh`：安装/卸载/升级脚本。
- `deploy/tervion.service`：面板 systemd 单元。
- `.github/workflows/`：CI 与 tag 发布。

## 发布顺序（v1.1.0 历史记录，当前最新 v1.1.4）

1. 已创建 `qist/tervion`（Public）并推送 `main`。
2. 已写 `CHANGELOG/v1.0.md`。
3. 已打 tag `v1.1.0` 并触发 release workflow（tag 必须等于 `internal/constants/version`）。
4. 已在 Docker 干净容器用 `scripts/install.sh` 完成安装与首启验证。
5. 旧仓库桥接 Release 需再次获得用户授权，细节见 `docs/TERVION-HANDOFF.md` §5.5。
