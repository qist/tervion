// Package operation is TERVION's Operation Catalog: the single source of
// truth for MCP tool names, panel API paths, risk grades, and the allowlist
// used by panel-side token authorization middleware.
package operation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Grade is the Operation Catalog risk tier.
//
//	read: read-only diagnostics, allowed with scope=read
//	A:    reversible single-object write, plan_change -> confirm_change -> audit review
//	B:    write requiring out-of-band approval before confirm
//	C:    permanently hard-denied (env, database, secrets, restart, update,
//	      restore, export, funds, and any write not explicitly registered as A/B)
type Grade string

const (
	GradeRead Grade = "read"
	GradeA    Grade = "A"
	GradeB    Grade = "B"
	GradeC    Grade = "C"
)

// Operation is one entry in the Operation Catalog, the single source of truth
// for MCP tool names, panel API paths, and risk grades.
type Operation struct {
	ID          string   // unique operation ID; read operations use their MCP tool name
	Tool        string   // MCP tool name; empty for panel-only operations
	Method      string   // HTTP method
	Paths       []string // /api/v1 path templates; ":id" expands to an object ID
	Grade       Grade
	Generic     bool   // true for panel_api_get (caller supplies path under read prefixes)
	MinRole     string // minimum admin role for write operations
	Destructive bool   // MCP DestructiveHint for write operations
	Idempotent  bool   // MCP IdempotentHint for write operations
	Summary     string // human-readable action summary for write operations
	InspectPath string // read-only path template used to snapshot before/after state
	// SecretFields lists request body keys the model must never fill
	// (credentials, private keys, one-time secrets). They are rejected at
	// plan time; sensitive-looking keys are rejected even when not listed.
	SecretFields []string
}

