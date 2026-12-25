package mcp

import (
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
	ID      string   // unique operation ID; read operations use their MCP tool name
	Tool    string   // MCP tool name; empty for panel-only operations
	Method  string   // HTTP method
	Paths   []string // /api/v1 path templates; ":id" expands to an object ID
	Grade   Grade
	Generic bool // true for panel_api_get (caller supplies path under catalogReadPrefixes)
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
var writeOperations = []Operation{
	{ID: "client.suspend", Method: http.MethodPost, Grade: GradeA,
		Paths: []string{"/api/v1/clients/:id/suspend"}},
	{ID: "client.restore", Method: http.MethodPost, Grade: GradeA,
		Paths: []string{"/api/v1/clients/:id/restore"}},
}

var catalog = append(append([]Operation{}, readOperations...), writeOperations...)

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

// OperationByID returns the catalog entry for id.
func OperationByID(id string) (Operation, bool) {
	op, ok := catalogByID[id]
	return op, ok
}

// AllOperations returns a copy of the catalog for inspection and auditing.
func AllOperations() []Operation {
	out := make([]Operation, len(catalog))
	copy(out, catalog)
	return out
}

// mustOperation returns the catalog entry for id or fails fast at startup.
func mustOperation(id string) Operation {
	op, ok := catalogByID[id]
	if !ok {
		panic("mcp: operation not registered in catalog: " + id)
	}
	return op
}

// expandOperationPath expands the single path template of a read operation,
// substituting ":id" with id (which must be positive).
func expandOperationPath(id string, objID int64) (string, error) {
	op := mustOperation(id)
	if op.Grade != GradeRead || len(op.Paths) != 1 || !strings.Contains(op.Paths[0], ":id") {
		return "", fmt.Errorf("operation %q does not take an object ID", id)
	}
	if objID <= 0 {
		return "", fmt.Errorf("id must be a positive integer")
	}
	return strings.Replace(op.Paths[0], ":id", strconv.FormatInt(objID, 10), 1), nil
}

// operationPath returns the single static path template of a read operation.
func operationPath(id string) string {
	op := mustOperation(id)
	if op.Grade != GradeRead || len(op.Paths) != 1 || strings.Contains(op.Paths[0], ":id") {
		panic("mcp: operation does not have a single static path: " + id)
	}
	return op.Paths[0]
}

// operationPaths returns all path templates of a composite read operation.
func operationPaths(id string) []string {
	op := mustOperation(id)
	if op.Grade != GradeRead || len(op.Paths) == 0 {
		panic("mcp: operation has no catalog paths: " + id)
	}
	return op.Paths
}

// gradeForWrite returns the Operation Catalog grade for a write request.
// Only explicitly registered A/B operations are permitted; anything else is C.
func gradeForWrite(method, fullPath string) Grade {
	lower := strings.ToLower(fullPath)
	for _, op := range writeOperations {
		if op.Method != method {
			continue
		}
		for _, tmpl := range op.Paths {
			if pathMatchesTemplate(lower, strings.ToLower(tmpl)) {
				return op.Grade
			}
		}
	}
	return GradeC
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

// ValidateCatalog enforces the catalog invariants; called by NewServer so any
// drift between read tools, generic allowlist, and risk grades fails fast.
func ValidateCatalog() error {
	seenID := map[string]bool{}
	seenTool := map[string]bool{}
	for _, op := range catalog {
		if op.ID == "" || seenID[op.ID] {
			return fmt.Errorf("duplicate or empty operation ID %q", op.ID)
		}
		seenID[op.ID] = true
		if !strings.HasPrefix(op.Method, "GET") && !strings.HasPrefix(op.Method, "POST") &&
			!strings.HasPrefix(op.Method, "PUT") && !strings.HasPrefix(op.Method, "PATCH") &&
			!strings.HasPrefix(op.Method, "DELETE") {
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
				if err := validateReadPath(probe); err != nil {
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
			for _, p := range op.Paths {
				if !strings.HasPrefix(p, "/api/v1/") {
					return fmt.Errorf("write operation %q path %q must start with /api/v1/", op.ID, p)
				}
			}
		}
	}
	return nil
}
