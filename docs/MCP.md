# TERVION MCP 与 AI 管理接入

> 语言： 简体中文 · [English](MCP.en.md)

面向希望让 AI 客户端（Codex、Claude、OpenCode 等）以**可控、可审计、默认只读**方式查看和诊断 TERVION 面板的部署者。

整体链路：

```text
AI 客户端 ──stdio(MCP)──> tervion mcp ──HTTPS + Bearer tv_...──> 面板管理 API (/api/v1/*)
                                                                    └─ RBAC + 作用域 + 审计
```

- **认证**：使用长期有效的 **API Token**（`tv_` 前缀），不需要也不应该把管理员密码 / 2FA 动态码交给 AI 客户端。
- **权限**：API Token 自带 `role`（不得超过创建者当前角色）与 `scope`（`read` / `write`）。`read` 作用域的令牌在服务端会被中间件拒绝任何非 `GET/HEAD/OPTIONS` 请求（403 `API_TOKEN_READ_ONLY`）。`write` 作用域的令牌默认仍不能写入：必须通过 `operation_allowlist` 显式列出 Operation Catalog 的 A 级可逆写操作，或显式设置 `unrestricted_writes: true`（两者互斥）；白名单为空且未开启 `unrestricted_writes` 时默认拒绝所有写操作（403 `API_TOKEN_OPERATION_DENIED`）。
- **写确认**：受控写流程为 `plan_change` → 用户确认 → `confirm_change`。`confirm_change` 通过 MCP elicitation（form 模式的布尔字段 `confirm`）在客户端界面直接询问用户；仅当用户接受并勾选确认时才发送写请求，客户端不支持 elicitation 或用户拒绝/取消/未勾选时 fail-closed，不执行写入。面板侧还会校验 `X-Tervion-MCP-Operation-ID` 与目录操作一致（不匹配返回 403 `API_TOKEN_OPERATION_MISMATCH`）。
- **审计**：通过 API Token 产生的管理端写操作（含被拒绝的写请求）在 `security_audit_events` 中归因到 `api_token_id` 与 `mcp_operation_id`（`metadata_json` 含 `auth_type: "api_token"` 与 `api_token_id`）；令牌创建/吊销本身记录 `api_token_create` / `api_token_revoke`，其中创建事件 metadata 含 `role`、`scope`、`operation_allowlist` 与 `unrestricted_writes`。
- **脱敏**：MCP 客户端解析响应前会递归把密码、令牌、密钥、`key` / `access_key` / `credential` / `signature` 等敏感字段、TOTP、DSN、明文等替换为 `[REDACTED]`（`token_masked`、`token_prefix`、`public_key`、`key_type`、`*_status`、`*_configured` 等元数据保留）；字符串值里的 URL 内嵌凭据（`scheme://user:pass@host`）、敏感查询参数与 `Bearer` / `password=` 等凭据也会脱敏，非 JSON 响应文本同样先脱敏再截断。

---

## 1. 创建 API Token

API Token 保存在 `api_tokens` 表，数据库只存 SHA-256 哈希与短前缀，**明文只在创建响应中返回一次**。

**在管理端页面创建（推荐）**：登录面板 → 右上角用户名 → **API 令牌** → 填写名称、权限范围（默认只读，MCP 推荐只读；仅在其他自动化确实需要写入时选择读写，并配置可调用的写操作白名单或显式开启「允许所有写操作」）、角色上限（不能超过当前账号角色）与有效期（1–365 天）→ 创建后立即复制/保存明文（仅显示一次）；列表中可查看前缀、角色、作用域、写白名单/未限制状态、状态、到期时间与最近使用时间，并可随时二次确认吊销。以下为命令行 / 外部创建方式：

先登录管理员账号获取 JWT：

```bash
curl -sS -X POST https://<面板域名>/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"你的密码"}'
```

用返回的 `access_token` 创建只读令牌（推荐给 MCP 使用）：

```bash
curl -sS -X POST https://<面板域名>/api/v1/auth/api-tokens \
  -H "Authorization: Bearer <access_token>" \
  -H 'Content-Type: application/json' \
  -d '{"name":"ai-mcp","role":"viewer","scope":"read","expires_in_days":90}'
```