// readOperations covers every curated read-only MCP tool (25 in total).
var readOperations = []Operation{
	{ID: "get_panel_overview", Tool: "get_panel_overview", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/system/stats", "/api/v1/node-servers/dashboard"}},
	{ID: "list_nodes", Tool: "list_nodes", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/node-servers"}},
	{ID: "get_node", Tool: "get_node", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/node-servers/:id"}},
	{ID: "get_node_status", Tool: "get_node_status", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/node-servers/:id/status"}},
	{ID: "get_node_checkup", Tool: "get_node_checkup", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/node-servers/:id/checkup"}},
	{ID: "get_node_checkup_summary", Tool: "get_node_checkup_summary", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/node-servers/checkup/summary"}},
	{ID: "get_dashboard_status", Tool: "get_dashboard_status", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/node-servers/dashboard"}},
	{ID: "get_node_online_summary", Tool: "get_node_online_summary", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/node-servers/online-summary"}},
	{ID: "list_node_inbounds", Tool: "list_node_inbounds", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/node-servers/:id/inbound-configs"}},
	{ID: "list_node_outbounds", Tool: "list_node_outbounds", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/node-servers/:id/outbound-configs"}},
	{ID: "list_clients", Tool: "list_clients", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/clients"}},
	{ID: "get_client", Tool: "get_client", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/clients/:id"}},
	{ID: "get_client_orders", Tool: "get_client_orders", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/clients/:id/orders"}},
	{ID: "get_client_traffic_periods", Tool: "get_client_traffic_periods", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/clients/:id/traffic-periods"}},
	{ID: "list_subscriptions", Tool: "list_subscriptions", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/subscriptions"}},
	{ID: "get_subscription", Tool: "get_subscription", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/subscriptions/:id"}},
	{ID: "list_certificates", Tool: "list_certificates", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/certificates"}},
	{ID: "get_metrics_overview", Tool: "get_metrics_overview", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/metrics/overview"}},
	{ID: "get_node_metrics", Tool: "get_node_metrics", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/metrics/nodes"}},
	{ID: "get_certificate_metrics", Tool: "get_certificate_metrics", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/metrics/certificates"}},
	{ID: "list_audit_events", Tool: "list_audit_events", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/security/audit-events"}},
	{ID: "list_subscription_access_logs", Tool: "list_subscription_access_logs", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/security/subscription-access-logs"}},
	{ID: "get_system_maintenance", Tool: "get_system_maintenance", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/system/maintenance"}},
	{ID: "get_database_stats", Tool: "get_database_stats", Method: http.MethodGet, Grade: GradeRead,
		Paths: []string{"/api/v1/system/db-stats", "/api/v1/system/db-pool-stats"}},
	{ID: "panel_api_get", Tool: "panel_api_get", Method: http.MethodGet, Grade: GradeRead, Generic: true},
}

// writeOperations lists the only writes permitted to be exposed to AI tools.
// Everything absent is GradeC by default (fail-closed), so C-level paths such
// as env/database/secrets/restart/update/restore/export/funds never reach the panel.
//
// A-grade semantics per the MCP write design:
//   - client.* are operator-grade, reversible single-object actions.
//   - plan_template.* / traffic_pack.* are economic configuration (admin-only,
//     matching the panel's RequireRole wiring) that can be corrected by a
//     follow-up update operation.
//   - ticket.* are operator-grade support actions; message content is treated
//     as untrusted data and shown verbatim in the confirmation prompt.
var writeOperations = []Operation{
	{ID: "client.suspend", Method: http.MethodPost, Grade: GradeA,
		Paths:       []string{"/api/v1/clients/:id/suspend"},
		MinRole:     "operator",
		Destructive: false,
		Idempotent:  true,
		Summary:     "Suspend client",
		InspectPath: "/api/v1/clients/:id"},
	{ID: "client.restore", Method: http.MethodPost, Grade: GradeA,
		Paths:       []string{"/api/v1/clients/:id/restore"},
		MinRole:     "operator",
		Destructive: false,
		Idempotent:  true,
		Summary:     "Restore client",
		InspectPath: "/api/v1/clients/:id"},
	{ID: "client.reset_usage", Method: http.MethodPost, Grade: GradeA,
		Paths:       []string{"/api/v1/clients/:id/reset-usage"},
		MinRole:     "operator",
		Destructive: false,
		Idempotent:  true,
		Summary:     "Reset client usage counters",
		InspectPath: "/api/v1/clients/:id"},
	{ID: "client.update", Method: http.MethodPut, Grade: GradeA,
		Paths:       []string{"/api/v1/clients/:id"},
		MinRole:     "operator",
		Destructive: false,
		Idempotent:  true,
		Summary:     "Update client settings (quota, speed limit, expiry, remark)",
		InspectPath: "/api/v1/clients/:id",
		SecretFields: []string{"password", "new_password", "old_password"}},
	{ID: "plan_template.create", Method: http.MethodPost, Grade: GradeA,
		Paths:       []string{"/api/v1/plan-templates"},
		MinRole:     "admin",
		Destructive: false,
		Idempotent:  false,
		Summary:     "Create plan template"},
	{ID: "plan_template.update", Method: http.MethodPut, Grade: GradeA,
		Paths:       []string{"/api/v1/plan-templates/:id"},
		MinRole:     "admin",
		Destructive: false,
		Idempotent:  true,
		Summary:     "Update plan template",
		InspectPath: "/api/v1/plan-templates/:id"},
	{ID: "traffic_pack.create", Method: http.MethodPost, Grade: GradeA,
		Paths:       []string{"/api/v1/traffic-packs"},
		MinRole:     "admin",
		Destructive: false,
		Idempotent:  false,
		Summary:     "Create standalone traffic pack"},
	{ID: "traffic_pack.update", Method: http.MethodPut, Grade: GradeA,
		Paths:       []string{"/api/v1/traffic-packs/:id"},
		MinRole:     "admin",
		Destructive: false,
		Idempotent:  true,
		Summary:     "Update standalone traffic pack",
		InspectPath: "/api/v1/traffic-packs/:id"},
	{ID: "ticket.reply", Method: http.MethodPost, Grade: GradeA,
		Paths:       []string{"/api/v1/tickets/:id/reply"},
		MinRole:     "operator",
		Destructive: false,
		Idempotent:  false,
		Summary:     "Reply to support ticket",
		InspectPath: "/api/v1/tickets/:id"},
	{ID: "ticket.close", Method: http.MethodPost, Grade: GradeA,
		Paths:       []string{"/api/v1/tickets/:id/close"},
		MinRole:     "operator",
		Destructive: false,
		Idempotent:  true,
		Summary:     "Close support ticket",
		InspectPath: "/api/v1/tickets/:id"},
	// B-grade: powerful but panel-reversible operations. They require an
	// out-of-band, digest-bound one-time approval code generated by an
	// administrator in the panel (security → MCP approvals); elicitation in
	// the AI client is UX only, the panel-side approval record is the boundary.
	{ID: "system.maintenance.set", Method: http.MethodPut, Grade: GradeB,
		Paths:       []string{"/api/v1/system/maintenance"},
		MinRole:     "admin",
		Destructive: false,
		Idempotent:  true,
		Summary:     "Enable or disable panel maintenance mode",
		InspectPath: "/api/v1/system/maintenance"},
	{ID: "backup.create", Method: http.MethodPost, Grade: GradeB,
		Paths:       []string{"/api/v1/backups/create"},
		MinRole:     "admin",
		Destructive: false,
		Idempotent:  false,
		Summary:     "Create a full panel backup"},
	{ID: "certificate.renew", Method: http.MethodPost, Grade: GradeB,
		Paths:       []string{"/api/v1/certificates/:id/renew"},
		MinRole:     "admin",
		Destructive: false,
		Idempotent:  false,
		Summary:     "Renew a managed certificate",
		InspectPath: "/api/v1/certificates/:id"},
	{ID: "geo_rules.sync_all", Method: http.MethodPost, Grade: GradeB,
		Paths:       []string{"/api/v1/geo-rules/sync-all"},
		MinRole:     "admin",
		Destructive: false,
		Idempotent:  false,
		Summary:     "Sync Geo rule sources to all nodes"},
	{ID: "runtime.apply", Method: http.MethodPost, Grade: GradeB,
		Paths:       []string{"/api/v1/runtime/apply"},
		MinRole:     "admin",
		Destructive: false,
		Idempotent:  false,
		Summary:     "Apply pending runtime configuration to nodes"},
	{ID: "runtime.rollback", Method: http.MethodPost, Grade: GradeB,
		Paths:       []string{"/api/v1/runtime/rollback"},
		MinRole:     "admin",
		Destructive: true,
		Idempotent:  false,
		Summary:     "Roll back node runtime configuration to a snapshot",
		InspectPath: "/api/v1/runtime/snapshots"},
	{ID: "node.agent_update", Method: http.MethodPost, Grade: GradeB,
		Paths:       []string{"/api/v1/node-servers/:id/update-agent"},
		MinRole:     "admin",
		Destructive: false,
		Idempotent:  false,
		Summary:     "Trigger Agent update on a node (version pin only)",
		InspectPath: "/api/v1/node-servers/:id",
		SecretFields: []string{"download_url", "checksum"}},
}

var catalog = func() []Operation {
	out := make([]Operation, 0, len(readOperations)+len(writeOperations))
	out = append(out, readOperations...)
	out = append(out, writeOperations...)
	return out
}()

var catalogByID = func() map[string]Operation {
	m := make(map[string]Operation, len(catalog))
	for _, op := range catalog {
		m[op.ID] = op
	}
	return m
}()

// catalogReadPrefixes are admin API path prefixes (relative to /api/v1) that
// the generic panel_api_get tool may reach. The curated read tools above cover
// the common flows; this allowlist is the long-tail escape hatch.
var catalogReadPrefixes = []string{
	"/node-servers",
	"/clients",
	"/subscriptions",
	"/plan-templates",
	"/plan-variants",
	"/node-groups",
	"/traffic-packs",
	"/regions",
	"/metrics",
	"/security/audit-events",
	"/security/subscription-access-logs",
	"/certificates",
	"/inbounds-with-server",
	"/tickets",
	"/runtime",
	"/system/stats",
	"/system/maintenance",
	"/system/db-stats",
	"/system/db-pool-stats",
	"/system/releases",
	"/system/update-jobs",
	"/system/node-checkup",
}

// catalogBlockedSubstrings block secret-bearing or credential-returning endpoints
// even when they live under an allowed prefix.
var catalogBlockedSubstrings = []string{
	"/download",
	"/export",
	"/install-script",
	"/bootstrap-cmd",
	"/bootstrap-token",
	"/share-links",
	"/short-links",
	"/config-file",
	"/env-config",
	"/db-config",
	"/github-config",
	"/notification-config",
	"/panel-config",
	"/ca-cert",
}

// ReadOperations returns a copy of the curated read operations.
func ReadOperations() []Operation {
	out := make([]Operation, len(readOperations))
	copy(out, readOperations)
	return out
}

// All returns a copy of the full catalog for inspection and auditing.
func All() []Operation {
	out := make([]Operation, len(catalog))
	copy(out, catalog)
	return out
}

// ByID returns the catalog entry for id.
func ByID(id string) (Operation, bool) {
	op, ok := catalogByID[id]
	return op, ok
}

// ValidateReadPath enforces the generic read allowlist and blocklist.
// Curated tool paths are checked against the same policy at startup.
func ValidateReadPath(fullPath string) error {
	if strings.ContainsAny(fullPath, "%\\") {
		return fmt.Errorf("path %q is rejected: percent-encoded or backslash paths are not allowed", fullPath)
	}
	for _, r := range fullPath {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("path %q is rejected: control characters are not allowed", fullPath)
		}
	}
	rel := strings.TrimPrefix(fullPath, "/api/v1")
	lower := strings.ToLower(rel)
	for _, blocked := range catalogBlockedSubstrings {
		if strings.Contains(lower, blocked) {
			return fmt.Errorf("path %q is blocked for AI tools (sensitive or credential-bearing endpoint)", rel)
		}
	}
	for _, prefix := range catalogReadPrefixes {
		if lower == prefix || strings.HasPrefix(lower, prefix+"/") {
			return nil
		}
	}
	return fmt.Errorf("path %q is not in the MCP read allowlist", rel)
}

// MatchWrite returns the explicitly registered write operation matching the
// HTTP method and concrete request path (e.g. /api/v1/clients/42/suspend).
func MatchWrite(method, fullPath string) (Operation, bool) {
	lower := strings.ToLower(fullPath)
	for _, op := range writeOperations {
		if op.Method != method {
			continue
		}
		for _, tmpl := range op.Paths {
			if pathMatchesTemplate(lower, strings.ToLower(tmpl)) {
				return op, true
			}
		}
	}
	return Operation{}, false
}

func pathMatchesTemplate(path, tmpl string) bool {
	if !strings.Contains(tmpl, ":id") {
		return path == tmpl
	}
	prefix, suffix, _ := strings.Cut(tmpl, ":id")
	if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, suffix) {
		return false
	}
	mid := strings.TrimSuffix(strings.TrimPrefix(path, prefix), suffix)
	if mid == "" {
		return false
	}
	for _, r := range mid {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ExpandPath substitutes ":id" in one of op's path templates with id (positive).
func ExpandPath(op Operation, id int64) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("id must be a positive integer")
	}
	for _, tmpl := range op.Paths {
		if strings.Contains(tmpl, ":id") {
			return strings.Replace(tmpl, ":id", strconv.FormatInt(id, 10), 1), nil
		}
	}
	return "", fmt.Errorf("operation %q does not take an object ID", op.ID)
}

// ExpandInspectPath resolves the read-only inspect path of a write operation.
func ExpandInspectPath(op Operation, id int64) (string, error) {
	if op.InspectPath == "" {
		return "", fmt.Errorf("operation %q has no inspect path", op.ID)
	}
	if !strings.Contains(op.InspectPath, ":id") {
		return op.InspectPath, nil
	}
	if id <= 0 {
		return "", fmt.Errorf("id must be a positive integer")
	}
	return strings.Replace(op.InspectPath, ":id", strconv.FormatInt(id, 10), 1), nil
}

// IsWriteOperation reports whether id is an explicitly registered write
// operation that may be granted to a token or planned through MCP.
func IsWriteOperation(id string) bool {
	op, ok := catalogByID[id]
	return ok && (op.Grade == GradeA || op.Grade == GradeB)
}

// RequiresID reports whether the operation's path templates are parameterized
// by an object ID (":id"). Create operations typically are not.
func RequiresID(op Operation) bool {
	for _, p := range op.Paths {
		if strings.Contains(p, ":id") {
			return true
		}
	}
	return false
}

// CanonicalPath resolves the concrete request path of op: with :id expanded
// for ID-parameterized operations, or the single registered path otherwise.
func CanonicalPath(op Operation, id int64) (string, error) {
	if !RequiresID(op) {
		if len(op.Paths) != 1 {
			return "", fmt.Errorf("operation %q must register exactly one path", op.ID)
		}
		return op.Paths[0], nil
	}
	return ExpandPath(op, id)
}

// TargetIDFromPath extracts the concrete object ID from a request path that
// matches one of op's ":id" path templates. Returns 0 for operations without
// an ID parameter or when the path does not match.
func TargetIDFromPath(op Operation, path string) int64 {
	lower := strings.ToLower(path)
	for _, tmpl := range op.Paths {
		t := strings.ToLower(tmpl)
		if !strings.Contains(t, ":id") {
			continue
		}
		prefix, suffix, _ := strings.Cut(t, ":id")
		if !strings.HasPrefix(lower, prefix) || !strings.HasSuffix(lower, suffix) {
			continue
		}
		mid := strings.TrimSuffix(strings.TrimPrefix(lower, prefix), suffix)
		if mid == "" {
			continue
		}
		if id, err := strconv.ParseInt(mid, 10, 64); err == nil && id > 0 {
			return id
		}
	}
	return 0
}

// RequestDigest computes the canonical digest of a planned write request:
// operation ID, method, concrete path, expanded inspect path, serialized body
// and target ID. The MCP client computes it at plan time and shows it to the
// administrator; the panel recomputes it from the actual request when
// enforcing B-grade approvals, so an approval code is bound to the exact
// planned change (any argument or body change invalidates the approval).
func RequestDigest(op Operation, path, bodyJSON string, targetID int64) string {
	inspect, err := ExpandInspectPath(op, targetID)
	if err != nil {
		inspect = ""
	}
	payload := struct {
		Operation   string `json:"operation"`
		Method      string `json:"method"`
		Path        string `json:"path"`
		InspectPath string `json:"inspect_path"`
		Body        string `json:"body"`
		TargetID    int64  `json:"target_id"`
	}{
		Operation: op.ID, Method: op.Method, Path: path, InspectPath: inspect, Body: bodyJSON, TargetID: targetID,
	}
	b, _ := json.Marshal(payload)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Validate enforces the catalog invariants; called at startup so any drift
// between read tools, generic allowlist, and risk grades fails fast.
func Validate() error {
	seenID := map[string]bool{}
	seenTool := map[string]bool{}
	for _, op := range catalog {
		if op.ID == "" || seenID[op.ID] {
			return fmt.Errorf("duplicate or empty operation ID %q", op.ID)
		}
		seenID[op.ID] = true
		if op.Method != http.MethodGet && op.Method != http.MethodPost &&
			op.Method != http.MethodPut && op.Method != http.MethodPatch &&
			op.Method != http.MethodDelete {
			return fmt.Errorf("operation %q has invalid method %q", op.ID, op.Method)
		}
		if op.Grade == GradeRead {
			if op.Method != http.MethodGet || op.Tool == "" || seenTool[op.Tool] {
				return fmt.Errorf("invalid read operation %q (method=%s tool=%q)", op.ID, op.Method, op.Tool)
			}
			seenTool[op.Tool] = true
			if op.Generic {
				if op.ID != "panel_api_get" || len(op.Paths) != 0 {
					return fmt.Errorf("invalid generic read operation %q", op.ID)
				}
				continue
			}
			if len(op.Paths) == 0 {
				return fmt.Errorf("read operation %q has no paths", op.ID)
			}
			for _, p := range op.Paths {
				if !strings.HasPrefix(p, "/api/v1/") {
					return fmt.Errorf("read operation %q path %q must start with /api/v1/", op.ID, p)
				}
				probe := strings.Replace(p, ":id", "1", 1)
				if err := ValidateReadPath(probe); err != nil {
					return fmt.Errorf("read operation %q path %q violates read policy: %w", op.ID, p, err)
				}
			}
		} else {
			if op.Grade != GradeA && op.Grade != GradeB {
				return fmt.Errorf("write operation %q must be explicitly graded A or B", op.ID)
			}
			if op.Method == http.MethodGet || len(op.Paths) == 0 {
				return fmt.Errorf("write operation %q has invalid method/paths", op.ID)
			}
			if op.Tool != "" {
				return fmt.Errorf("write operation %q must not register a 1:1 MCP tool", op.ID)
			}
			if op.Summary == "" || op.MinRole == "" {
				return fmt.Errorf("write operation %q needs summary and min role", op.ID)
			}
			for _, sf := range op.SecretFields {
				if strings.TrimSpace(sf) == "" || sf != strings.ToLower(sf) {
					return fmt.Errorf("write operation %q has invalid secret field %q", op.ID, sf)
				}
			}
			for _, p := range op.Paths {
				if !strings.HasPrefix(p, "/api/v1/") {
					return fmt.Errorf("write operation %q path %q must start with /api/v1/", op.ID, p)
				}
			}
			if op.InspectPath != "" {
				if RequiresID(op) && !strings.Contains(op.InspectPath, ":id") {
					return fmt.Errorf("write operation %q inspect path %q must contain :id", op.ID, op.InspectPath)
				}
				if !RequiresID(op) && strings.Contains(op.InspectPath, ":id") {
					return fmt.Errorf("write operation %q has no :id path template but inspect path %q contains :id", op.ID, op.InspectPath)
				}
				probe := strings.Replace(op.InspectPath, ":id", "1", 1)
				if !strings.HasPrefix(probe, "/api/v1/") {
					return fmt.Errorf("write operation %q inspect path %q must start with /api/v1/", op.ID, op.InspectPath)
				}
				if err := ValidateReadPath(probe); err != nil {
					return fmt.Errorf("write operation %q inspect path %q violates read policy: %w", op.ID, op.InspectPath, err)
				}
			}
		}
	}
	return nil
}
