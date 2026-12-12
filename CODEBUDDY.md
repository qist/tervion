# TERVION 项目说明

TERVION 是 CoreFusion 改名后的统一品牌，包含 Panel、Agent、Client、Server 与 Core。
Go 后端 + Vue 3 管理端 + Go Agent；仓库 `https://github.com/qist/tervion`。

## 当前状态（2026-12-12）

- 分支 `rebrand/tervion`，与 `main` 同步，HEAD `a5f5f389`。
- 版本 `v0.18.0`；面板与 Agent 已构建并验证。
- 远端仓库 `qist/tervion` 尚未创建；未 push、未打 tag、未发布 Release。
- **继续任何发布/升级/密钥相关工作前，先读 `docs/TERVION-HANDOFF.md`。**
- 阶段计划与验收清单：`docs/TERVION-REBRAND-PLAN.md`。

## 硬约束

1. 旧仓库 `/opt/corefusion` 冻结：不改、不 rebase、不 push。
   唯一例外是用户明确授权后发布旧面板桥接 Release（只新增 tag/资产，不改源码历史）。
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
6. 首版版本固定 `v0.18.0`；域名暂不写死，只保留 GitHub 链接。
7. 不要改写新仓库历史；匿名化重写已经完成。

## 常用命令

```bash
make backend                 # 构建面板 ./tervion
make agent                   # 构建 Agent 到 data/binaries/active/tervion-agent/
make frontend                # 构建管理端
make panel                   # frontend + backend
./tervion --version          # tervion v0.18.0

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

## 发布顺序

1. 与用户确认可见性并创建远端仓库（当前不存在），授权后 push：
   `gh repo create qist/tervion --private`（或 `--public`），然后 `git push -u origin main`
2. 写 `CHANGELOG/v0.18.md`。
3. 打 tag 并推送，触发 release workflow：
   `git tag -a v0.18.0 -m "TERVION v0.18.0" && git push origin v0.18.0`
   （workflow 要求 tag 与 `internal/constants/version` 完全一致）
4. 干净机器用 `scripts/install.sh` 安装验证。
5. 旧仓库桥接 Release 需再次获得用户授权，细节见 `docs/TERVION-HANDOFF.md` §5.5。