响应示例：

```json
{
  "data": {
    "plaintext": "tv_<64位十六进制，只显示这一次>",
    "token": {
      "id": 1,
      "user_id": 1,
      "name": "ai-mcp",
      "token_prefix": "tv_1a2b3c4d",
      "role": "viewer",
      "scope": "read",
      "expires_at": "2027-03-21T00:00:00Z",
      "last_used_at": null,
      "revoked_at": null,
      "created_at": "2026-12-21T00:00:00Z",
      "updated_at": "2026-12-21T00:00:00Z"
    },
    "warning": "save this token now; it will not be shown again"
  }
}
```

字段与约束：

| 字段 | 说明 |
|---|---|
| `name` | 令牌名称，最长 100 字符；省略时为 `ai-token` |
| `role` | `viewer` / `operator` / `admin` / `super_admin`，默认 `viewer`；不能高于创建者当前角色（否则 403）；实际生效角色 = `min(token.role, 用户当前角色)` |
| `scope` | `read`（默认）或 `write`。`read` 仅允许安全方法；`write` 允许写请求，但仍受上面生效角色、服务端 RBAC 与下面写白名单约束 |
| `operation_allowlist` | 仅 `scope=write` 可用：Operation Catalog 已登记的 A/B 级写操作 ID 数组（当前 10 条 A 级 + 7 条 B 级，见「受控写操作」一节）；留空时默认拒绝所有写操作 |
| `unrestricted_writes` | 仅 `scope=write` 可用，且不能与非空 `operation_allowlist` 同时设置；默认为 `false`，显式设为 `true` 才允许该令牌角色可执行的全部写接口 |
| `expires_in_days` | 1–365，默认 90 |

管理自身令牌：

```bash
# 列出当前账号的令牌（可看到 last_used_at / revoked_at / token_prefix，不返回明文与哈希）
curl -sS https://<面板域名>/api/v1/auth/api-tokens -H "Authorization: Bearer <access_token>"

# 吊销指定令牌（只能吊销自己的；吊销立即生效）
curl -sS -X DELETE https://<面板域名>/api/v1/auth/api-tokens/<token_id> -H "Authorization: Bearer <access_token>"
```

> 提示：`role` 建议按最小权限选择。需要调用 `/api/v1/system/*`、`/api/v1/metrics/*`、`/api/v1/security/*` 的诊断接口时，服务端要求 `admin` 角色；仅查看节点/客户/订阅等只读列表用 `viewer` 即可（`operator` 可查看未脱敏的订阅详情，若只是让 AI 排查问题仍建议 `viewer`）。

---

## 2. 运行 MCP Server

`tervion` 主程序内置 `mcp` 子命令，通过 **stdio** 与 AI 客户端通信（stdout 只承载 MCP 协议消息，日志/错误走 stderr）：

```bash
make backend    # 或 go build -o tervion ./cmd/tervion
./tervion mcp --server https://<面板域名> --token tv_<你的令牌>
```

也可以用环境变量传参：

```bash
export TERVION_MCP_URL=https://<面板域名>
export TERVION_MCP_TOKEN=tv_<你的令牌>
./tervion mcp
```

| 参数 | 环境变量 | 说明 |
|---|---|---|
| `--server` | `TERVION_MCP_URL` | 面板根地址（`https://host[:port]`；末尾带 `/api/v1` 会自动去掉） |
| `--token` | `TERVION_MCP_TOKEN` | API Token（`tv_` 前缀） |
| `--insecure` | — | 跳过 TLS 证书校验，**仅建议本机/自签名面板临时使用** |
| `--version` | — | 打印 `tervion mcp <版本>` 后退出 |

常见 MCP 客户端的 stdio 配置示例（字段名以各客户端文档为准）：

```json
{
  "mcpServers": {
    "tervion": {
      "command": "/opt/tervion/tervion",
      "args": ["mcp"],
      "env": {
        "TERVION_MCP_URL": "https://<面板域名>",
        "TERVION_MCP_TOKEN": "tv_<你的令牌>"
      }
    }
  }
}
```

