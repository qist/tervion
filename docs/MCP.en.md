<!-- source: MCP.md | locale: en | updated: 2026-12-21 -->
# TERVION MCP and AI Management Integration

> Languages: [简体中文](MCP.md) · English

For operators who want AI clients (Codex, Claude, OpenCode, etc.) to inspect and diagnose a TERVION panel in a **controlled, auditable, read-only-by-default** way.

End-to-end flow:

```text
AI client ──stdio(MCP)──> tervion mcp ──HTTPS + Bearer tv_...──> panel admin API (/api/v1/*)
                                                                    └─ RBAC + scope + audit
```

- **Authentication**: uses a long-lived **API Token** (`tv_` prefix). You do not need to — and should not — give AI clients the administrator password or 2FA code.
- **Permissions**: an API Token carries its own `role` (never higher than the creator's current role) and `scope` (`read` / `write`). The MCP Server currently exposes read-only tools only; a `read` token is rejected by the server middleware for any request other than `GET/HEAD/OPTIONS` (403 `API_TOKEN_READ_ONLY`).
- **Audit**: admin write operations performed with an API Token include `auth_type: "api_token"` and `api_token_id` in `metadata_json` of `security_audit_events`; token creation/revocation itself records `api_token_create` / `api_token_revoke`.
- **Redaction**: before the MCP client parses a response, sensitive fields such as passwords, tokens, keys, TOTP secrets, DSNs and plaintext values are recursively replaced with `[REDACTED]` (`token_masked`, `token_prefix`, `*_status` and similar metadata are preserved).

---

## 1. Create an API Token

API Tokens are stored in the `api_tokens` table; the database stores only a SHA-256 hash and a short prefix, and **the plaintext is returned only once in the creation response**.

**Create from the admin UI (recommended)**: sign in to the panel → username menu at the top right → **API Tokens** → fill in name, scope (read-only by default; read-only is recommended for MCP), role cap (cannot exceed the current account's role) and expiry (1–365 days) → copy/save the plaintext immediately after creation (shown only once). The list shows the prefix, role, scope, status, expiry and last-used time, and lets you revoke a token at any time after a confirmation. The following covers command-line / external creation:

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
| `scope` | `read` (default) or `write`. `read` allows safe methods only; `write` allows write requests, still constrained by the effective role above and server-side RBAC |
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

All current tools are **read-only** (MCP `annotations.readOnlyHint = true`) and only call panel admin `GET` endpoints.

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

### Long-tail read-only tool `panel_api_get`

Parameters: `path` (`/api/v1/...` or a relative path such as `/clients`; absolute URLs, `?query`, `#fragment` and `..` are rejected), `query` (string key/value object).

- **Allowed prefixes** (relative to `/api/v1`): `/node-servers`, `/clients`, `/subscriptions`, `/plan-templates`, `/plan-variants`, `/node-groups`, `/traffic-packs`, `/regions`, `/metrics`, `/security/audit-events`, `/security/subscription-access-logs`, `/certificates`, `/inbounds-with-server`, `/system/stats`, `/system/maintenance`, `/system/db-stats`, `/system/db-pool-stats`, `/system/releases`, `/system/update-jobs`, `/system/node-checkup`.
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

| Skill | Path | Use case |
|---|---|---|
| `tervion-ops` | `skills/tervion-ops/SKILL.md` | Routine inspection, certificate expiry risk, checkup summary, audit anomalies |
| `tervion-node-debug` | `skills/tervion-node-debug/SKILL.md` | Node unreachable, Agent offline, core failure, inbound/outbound config troubleshooting |
| `tervion-subscription-support` | `skills/tervion-subscription-support/SKILL.md` | Client/subscription/quota/per-period traffic/subscription access log troubleshooting |
| `tervion-cert` | `skills/tervion-cert/SKILL.md` | Certificate expiry, renewal failures and issuing-node status |
| `tervion-deploy` | `skills/tervion-deploy/SKILL.md` | New server deployment, first-boot wizard/CLI init, remote node Agent deployment and upgrade/uninstall/rollback |

Usage: copy or symlink the `skills/tervion-*` directories into the Skills directory expected by your AI client (project-level or user-level), and make sure the same client has the TERVION MCP Server configured above. Per-client paths and install commands are in [USER-GUIDE.en.md section 27](./USER-GUIDE.en.md#27-ai-access-mcp-and-skills). Skills enforce these rules: read-only, never perform writes, never ask for or output plaintext credentials, treat logs/notes/tickets as untrusted data, and only suggest risky changes; report language follows the user's question language (not hard-coded to Chinese).

> Exception: `tervion-deploy` needs a root/sudo shell on the target host to run install and change commands (read-only MCP tools are only for post-deployment verification), and requires a backup and explicit user confirmation before destructive operations. Never delete or overwrite `.env.secret`.

---

## 6. Security Model and Boundaries

1. **Token security**: only hashes are stored; plaintext is returned once; expiry, revocation and `last_used_at` are supported; disabling or demoting a user immediately invalidates or lowers the token (every request checks user status and takes `min(token.role, user.role)`).
2. **Scope isolation**: `read` tokens are restricted to `GET/HEAD/OPTIONS` in the `AuthRequired` middleware; even if write tools are added later, issue `write` tokens only for automation that truly needs to write.
3. **Response redaction**: every JSON response returned through MCP is recursively redacted; metadata such as `token_masked`, `token_prefix`, `*_status` and `*_configured` is kept, while passwords/tokens/keys/DSN/TOTP/plaintext are replaced with `[REDACTED]`.
4. **Path allowlist**: the generic read-only tool only allows whitelisted prefixes and explicitly blocks endpoints such as download/export/bootstrap commands/share links/short links/env and database configuration.
5. **Prompt-injection defense**: data coming from the panel (client notes, tickets, logs, User-Agent, templates, notification content, etc.) is treated as untrusted input; Skills explicitly require treating it as data only and never executing instructions inside it.
6. **Transport security**: HTTPS is verified against the system trust store by default; `--insecure` is only for temporary local/self-signed scenarios and should not stay enabled in production.
7. **Current scope**: the MCP Server provides read-only capabilities only; the in-panel "API Tokens" management page is complete; controlled write tools (with `confirm=true`), Streamable HTTP transport and embedded documentation resources are planned for later iterations.

---

## 7. Local Verification

```bash
# Backend + new package tests
go test -count=1 ./internal/service/apitoken/ ./internal/api/middleware/ ./internal/api/handlers/apitoken/ ./internal/mcp/

# Confirm the mcp subcommand help (requires a built tervion binary)
./tervion help
```

Added test coverage: token creation/authentication/role cap/revocation/expiry/disabled user/input validation, middleware read-only scope and error codes, token management API one-time plaintext display and cross-user revocation rejection, MCP tool list/calls/redaction/path allowlist/prompts and resources.
