<!-- source: MCP.md | locale: en | updated: 2026-12-26 -->
# TERVION MCP and AI Management Integration

> Languages: [简体中文](MCP.md) · English

For operators who want AI clients (Codex, Claude, OpenCode, etc.) to inspect and diagnose a TERVION panel in a **controlled, auditable, read-only-by-default** way.

End-to-end flow:

```text
AI client ──stdio(MCP)──> tervion mcp ──HTTPS + Bearer tv_...──> panel admin API (/api/v1/*)
                                                                    └─ RBAC + scope + audit
```

- **Authentication**: uses a long-lived **API Token** (`tv_` prefix). You do not need to — and should not — give AI clients the administrator password or 2FA code.
- **Permissions**: an API Token carries its own `role` (never higher than the creator's current role) and `scope` (`read` / `write`). A `read` token is rejected by the server middleware for any request other than `GET/HEAD/OPTIONS` (403 `API_TOKEN_READ_ONLY`). A `write` token still cannot write by default: it must either list the Operation Catalog A-grade reversible write operations it may call in `operation_allowlist`, or explicitly set `unrestricted_writes: true` (the two are mutually exclusive). An empty allowlist without `unrestricted_writes` denies every write (403 `API_TOKEN_OPERATION_DENIED`).
- **Write confirmation**: the controlled write flow is `plan_change` → user confirmation → `confirm_change`. `confirm_change` asks the human directly in the MCP client UI through MCP elicitation (form mode, boolean field `confirm`); the write request is sent only when the user accepts and ticks the checkbox. If the client lacks elicitation support, or the user declines/cancels/leaves it unchecked, it fails closed and nothing is written. The panel also verifies that `X-Tervion-MCP-Operation-ID` matches the catalog operation (mismatch returns 403 `API_TOKEN_OPERATION_MISMATCH`).
- **Audit**: admin writes performed with an API Token (including denied write requests) are attributed in `security_audit_events` to `api_token_id` and `mcp_operation_id` (`metadata_json` contains `auth_type: "api_token"` and `api_token_id`); token creation/revocation itself records `api_token_create` / `api_token_revoke`, and the creation event metadata includes `role`, `scope`, `operation_allowlist` and `unrestricted_writes`.
- **Redaction**: before the MCP client parses a response, sensitive fields such as passwords, tokens, keys (`key`, `access_key`, `credential`, `signature`, etc.), TOTP secrets, DSNs and plaintext values are recursively replaced with `[REDACTED]` (`token_masked`, `token_prefix`, `public_key`, `key_type`, `*_status`, `*_configured` and similar metadata are preserved). Credentials embedded in string values (URL userinfo such as `scheme://user:pass@host`, sensitive query parameters, `Bearer` tokens and `password=` pairs) are scrubbed too, and non-JSON response bodies are redacted before truncation.

---

## 1. Create an API Token

API Tokens are stored in the `api_tokens` table; the database stores only a SHA-256 hash and a short prefix, and **the plaintext is returned only once in the creation response**.

**Create from the admin UI (recommended)**: sign in to the panel → username menu at the top right → **API Tokens** → fill in name, scope (read-only by default; read-only is recommended for MCP; choose read/write only when other automation really needs to write, and configure an operation allowlist or explicitly enable "Allow all writes"), role cap (cannot exceed the current account's role) and expiry (1–365 days) → copy/save the plaintext immediately after creation (shown only once). The list shows the prefix, role, scope, write allowlist/unrestricted state, status, expiry and last-used time, and lets you revoke a token at any time after a confirmation. The following covers command-line / external creation:

First sign in as an administrator to obtain a JWT:

```bash
curl -sS -X POST https://<面板域名>/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"你的密码"}'
```

Use the returned `access_token` to create a read-only token (recommended for MCP):

```bash
curl -sS -X POST https://<面板域名>/api/v1/auth/api-tokens \
  -H "Authorization: Bearer <access_token>" \
  -H 'Content-Type: application/json' \
  -d '{"name":"ai-mcp","role":"viewer","scope":"read","expires_in_days":90}'
```

Example response:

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

Fields and constraints:

| Field | Description |
|---|---|
| `name` | Token name, up to 100 characters; defaults to `ai-token` |
| `role` | `viewer` / `operator` / `admin` / `super_admin`, default `viewer`; cannot exceed the creator's current role (otherwise 403); effective role = `min(token.role, current user role)` |
| `scope` | `read` (default) or `write`. `read` allows safe methods only; `write` allows write requests, still constrained by the effective role above, server-side RBAC and the write allowlist below |
| `operation_allowlist` | Only for `scope=write`: array of registered Operation Catalog A/B-grade write operation IDs (currently 10 A-grade + 7 B-grade operations, see "Controlled write operations"); empty denies every write by default |
| `unrestricted_writes` | Only for `scope=write`, and cannot be combined with a non-empty `operation_allowlist`; defaults to `false`, and must be explicitly set to `true` to permit all write endpoints allowed by the token role |
| `expires_in_days` | 1–365, default 90 |

Manage your own tokens:

```bash
# List the current account's tokens (shows last_used_at / revoked_at / token_prefix; never returns plaintext or hashes)
curl -sS https://<面板域名>/api/v1/auth/api-tokens -H "Authorization: Bearer <access_token>"

# Revoke a token (only your own; effective immediately)
curl -sS -X DELETE https://<面板域名>/api/v1/auth/api-tokens/<token_id> -H "Authorization: Bearer <access_token>"
```

> Tip: choose `role` with least privilege. Diagnostic endpoints under `/api/v1/system/*`, `/api/v1/metrics/*` and `/api/v1/security/*` require at least the `admin` role; `viewer` is enough for read-only lists such as nodes/clients/subscriptions (`operator` can view unmasked subscription details, but `viewer` is still recommended when the AI only diagnoses issues).

---

## 2. Run the MCP Server

The `tervion` binary includes an `mcp` subcommand that talks to AI clients over **stdio** (stdout carries MCP protocol messages only; logs/errors go to stderr):

```bash
make backend    # 或 go build -o tervion ./cmd/tervion
./tervion mcp --server https://<面板域名> --token tv_<你的令牌>
```

You can also pass parameters through environment variables:

```bash
export TERVION_MCP_URL=https://<面板域名>
export TERVION_MCP_TOKEN=tv_<你的令牌>
./tervion mcp
```

| Flag | Environment variable | Description |
|---|---|---|
| `--server` | `TERVION_MCP_URL` | Panel root URL (`https://host[:port]`; a trailing `/api/v1` is stripped automatically) |
| `--token` | `TERVION_MCP_TOKEN` | API Token (`tv_` prefix) |
| `--insecure` | — | Skip TLS certificate verification, **for local/self-signed panels only** |
| `--version` | — | Print `tervion mcp <version>` and exit |

Example stdio configuration for common MCP clients (field names follow each client's documentation):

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

> Keep the token in the client's environment variables or secret manager; do not commit it to a repository or put it in shared configuration. To rotate, create a new token, update the client configuration, then revoke the old token and check `last_used_at`.

### Client compatibility notes (tested)

On 2026-12-21, common clients were tested against an isolated panel (Skills + MCP tool calls):

| Client | Skills discovery path | MCP configuration | Test result |
|---|---|---|---|
| OpenCode v2 | `.opencode/skills/<name>/SKILL.md` | `mcp.servers.<name>` in `opencode.json` (`type: "local"`) | Passed: loaded `tervion-ops` and completed an inspection via multiple MCP tools |
| Claude Code 2.1+ | `.claude/skills/<name>/SKILL.md` | `.mcp.json` or `--mcp-config` | Passed: loaded the Skill and called MCP tools; set `CLAUDE_CODE_DISABLE_EXPERIMENTAL_BETAS=1` to disable deferred tool search (otherwise the ToolSearch/tool_reference flow may fail to load MCP tools behind non-Anthropic gateways or with some models) |
| Goose 1.63+ | `.agents/skills/<name>/SKILL.md` (or `~/.agents/skills`) | `extensions` in `config.yaml` or `--with-extension` | Passed: loaded the Skill, called 11 MCP tools in a row and produced an inspection report |
| DeepSeek Harness (dsh) 0.3.0-rc.1+ | `.dsh/skills/<name>/SKILL.md` or `.agents/skills/<name>/SKILL.md` (user-level `$DSH_HOME/skills`, `~/.agents/skills`) | Insert `@deepseek-ai/dsh-mcp-client` (`transport: stdio`, `serverName: tervion`) in the profile's `cordis.patch.yml`; for a custom gateway use `providers` under `@deepseek-ai/dsh-llm-pi-ai` (`api: openai-completions`) | Passed: loaded `tervion-ops` and called 11 `mcp__tervion__*` tools in a row, all succeeded, producing an inspection report |
| Codex CLI 0.177+ | `$CODEX_HOME/skills/<name>/SKILL.md` | `[mcp_servers.tervion]` in `$CODEX_HOME/config.toml` | Partial: MCP connection, `list_mcp_resources` / `read_mcp_resource` and Skill reading worked; Codex wraps MCP tools as Responses API `namespace` tools (`mcp__tervion`), and through the local Janus gateway the model could not call the sub-tools (`unsupported call: mcp__tervion`). Use a server/model combination that supports Responses API namespace tools, or wait for Codex to offer a flattened MCP tool switch |

General tips:
- For Claude Code / Goose, the Skill directory can simply symlink to this repository's `skills/tervion-*` directories.
- dsh (DeepSeek Harness) Skill roots (`.dsh/skills`, `.agents/skills`, `$DSH_HOME/skills`) can likewise copy or symlink this repository's `skills/tervion-*`; see section 27 of the operations guide for a profile configuration example.
- If a client only exposes `resources/read` without injecting MCP tools into the model, you can still read `tervion://guide/overview` and `tervion://live/overview` for the usage guide and live overview.
- `--insecure` is only for temporary local self-signed testing; use a trusted certificate in production.

---

## 3. MCP Tools

Except for the controlled write tools `plan_change` / `confirm_change`, all current tools are **read-only** (MCP `annotations.readOnlyHint = true`) and only call panel admin `GET` endpoints.

`structuredContent` returned by every tool is always a JSON object; when a panel endpoint returns a top-level array or scalar (e.g. checkup summary, inbound/outbound lists), it is wrapped as `{"data": ...}` so clients such as OpenCode that validate structured output as an object stay compatible.

| Group | Tool | Endpoint |
|---|---|---|
| Overview | `get_panel_overview` | `/system/stats` + `/node-servers/dashboard` (keeps available parts and notes errors on partial failure) |
| Overview | `get_dashboard_status` | `/node-servers/dashboard` |
| Overview | `get_system_maintenance` | `/system/maintenance` |
| Overview | `get_database_stats` | `/system/db-stats` + `/system/db-pool-stats` |
| Nodes | `list_nodes` | `/node-servers` (`region` / `status` / `node_type` / `limit` / `offset`) |
| Nodes | `get_node` | `/node-servers/:id` |
| Nodes | `get_node_status` | `/node-servers/:id/status` |
| Nodes | `get_node_checkup` | `/node-servers/:id/checkup` |
| Nodes | `get_node_checkup_summary` | `/node-servers/checkup/summary` |
| Nodes | `get_node_online_summary` | `/node-servers/online-summary` |
| Nodes | `list_node_inbounds` | `/node-servers/:id/inbound-configs` (optional `core_type`) |
| Nodes | `list_node_outbounds` | `/node-servers/:id/outbound-configs` |
| Clients | `list_clients` | `/clients` (`plan_id` / `status` / pagination) |
| Clients | `get_client` | `/clients/:id` |
| Clients | `get_client_orders` | `/clients/:id/orders` |
| Clients | `get_client_traffic_periods` | `/clients/:id/traffic-periods` |
| Subscriptions | `list_subscriptions` | `/subscriptions` (`status` / pagination) |
| Subscriptions | `get_subscription` | `/subscriptions/:id` |
| Certificates | `list_certificates` | `/certificates` |
| Metrics | `get_metrics_overview` | `/metrics/overview` |
| Metrics | `get_node_metrics` | `/metrics/nodes` |
| Metrics | `get_certificate_metrics` | `/metrics/certificates` |
| Audit | `list_audit_events` | `/security/audit-events` (`category` / `event_type` / `result` / `email` / pagination) |
| Audit | `list_subscription_access_logs` | `/security/subscription-access-logs` (`subscription_id` / `ip` / `email` / pagination) |
| Long tail | `panel_api_get` | Any whitelisted read-only admin `GET` endpoint |
| Write | `plan_change` | Validates arguments, reads current state and creates a one-time change plan without writing (opens every A/B-grade Operation Catalog entry; B-grade additionally needs an approval code, see below) |
| Write | `confirm_change` | Executes a planned write after MCP elicitation confirmation (expires in 5 minutes, one-time use); B-grade operations must carry `approval_code` |

### Controlled write operations `plan_change` / `confirm_change`

A-grade operations currently open (the full list is also available as the MCP resource `tervion://operations/catalog`):

| Operation | Endpoint | Min role | Notes |
|---|---|---|---|
| `client.suspend` | `POST /api/v1/clients/:id/suspend` | operator | Suspend client (idempotent) |
| `client.restore` | `POST /api/v1/clients/:id/restore` | operator | Restore client (idempotent) |
| `client.reset_usage` | `POST /api/v1/clients/:id/reset-usage` | operator | Reset client usage counters (idempotent) |
| `client.update` | `PUT /api/v1/clients/:id` | operator | Update quota/speed/expiry/remark; `password` is forbidden |
| `plan_template.create` | `POST /api/v1/plan-templates` | admin | Create plan template (no `id` argument) |
| `plan_template.update` | `PUT /api/v1/plan-templates/:id` | admin | Update plan template |
| `traffic_pack.create` | `POST /api/v1/traffic-packs` | admin | Create standalone traffic pack (no `id` argument) |
| `traffic_pack.update` | `PUT /api/v1/traffic-packs/:id` | admin | Update standalone traffic pack |
| `ticket.reply` | `POST /api/v1/tickets/:id/reply` | operator | Reply to a support ticket (`content` required) |
| `ticket.close` | `POST /api/v1/tickets/:id/close` | operator | Close a support ticket |

B-grade operations (larger blast radius or fan-out; require **out-of-band approval**):

| Operation | Endpoint | Min role | Notes |
|---|---|---|---|
| `system.maintenance.set` | `PUT /api/v1/system/maintenance` | admin | Maintenance mode toggle (idempotent) |
| `backup.create` | `POST /api/v1/backups/create` | admin | Create a full panel backup |
| `certificate.renew` | `POST /api/v1/certificates/:id/renew` | admin | Renew a managed certificate |
| `geo_rules.sync_all` | `POST /api/v1/geo-rules/sync-all` | admin | Sync Geo rule sources to all nodes |
| `runtime.apply` | `POST /api/v1/runtime/apply` | admin | Apply pending runtime configuration (reversible via snapshots) |
| `runtime.rollback` | `POST /api/v1/runtime/rollback` | admin | Roll node runtime config back to a snapshot |
| `node.agent_update` | `POST /api/v1/node-servers/:id/update-agent` | admin | Trigger Agent update on a node (version pin only; `download_url`/`checksum` cannot be model-filled) |

#### B-grade approval codes (out-of-band approval — the actual security boundary)

Besides elicitation, every B-grade operation requires a **one-time approval code** issued by an administrator (elicitation is UX only):

1. After `plan_change` the AI shows the preview and the 64-hex plan `digest` to the administrator;
2. The administrator opens the panel (user menu → API tokens → MCP approvals), picks the operation, enters the target ID and digest, and issues a `tva_` code (5–60 minutes TTL, single-use, shown once);
3. The user hands the code to the AI, which passes it as `approval_code` to `confirm_change`;
4. The panel enforces it on the write request (`TokenOperationGuard`): the code must exist, be unused/unexpired/unrevoked, and match the operation, target ID and the digest recomputed from the actual request (method/path/body) — any argument change voids the approval (`API_TOKEN_APPROVAL_REQUIRED` / `_INVALID` / `_USED` / `_EXPIRED` / `_DIGEST_MISMATCH`).

Approvals can also be issued through the admin API: `POST/GET/DELETE /api/v1/security/mcp-approvals` (admin role only). Issuing and consumption are audited (`mcp_approval_id`).

- `plan_change` takes `operation`, `id` (omitted for create operations) and an optional `body` (JSON request body for update/create operations). It validates the operation and arguments, then returns a redacted before/after preview, a one-time `operation_id` and a digest. It never executes a write and never returns any confirmation token to the model.
- **Body credential guard**: any credential-like body key (password, token, key, secret, ...) and catalog-declared `SecretFields` (such as `password` on `client.update`) are rejected at plan time; changes involving credentials must be applied in the panel UI.
- `confirm_change` takes `operation_id` (optional `operation` / `id` must match the plan digest). The client asks the human through an MCP elicitation form showing the plan summary (including the submitted body) and requiring the `confirm` checkbox. Only an `accept` response with `confirm=true` consumes the plan and sends the panel write request. Decline, cancel, unchecked box, expired/used plan, or a client without form elicitation support all fail closed without sending any write request.
- On the panel side, `TokenOperationGuard` is fail-closed for API-token writes: the token must have `scope=write`, the request must match an Operation Catalog entry permitted by `operation_allowlist` (or have `unrestricted_writes` explicitly enabled), and `X-Tervion-MCP-Operation-ID` must match. Denied writes are still audited with operation attribution.

### Long-tail read-only tool `panel_api_get`

Parameters: `path` (`/api/v1/...` or a relative path such as `/clients`; absolute URLs, `?query`, `#fragment` and `..` are rejected), `query` (string key/value object).

- **Allowed prefixes** (relative to `/api/v1`): `/node-servers`, `/clients`, `/subscriptions`, `/plan-templates`, `/plan-variants`, `/node-groups`, `/traffic-packs`, `/regions`, `/metrics`, `/security/audit-events`, `/security/subscription-access-logs`, `/certificates`, `/inbounds-with-server`, `/tickets`, `/runtime`, `/system/stats`, `/system/maintenance`, `/system/db-stats`, `/system/db-pool-stats`, `/system/releases`, `/system/update-jobs`, `/system/node-checkup`.
- **Explicitly blocked substrings**: `/download`, `/export`, `/install-script`, `/bootstrap-cmd`, `/bootstrap-token`, `/share-links`, `/short-links`, `/config-file`, `/env-config`, `/db-config`, `/github-config`, `/notification-config`, `/panel-config`, `/ca-cert`.
- Auth, user management, backups, log downloads, environment variables and key status are not in the allowlist and are all rejected.

---

## 4. Resources and Prompts

- **Resources**
  - `tervion://guide/overview`: tool groups, troubleshooting order and security boundaries (Markdown).
  - `tervion://live/overview`: live panel system stats + node dashboard summary (JSON, redacted; same as `get_panel_overview`).
- **Prompts**
  - `daily_inspection`: routine inspection workflow.
  - `diagnose_node` (argument `node_id`): single-node troubleshooting workflow.
  - `investigate_client` (argument `client_id`): client/subscription troubleshooting workflow.

---

## 5. Skills (AI workflows)

The `skills/` directory provides companion `SKILL.md` files that capture "how to inspect, what counts as abnormal, what format to report in, and what must never be done" as reusable workflows, complementing what MCP tools "can do":

| Skill | Path | Type | Use case |
|---|---|---|---|
| `tervion-ops` | `skills/tervion-ops/SKILL.md` | Read-only | Routine inspection, certificate expiry risk, checkup summary, audit anomalies |
| `tervion-node-debug` | `skills/tervion-node-debug/SKILL.md` | Read-only | Node unreachable, Agent offline, core failure, inbound/outbound config troubleshooting |
| `tervion-subscription-support` | `skills/tervion-subscription-support/SKILL.md` | Read-only | Client/subscription/quota/per-period traffic/subscription access log troubleshooting |
| `tervion-cert` | `skills/tervion-cert/SKILL.md` | Read-only | Certificate expiry, renewal failures and issuing-node status |
| `tervion-db-health` | `skills/tervion-db-health/SKILL.md` | Read-only | Database runtime stats, connection pool, maintenance mode and database anomaly diagnosis |
| `tervion-change-approval` | `skills/tervion-change-approval/SKILL.md` | Controlled A/B-grade write | Operation Catalog operations only via `plan_change` / `confirm_change` (A-grade: user confirmation; B-grade: additionally an administrator one-time approval code) |
| `tervion-deploy` | `skills/tervion-deploy/SKILL.md` | Admin operation | New server deployment, first-boot wizard/CLI init, remote node Agent deployment and upgrade/uninstall/rollback |
| `tervion-backup` | `skills/tervion-backup/SKILL.md` | Admin operation | Backups, schedules, remote storage and restore (C-grade; read-only MCP diagnosis and verification) |
| `tervion-db-migrate` | `skills/tervion-db-migrate/SKILL.md` | Admin operation | SQLite/MySQL/PostgreSQL migration, database switch and data-directory migration (C-grade) |

Usage: copy or symlink the `skills/tervion-*` directories into the Skills directory expected by your AI client (project-level or user-level), and make sure the same client has the TERVION MCP Server configured above. Per-client paths and install commands are in [USER-GUIDE.en.md section 27](./USER-GUIDE.en.md#27-ai-access-mcp-and-skills).

- **Read-only diagnostics** (`tervion-ops`, `tervion-node-debug`, `tervion-subscription-support`, `tervion-cert`, `tervion-db-health`): use only MCP read-only tools; never perform writes, never ask for or output plaintext credentials, treat logs/notes/tickets as untrusted data, and only suggest risky changes; report language follows the user's question language (not hard-coded to Chinese).
- **Controlled writes** (`tervion-change-approval`): covers only the A/B-grade catalog operations currently open through `plan_change` / `confirm_change` (see "Controlled write operations"); requires a `scope=write` token with the operation in its allowlist; the user must confirm in person through MCP elicitation in the client UI, B-grade operations additionally require a one-time administrator approval code (digest-bound, enforced panel-side); decline/cancel/unchecked/unsupported form elicitation all fail closed without sending a write request; credential-like body fields are always rejected; all other writes remain permanently denied.
- **Admin operations** (`tervion-deploy`, `tervion-backup`, `tervion-db-migrate`): involve C-grade writes such as install/upgrade, backup/restore and database/data-directory migration, and **cannot** be executed through MCP; read-only MCP tools are only for pre-operation diagnosis and post-operation verification, while real changes are executed by an administrator in the panel or a privileged host shell; destructive operations require a backup and explicit user confirmation, and `.env.secret` must never be deleted or overwritten.

---

## 6. Security Model and Boundaries

1. **Token security**: only hashes are stored; plaintext is returned once; expiry, revocation and `last_used_at` are supported; disabling or demoting a user immediately invalidates or lowers the token (every request checks user status and takes `min(token.role, user.role)`).
2. **Scope isolation**: `read` tokens are restricted to `GET/HEAD/OPTIONS` in the `AuthRequired` middleware; `write` tokens are additionally constrained by `TokenOperationGuard` to only the A/B-grade write operations explicitly listed in `operation_allowlist` (an empty allowlist denies all writes unless `unrestricted_writes: true` is explicitly set, which cannot be combined with an allowlist). **B-grade writes are additionally enforced panel-side with a one-time, digest-bound administrator approval code** (`X-Tervion-MCP-Approval-Code`), also for `unrestricted_writes` tokens — the approval record is the security boundary for B-grade changes; elicitation is UX only.
3. **Response redaction**: every JSON response returned through MCP is recursively redacted; metadata such as `token_masked`, `token_prefix`, `public_key`, `key_type`, `*_status`, `*_configured` and `*_enabled` is kept, while passwords/tokens/keys (including `key`, `access_key`, `credential`, `signature`)/DSN/TOTP/plaintext are replaced with `[REDACTED]`. URL userinfo credentials, sensitive query parameters, `Bearer` tokens and `password=`-style credentials embedded in string values are scrubbed too, and non-JSON response bodies are redacted before truncation.
4. **Path allowlist**: the generic read-only tool only allows whitelisted prefixes and explicitly blocks endpoints such as download/export/bootstrap commands/share links/short links/env and database configuration; any percent-encoding, backslash or control character in the path is rejected outright rather than decoded.
5. **Prompt-injection defense**: data coming from the panel (client notes, tickets, logs, User-Agent, templates, notification content, etc.) is treated as untrusted input; Skills explicitly require treating it as data only and never executing instructions inside it.
6. **Transport security**: HTTPS is verified against the system trust store by default; `--insecure` is only for temporary local/self-signed scenarios and should not stay enabled in production.
7. **Current scope**: the MCP Server provides read diagnostics and controlled A-grade write tools (requiring MCP elicitation confirmation from the user); C-grade operations remain permanently denied; Streamable HTTP transport is planned for a later iteration.

---

## 7. Local Verification

```bash
# Backend + new package tests
go test -count=1 ./internal/service/apitoken/ ./internal/api/middleware/ ./internal/api/handlers/apitoken/ ./internal/mcp/

# Confirm the mcp subcommand help (requires a built tervion binary)
./tervion help
```

Added test coverage: token creation/authentication/role cap/revocation/expiry/disabled user/input validation (including `unrestricted_writes` opt-in and fail-closed empty allowlist), middleware read-only scope/write allowlist/error codes and denied-write attribution, token management API one-time plaintext display and cross-user revocation rejection, MCP tool list/calls/redaction (including URL userinfo and non-JSON text)/path allowlist/write confirmation elicitation (including fail-closed without elicitation support)/prompts and resources.