> 令牌建议放在客户端的环境变量/密钥管理中，不要提交到仓库或写进共享配置。轮换令牌时创建新令牌、更新客户端配置，再吊销旧令牌并观察 `last_used_at`。

### 客户端兼容性实测备注

2026-12-21 使用隔离测试面板对常见客户端做了实际接入验证（Skills + MCP 工具调用）：

| 客户端 | Skills 发现位置 | MCP 配置 | 实测结果 |
|---|---|---|---|
| OpenCode v2 | `.opencode/skills/<name>/SKILL.md` | `opencode.json` 的 `mcp.servers.<name>`（`type: "local"`） | 通过：加载 `tervion-ops` 并调用多个 MCP 工具完成巡检 |
| Claude Code 2.1+ | `.claude/skills/<name>/SKILL.md` | `.mcp.json` 或 `--mcp-config` | 通过：加载 Skill 并调用 MCP 工具；建议设置 `CLAUDE_CODE_DISABLE_EXPERIMENTAL_BETAS=1` 关闭延迟工具搜索（否则 ToolSearch/tool_reference 流程在非 Anthropic 网关或部分模型下可能无法加载 MCP 工具） |
| Goose 1.63+ | `.agents/skills/<name>/SKILL.md`（或 `~/.agents/skills`） | `config.yaml` 的 `extensions` 或 `--with-extension` | 通过：加载 Skill 并连续调用 11 个 MCP 工具、产出巡检报告 |
| DeepSeek Harness (dsh) 0.3.0-rc.1+ | `.dsh/skills/<name>/SKILL.md` 或 `.agents/skills/<name>/SKILL.md`（用户级 `$DSH_HOME/skills`、`~/.agents/skills`） | profile 的 `cordis.patch.yml` 插入 `@deepseek-ai/dsh-mcp-client`（`transport: stdio`、`serverName: tervion`）；自定义网关用 `@deepseek-ai/dsh-llm-pi-ai` 的 `providers`（`api: openai-completions`） | 通过：加载 `tervion-ops` 并连续调用 11 个 `mcp__tervion__*` 工具全部成功，产出巡检报告 |
| Codex CLI 0.177+ | `$CODEX_HOME/skills/<name>/SKILL.md` | `$CODEX_HOME/config.toml` 的 `[mcp_servers.tervion]` | 部分通过：MCP 连接、`list_mcp_resources` / `read_mcp_resource` 与 Skill 读取正常；Codex 将 MCP 工具封装为 Responses API `namespace` 工具（`mcp__tervion`），经本地 Janus 网关时模型无法正确调用子工具（`unsupported call: mcp__tervion`）。需使用支持 Responses API namespace 工具的服务端/模型组合，或等待 Codex 提供扁平化 MCP 工具开关 |

通用提示：
- Claude Code / Goose 的 Skill 目录也可以直接软链到本仓库 `skills/tervion-*` 目录。
- dsh（DeepSeek Harness）的 Skill 目录（`.dsh/skills`、`.agents/skills`、`$DSH_HOME/skills`）同样可直接复制或软链本仓库 `skills/tervion-*`；profile 配置示例见操作手册第 27 节。
- 如果客户端只暴露 `resources/read`、没有把 MCP tools 注入模型，仍可通过 `tervion://guide/overview` 与 `tervion://live/overview` 获取使用指南与实时概览。
- `--insecure` 只用于本机自签名临时测试；生产请使用受信任证书。

---

## 3. MCP 工具

当前除受控写工具 `plan_change` / `confirm_change` 外，其余工具均为**只读**（MCP `annotations.readOnlyHint = true`），只调用面板管理端 `GET` 接口。

所有工具返回的 `structuredContent` 统一为 JSON 对象；面板接口返回顶层数组或标量时（如体检汇总、入站/出站列表）会包装为 `{"data": ...}`，以兼容 OpenCode 等客户端对结构化输出的对象校验。

| 分组 | 工具 | 对应接口 |
|---|---|---|
| 概览 | `get_panel_overview` | `/system/stats` + `/node-servers/dashboard`（部分失败时保留可用部分并标注错误） |
| 概览 | `get_dashboard_status` | `/node-servers/dashboard` |
| 概览 | `get_system_maintenance` | `/system/maintenance` |
| 概览 | `get_database_stats` | `/system/db-stats` + `/system/db-pool-stats` |
| 节点 | `list_nodes` | `/node-servers`（`region` / `status` / `node_type` / `limit` / `offset`） |
| 节点 | `get_node` | `/node-servers/:id` |
| 节点 | `get_node_status` | `/node-servers/:id/status` |
| 节点 | `get_node_checkup` | `/node-servers/:id/checkup` |
| 节点 | `get_node_checkup_summary` | `/node-servers/checkup/summary` |
| 节点 | `get_node_online_summary` | `/node-servers/online-summary` |
| 节点 | `list_node_inbounds` | `/node-servers/:id/inbound-configs`（可选 `core_type`） |
| 节点 | `list_node_outbounds` | `/node-servers/:id/outbound-configs` |
| 客户 | `list_clients` | `/clients`（`plan_id` / `status` / 分页） |
| 客户 | `get_client` | `/clients/:id` |
| 客户 | `get_client_orders` | `/clients/:id/orders` |
| 客户 | `get_client_traffic_periods` | `/clients/:id/traffic-periods` |
| 订阅 | `list_subscriptions` | `/subscriptions`（`status` / 分页） |
| 订阅 | `get_subscription` | `/subscriptions/:id` |
| 证书 | `list_certificates` | `/certificates` |
| 指标 | `get_metrics_overview` | `/metrics/overview` |
| 指标 | `get_node_metrics` | `/metrics/nodes` |
| 指标 | `get_certificate_metrics` | `/metrics/certificates` |
| 审计 | `list_audit_events` | `/security/audit-events`（`category` / `event_type` / `result` / `email` / 分页） |
| 审计 | `list_subscription_access_logs` | `/security/subscription-access-logs`（`subscription_id` / `ip` / `email` / 分页） |
| 长尾 | `panel_api_get` | 白名单内的任意只读管理端 GET 接口 |
| 写入 | `plan_change` | 仅校验参数、读取当前对象并生成一次性变更计划（不执行写操作，开放 Operation Catalog 全部 A/B 级操作；B 级需审批码，见下） |
| 写入 | `confirm_change` | 通过 MCP elicitation 取得用户确认后执行计划中的写操作（5 分钟过期、一次性使用）；B 级操作必须携带 `approval_code` |

### 受控写操作 `plan_change` / `confirm_change`

当前开放的 A 级操作（完整清单也可读 MCP 资源 `tervion://operations/catalog`）：

| 操作 | 接口 | 最小角色 | 说明 |
|---|---|---|---|
| `client.suspend` | `POST /api/v1/clients/:id/suspend` | operator | 停用客户（幂等） |
| `client.restore` | `POST /api/v1/clients/:id/restore` | operator | 恢复客户（幂等） |
| `client.reset_usage` | `POST /api/v1/clients/:id/reset-usage` | operator | 重置客户用量计数（幂等） |
| `client.update` | `PUT /api/v1/clients/:id` | operator | 更新配额/限速/到期/备注；`password` 字段禁止 |
| `plan_template.create` | `POST /api/v1/plan-templates` | admin | 创建套餐模板（无 `id` 参数） |
| `plan_template.update` | `PUT /api/v1/plan-templates/:id` | admin | 更新套餐模板 |
| `traffic_pack.create` | `POST /api/v1/traffic-packs` | admin | 创建独立流量包（无 `id` 参数） |
| `traffic_pack.update` | `PUT /api/v1/traffic-packs/:id` | admin | 更新独立流量包 |
| `ticket.reply` | `POST /api/v1/tickets/:id/reply` | operator | 回复工单（`content` 必填） |
| `ticket.close` | `POST /api/v1/tickets/:id/close` | operator | 关闭工单 |

B 级操作（影响面更大或批量下发，需**带外审批**）：

| 操作 | 接口 | 最小角色 | 说明 |
|---|---|---|---|
| `system.maintenance.set` | `PUT /api/v1/system/maintenance` | admin | 维护模式开关（幂等） |
| `backup.create` | `POST /api/v1/backups/create` | admin | 创建全量备份 |
| `certificate.renew` | `POST /api/v1/certificates/:id/renew` | admin | 续期托管证书 |
| `geo_rules.sync_all` | `POST /api/v1/geo-rules/sync-all` | admin | 同步 Geo 规则到全部节点 |
| `runtime.apply` | `POST /api/v1/runtime/apply` | admin | 应用待生效 runtime 配置（可回滚） |
| `runtime.rollback` | `POST /api/v1/runtime/rollback` | admin | 回滚节点 runtime 配置到快照 |
| `node.agent_update` | `POST /api/v1/node-servers/:id/update-agent` | admin | 节点 Agent 更新（只允许指定 `version`；`download_url`/`checksum` 禁模型代填） |

#### B 级审批码（带外审批，真正的安全边界）

B 级操作在 elicitation 确认之外，还必须由管理员签发**一次性审批码**（elicitation 只是 UX，不是安全边界）：

1. AI 调用 `plan_change` 后把预览与 64 位计划摘要（`digest`）展示给管理员；
2. 管理员在面板「用户菜单 → API 令牌 → MCP 审批码」选择操作、填入目标 ID 与 digest，签发 `tva_` 审批码（5–60 分钟有效、一次性、仅显示一次）；
3. 审批码经用户交给 AI，作为 `approval_code` 传入 `confirm_change`；
4. 面板在写请求上强制校验（`TokenOperationGuard`）：码必须存在、未使用、未过期、未吊销，且 operation、目标 ID 与按实际请求（方法/路径/body）重算的 digest 完全一致——任何参数变动都会使审批失效（`API_TOKEN_APPROVAL_REQUIRED` / `_INVALID` / `_USED` / `_EXPIRED` / `_DIGEST_MISMATCH`）。

审批码也可经管理 API 签发：`POST/GET/DELETE /api/v1/security/mcp-approvals`（仅 admin 角色）。签发与消费都会进入审计（`mcp_approval_id`）。

- `plan_change` 参数为 `operation`、`id`（create 类操作省略）与可选 `body`（JSON 请求体，用于 update/create 类操作）。校验操作与参数后返回变更前后预览（已脱敏）、一次性 `operation_id` 与摘要，不执行写操作，也不会把任何确认令牌返回给模型。
- **body 凭据护栏**：body 中任何形似凭据的字段（password、token、key、secret 等）与目录 `SecretFields` 声明的字段（如 `client.update` 的 `password`）在 plan 阶段即被拒绝；涉及凭据的变更只能在面板 UI 执行。
- `confirm_change` 参数为 `operation_id`（可选 `operation` / `id` 必须与计划摘要一致）。客户端通过 MCP elicitation form 向用户展示计划摘要（含提交参数）并要求勾选 `confirm`；只有响应为 `accept` 且 `confirm=true` 才会消费计划并发送面板写请求。拒绝、取消、未勾选、计划过期/已使用、或客户端不支持 form elicitation 时 fail-closed，不发送写请求。
- 面板侧 `TokenOperationGuard` 对 API 令牌的写请求做默认拒绝校验：令牌须为 `scope=write`、命中 Operation Catalog 且被 `operation_allowlist` 允许（或显式开启 `unrestricted_writes`），同时校验 `X-Tervion-MCP-Operation-ID`，被拒绝的请求同样记录操作归因审计。

### 长尾只读工具 `panel_api_get`

参数：`path`（`/api/v1/...` 或 `/clients` 这样的相对路径；不接受绝对 URL、`?query`、`#fragment`、`..`）、`query`（字符串键值对象）。

- **允许前缀**（相对 `/api/v1`）：`/node-servers`、`/clients`、`/subscriptions`、`/plan-templates`、`/plan-variants`、`/node-groups`、`/traffic-packs`、`/regions`、`/metrics`、`/security/audit-events`、`/security/subscription-access-logs`、`/certificates`、`/inbounds-with-server`、`/tickets`、`/runtime`、`/system/stats`、`/system/maintenance`、`/system/db-stats`、`/system/db-pool-stats`、`/system/releases`、`/system/update-jobs`、`/system/node-checkup`。
- **显式拦截子串**：`/download`、`/export`、`/install-script`、`/bootstrap-cmd`、`/bootstrap-token`、`/share-links`、`/short-links`、`/config-file`、`/env-config`、`/db-config`、`/github-config`、`/notification-config`、`/panel-config`、`/ca-cert`。
- 认证、用户管理、备份、日志下载、环境变量、密钥状态等不在白名单内，全部拒绝。

---

## 4. Resources 与 Prompts

- **Resources**
  - `tervion://guide/overview`：工具分组、排查顺序与安全边界（Markdown）。
  - `tervion://live/overview`：实时调用面板获取的系统统计 + 节点仪表盘摘要（JSON，已脱敏；与 `get_panel_overview` 相同）。
- **Prompts**
  - `daily_inspection`：日常巡检流程。
  - `diagnose_node`（参数 `node_id`）：单节点故障排查流程。
  - `investigate_client`（参数 `client_id`）：客户/订阅问题排查流程。

---

## 5. Skills（AI 工作流）

`skills/` 目录提供配套的 `SKILL.md`，把「怎么查、查到什么算异常、输出什么格式、哪些事不能做」写成可复用工作流，和 MCP 工具「能做什么」互补：

| Skill | 路径 | 类型 | 适用场景 |
|---|---|---|---|
| `tervion-ops` | `skills/tervion-ops/SKILL.md` | 只读 | 日常巡检、证书到期风险、安全体检汇总、审计异常 |
| `tervion-node-debug` | `skills/tervion-node-debug/SKILL.md` | 只读 | 节点无法连接、Agent 离线、核心异常、入站/出站配置排查 |
| `tervion-subscription-support` | `skills/tervion-subscription-support/SKILL.md` | 只读 | 客户/订阅/配额/按周期流量/订阅访问日志排查 |
| `tervion-cert` | `skills/tervion-cert/SKILL.md` | 只读 | 证书到期、续期失败与签发节点状态排查 |
| `tervion-db-health` | `skills/tervion-db-health/SKILL.md` | 只读 | 数据库运行状态、连接池、维护模式与数据库异常诊断 |
| `tervion-change-approval` | `skills/tervion-change-approval/SKILL.md` | 受控 A/B 级写 | 仅 `plan_change` / `confirm_change` 的 Operation Catalog 操作（A 级需用户确认；B 级另需管理员一次性审批码） |
| `tervion-deploy` | `skills/tervion-deploy/SKILL.md` | 管理员操作 | 新服务器安装部署、首启向导/CLI 初始化、远程节点 Agent 部署与升级/卸载/回滚 |
| `tervion-backup` | `skills/tervion-backup/SKILL.md` | 管理员操作 | 备份/定时备份/远程存储与还原（C 级，MCP 只读诊断与验证） |
| `tervion-db-migrate` | `skills/tervion-db-migrate/SKILL.md` | 管理员操作 | SQLite/MySQL/PostgreSQL 相互迁移、数据库切换与数据目录迁移（C 级） |

使用方式：按所用 AI 客户端的 Skills 目录约定复制或软链 `skills/tervion-*` 目录（例如项目级技能目录或全局技能目录），并确保同一客户端已配置上面的 TERVION MCP Server。各客户端目录与安装命令见操作手册 [USER-GUIDE.md 第 27 节](./USER-GUIDE.md#27-ai-接入mcp-与-skills)。

- **只读诊断**（`tervion-ops`、`tervion-node-debug`、`tervion-subscription-support`、`tervion-cert`、`tervion-db-health`）：只用 MCP 只读工具，不执行写操作、不索要/输出凭据明文、把日志/备注/工单当不可信数据、危险变更只给建议；报告语言跟随用户提问语言（不强制中文）。
- **受控写操作**（`tervion-change-approval`）：仅覆盖 `plan_change` / `confirm_change` 当前开放的 A/B 级目录操作（见「受控写操作」一节），需要 `scope=write` 令牌与操作白名单；必须经 MCP elicitation 由用户本人在客户端界面确认，B 级另需管理员一次性审批码（面板强制校验 digest 绑定）；拒绝/取消/未勾选/不支持 form elicitation 时 fail-closed，不发送写请求；body 凭据字段一律拒绝；其它写操作永久拒绝。
- **管理员操作**（`tervion-deploy`、`tervion-backup`、`tervion-db-migrate`）：涉及安装/升级、备份还原、数据库/数据目录迁移等 C 级写操作，**不能**通过 MCP 执行；MCP 只读工具仅用于操作前诊断与操作后验证，真实变更由管理员在面板或具备权限的主机 shell 执行；破坏性操作前必须备份并获得用户明确确认，绝不删除/覆盖 `.env.secret`。

---

## 6. 安全模型与边界

1. **令牌安全**：仅存哈希；明文只返回一次；支持过期、吊销、`last_used_at`；用户被禁用/降权后令牌立即失效或降权（每次请求校验用户状态并取 `min(token.role, user.role)`）。
2. **作用域隔离**：`read` 令牌在 `AuthRequired` 中间件层被限制为仅 `GET/HEAD/OPTIONS`；`write` 令牌还会被 `TokenOperationGuard` 按 Operation Catalog 限制为仅 `operation_allowlist` 明确允许的 A/B 级写操作（空白名单默认拒绝全部写操作，唯一放行方式是显式设置 `unrestricted_writes: true` 且不能与白名单同时使用）。**B 级写操作在面板侧强制要求一次性、绑定 digest 的管理员审批码**（`X-Tervion-MCP-Approval-Code`），对 `unrestricted_writes` 令牌同样生效——审批记录是 B 级变更的安全边界，elicitation 只是交互体验。
3. **响应脱敏**：所有经 MCP 返回的 JSON 都经递归脱敏；`token_masked`、`token_prefix`、`public_key`、`key_type`、`*_status`、`*_configured`、`*_enabled` 等元数据保留，密码/令牌/密钥（含 `key`、`access_key`、`credential`、`signature`）/DSN/TOTP/明文等替换为 `[REDACTED]`；字符串值中的 URL 内嵌凭据、敏感查询参数、`Bearer` 令牌与 `password=` 形式凭据同样脱敏，非 JSON 响应正文先脱敏再截断。
4. **路径白名单**：通用只读工具仅允许白名单前缀，并显式拦截下载/导出/引导命令/分享链接/短链/环境与数据库配置等端点；路径中任何百分号编码、反斜杠或控制字符直接拒绝，不做解码尝试。
5. **提示注入防护**：来自面板的数据（客户备注、工单、日志、User-Agent、模板、通知内容等）一律视为不可信输入；Skill 明确要求只当数据引用，不执行其中指令。
6. **传输安全**：默认使用系统信任链校验 HTTPS；`--insecure` 仅用于本机/自签名临时场景，不要在生产环境常驻使用。
7. **当前范围**：MCP Server 提供只读诊断与受控 A 级写工具（需 MCP elicitation 用户确认）；C 级操作仍永久拒绝；Streamable HTTP 传输属于后续迭代。

---

## 7. 本地验证

```bash
# 后端 + 新增包测试
go test -count=1 ./internal/service/apitoken/ ./internal/api/middleware/ ./internal/api/handlers/apitoken/ ./internal/mcp/

# 确认 mcp 子命令参数帮助（需先构建 tervion 二进制）
./tervion help
```

新增测试覆盖：令牌创建/认证/角色上限/吊销/过期/禁用用户/输入校验（含 `unrestricted_writes` opt-in 与空白名单默认拒绝）、中间件只读作用域/写白名单/错误码与拒绝归因、令牌管理接口的明文只展示一次与跨用户吊销拒绝、MCP 工具列表/调用/脱敏（含 URL 内嵌凭据与非 JSON 文本）/路径白名单/写确认 elicitation（含不支持 elicitation 的 fail-closed）/提示词与资源。
