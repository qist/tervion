package mcp

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type emptyInput struct{}

// nodeIDInput carries a single object ID. The JSON field name is always "id":
// node server ID for node tools, client ID for get_client*/orders/traffic-periods,
// and subscription ID for get_subscription.
type nodeIDInput struct {
	ID int64 `json:"id" jsonschema:"object ID (field name must be id; node server ID for node tools, client ID for get_client/get_client_orders/get_client_traffic_periods, subscription ID for get_subscription)"`
}

type listNodesInput struct {
	Region   string `json:"region,omitempty" jsonschema:"optional region filter"`
	Status   string `json:"status,omitempty" jsonschema:"optional status filter"`
	NodeType string `json:"node_type,omitempty" jsonschema:"optional node type filter"`
	Limit    int    `json:"limit,omitempty" jsonschema:"page size (1-100, default 20)"`
	Offset   int    `json:"offset,omitempty" jsonschema:"pagination offset (default 0)"`
}

type listInboundsInput struct {
	ID       int64  `json:"id" jsonschema:"node server ID"`
	CoreType string `json:"core_type,omitempty" jsonschema:"optional core type filter (xray or singbox)"`
}

type listClientsInput struct {
	PlanID int64  `json:"plan_id,omitempty" jsonschema:"optional plan template ID filter"`
	Status string `json:"status,omitempty" jsonschema:"optional client status filter"`
	Limit  int    `json:"limit,omitempty" jsonschema:"page size (1-100, default 20)"`
	Offset int    `json:"offset,omitempty" jsonschema:"pagination offset (default 0)"`
}

type listSubscriptionsInput struct {
	Status string `json:"status,omitempty" jsonschema:"optional subscription status filter"`
	Limit  int    `json:"limit,omitempty" jsonschema:"page size (1-100, default 20)"`
	Offset int    `json:"offset,omitempty" jsonschema:"pagination offset (default 0)"`
}

type listCertificatesInput struct {
	Limit  int `json:"limit,omitempty" jsonschema:"page size (1-100, default 20)"`
	Offset int `json:"offset,omitempty" jsonschema:"pagination offset (default 0)"`
}

type listAuditEventsInput struct {
	Category  string `json:"category,omitempty" jsonschema:"optional category filter (auth, client, subscription, system, admin)"`
	EventType string `json:"event_type,omitempty" jsonschema:"optional event type filter (e.g. admin_login, client_update)"`
	Result    string `json:"result,omitempty" jsonschema:"optional result filter (success, failure, denied)"`
	Email     string `json:"email,omitempty" jsonschema:"optional operator/client email or username substring"`
	Limit     int    `json:"limit,omitempty" jsonschema:"page size (1-100, default 20)"`
	Offset    int    `json:"offset,omitempty" jsonschema:"pagination offset (default 0)"`
}

type listAccessLogsInput struct {
	SubscriptionID int64  `json:"subscription_id,omitempty" jsonschema:"optional subscription ID filter"`
	IP             string `json:"ip,omitempty" jsonschema:"optional client IP filter"`
	Email          string `json:"email,omitempty" jsonschema:"optional client email substring filter"`
	Limit          int    `json:"limit,omitempty" jsonschema:"page size (1-100, default 20)"`
	Offset         int    `json:"offset,omitempty" jsonschema:"pagination offset (default 0)"`
}

type apiGetInput struct {
	Path  string            `json:"path" jsonschema:"admin API path starting with /api/v1/ (or relative like /clients); must be in the MCP read allowlist"`
	Query map[string]string `json:"query,omitempty" jsonschema:"optional query string parameters"`
}

// addReadTool registers a read-only tool with SDK schema inference and
// validation. Handlers return raw data; errors are surfaced as tool errors.
func addReadTool[In any](s *sdk.Server, name, description string, h func(context.Context, In) (any, error)) {
	openWorld := false
	sdk.AddTool(s, &sdk.Tool{
		Name:        name,
		Description: description,
		Annotations: &sdk.ToolAnnotations{
			ReadOnlyHint:   true,
			IdempotentHint: true,
			OpenWorldHint:  &openWorld,
		},
	}, func(ctx context.Context, _ *sdk.CallToolRequest, in In) (*sdk.CallToolResult, any, error) {
		out, err := h(ctx, in)
		if err != nil {
			return nil, nil, err
		}
		// MCP clients (e.g. OpenCode) validate structuredContent as a JSON
		// object/record. Several panel endpoints return top-level arrays
		// (inbound/outbound lists, checkup summary) or scalars, so normalize
		// every tool result to an object.
		if out == nil {
			out = map[string]any{}
		} else if _, ok := out.(map[string]any); !ok {
			out = map[string]any{"data": out}
		}
		return nil, out, nil
	})
}

func setIntQuery(q map[string]string, key string, v int) {
	if v > 0 {
		q[key] = strconv.Itoa(v)
	}
}

func setStrQuery(q map[string]string, key, v string) {
	if v != "" {
		q[key] = v
	}
}

func nodeSubPath(id int64, suffix string) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("id must be a positive integer")
	}
	return fmt.Sprintf("/api/v1/node-servers/%d%s", id, suffix), nil
}

func clientSubPath(id int64, suffix string) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("id must be a positive integer")
	}
	return fmt.Sprintf("/api/v1/clients/%d%s", id, suffix), nil
}

func subscriptionSubPath(id int64, suffix string) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("id must be a positive integer")
	}
	return fmt.Sprintf("/api/v1/subscriptions/%d%s", id, suffix), nil
}

// overview fetches system stats plus the node dashboard. A viewer-scoped token
// may be denied /system/stats (admin-only); partial results are kept and the
// error is reported per section.
func (c *Client) overview(ctx context.Context) (any, error) {
	out := map[string]any{}
	var sysErr, dashErr error
	if v, err := c.Do(ctx, http.MethodGet, "/api/v1/system/stats", nil, nil); err == nil {
		out["system"] = v
	} else {
		sysErr = err
		out["system_error"] = err.Error()
	}
	if v, err := c.Do(ctx, http.MethodGet, "/api/v1/node-servers/dashboard", nil, nil); err == nil {
		out["nodes_dashboard"] = v
	} else {
		dashErr = err
		out["nodes_dashboard_error"] = err.Error()
	}
	if sysErr != nil && dashErr != nil {
		return nil, fmt.Errorf("panel overview failed: system=%v; nodes=%v", sysErr, dashErr)
	}
	return out, nil
}

func (c *Client) dbStats(ctx context.Context) (any, error) {
	out := map[string]any{}
	var errs []string
	if v, err := c.Do(ctx, http.MethodGet, "/api/v1/system/db-stats", nil, nil); err == nil {
		out["db_stats"] = v
	} else {
		out["db_stats_error"] = err.Error()
		errs = append(errs, err.Error())
	}
	if v, err := c.Do(ctx, http.MethodGet, "/api/v1/system/db-pool-stats", nil, nil); err == nil {
		out["db_pool_stats"] = v
	} else {
		out["db_pool_stats_error"] = err.Error()
		errs = append(errs, err.Error())
	}
	if len(errs) == 2 {
		return nil, fmt.Errorf("database stats failed: %s", strings.Join(errs, "; "))
	}
	return out, nil
}

func registerTools(s *sdk.Server, c *Client) {
	addReadTool(s, "get_panel_overview",
		"Get a high-level overview: system runtime stats plus the node servers dashboard summary. Partial errors are reported per section.",
		func(ctx context.Context, _ emptyInput) (any, error) { return c.overview(ctx) })

	addReadTool(s, "list_nodes",
		"List node servers with optional region/status/node_type filters and pagination. Returns nodes with resource usage summary.",
		func(ctx context.Context, in listNodesInput) (any, error) {
			q := map[string]string{}
			setStrQuery(q, "region", in.Region)
			setStrQuery(q, "status", in.Status)
			setStrQuery(q, "node_type", in.NodeType)
			setIntQuery(q, "limit", in.Limit)
			setIntQuery(q, "offset", in.Offset)
			return c.Do(ctx, http.MethodGet, "/api/v1/node-servers", q, nil)
		})

	addReadTool(s, "get_node",
		"Get one node server's details (address, role, status, configuration summary, latest resource usage).",
		func(ctx context.Context, in nodeIDInput) (any, error) {
			path, err := nodeSubPath(in.ID, "")
			if err != nil {
				return nil, err
			}
			return c.Do(ctx, http.MethodGet, path, nil, nil)
		})

	addReadTool(s, "get_node_status",
		"Get the live connection/runtime status of one node server (Agent connection, cores, process state).",
		func(ctx context.Context, in nodeIDInput) (any, error) {
			path, err := nodeSubPath(in.ID, "/status")
			if err != nil {
				return nil, err
			}
			return c.Do(ctx, http.MethodGet, path, nil, nil)
		})

	addReadTool(s, "get_node_checkup",
		"Get the latest security checkup report for one node server (advisory findings and hardening suggestions).",
		func(ctx context.Context, in nodeIDInput) (any, error) {
			path, err := nodeSubPath(in.ID, "/checkup")
			if err != nil {
				return nil, err
			}
			return c.Do(ctx, http.MethodGet, path, nil, nil)
		})

	addReadTool(s, "get_node_checkup_summary",
		"Get the aggregated security checkup summary across all node servers.",
		func(ctx context.Context, _ emptyInput) (any, error) {
			return c.Do(ctx, http.MethodGet, "/api/v1/node-servers/checkup/summary", nil, nil)
		})

	addReadTool(s, "get_dashboard_status",
		"Get the node servers dashboard summary (counts, online/offline, traffic and health overview).",
		func(ctx context.Context, _ emptyInput) (any, error) {
			return c.Do(ctx, http.MethodGet, "/api/v1/node-servers/dashboard", nil, nil)
		})

	addReadTool(s, "get_node_online_summary",
		"Get the online users summary across node servers (online counts and entry distribution).",
		func(ctx context.Context, _ emptyInput) (any, error) {
			return c.Do(ctx, http.MethodGet, "/api/v1/node-servers/online-summary", nil, nil)
		})

	addReadTool(s, "list_node_inbounds",
		"List inbound configurations of one node server (protocol, listen port, transport, TLS/REALITY settings).",
		func(ctx context.Context, in listInboundsInput) (any, error) {
			path, err := nodeSubPath(in.ID, "/inbound-configs")
			if err != nil {
				return nil, err
			}
			q := map[string]string{}
			setStrQuery(q, "core_type", in.CoreType)
			return c.Do(ctx, http.MethodGet, path, q, nil)
		})

	addReadTool(s, "list_node_outbounds",
		"List outbound configurations of one node server (direct, proxy, chain, WARP, etc.).",
		func(ctx context.Context, in nodeIDInput) (any, error) {
			path, err := nodeSubPath(in.ID, "/outbound-configs")
			if err != nil {
				return nil, err
			}
			return c.Do(ctx, http.MethodGet, path, nil, nil)
		})

	addReadTool(s, "list_clients",
		"List subscription clients with optional plan_id/status filters and pagination. Use to look up a client by browsing pages.",
		func(ctx context.Context, in listClientsInput) (any, error) {
			q := map[string]string{}
			if in.PlanID > 0 {
				q["plan_id"] = strconv.FormatInt(in.PlanID, 10)
			}
			setStrQuery(q, "status", in.Status)
			setIntQuery(q, "limit", in.Limit)
			setIntQuery(q, "offset", in.Offset)
			return c.Do(ctx, http.MethodGet, "/api/v1/clients", q, nil)
		})

	addReadTool(s, "get_client",
		"Get one client's details (email, status, plan, quota usage, expiry, balance-related summary).",
		func(ctx context.Context, in nodeIDInput) (any, error) {
			path, err := clientSubPath(in.ID, "")
			if err != nil {
				return nil, err
			}
			return c.Do(ctx, http.MethodGet, path, nil, nil)
		})

	addReadTool(s, "get_client_orders",
		"List plan orders belonging to one client.",
		func(ctx context.Context, in nodeIDInput) (any, error) {
			path, err := clientSubPath(in.ID, "/orders")
			if err != nil {
				return nil, err
			}
			return c.Do(ctx, http.MethodGet, path, nil, nil)
		})

	addReadTool(s, "get_client_traffic_periods",
		"Get a client's per-billing-period traffic statistics (purchase-cycle usage).",
		func(ctx context.Context, in nodeIDInput) (any, error) {
			path, err := clientSubPath(in.ID, "/traffic-periods")
			if err != nil {
				return nil, err
			}
			return c.Do(ctx, http.MethodGet, path, nil, nil)
		})

	addReadTool(s, "list_subscriptions",
		"List subscriptions with optional status filter and pagination. Tokens are masked/redacted.",
		func(ctx context.Context, in listSubscriptionsInput) (any, error) {
			q := map[string]string{}
			setStrQuery(q, "status", in.Status)
			setIntQuery(q, "limit", in.Limit)
			setIntQuery(q, "offset", in.Offset)
			return c.Do(ctx, http.MethodGet, "/api/v1/subscriptions", q, nil)
		})

	addReadTool(s, "get_subscription",
		"Get one subscription's details (format, quota, usage, expiry, security mode). Token values are redacted.",
		func(ctx context.Context, in nodeIDInput) (any, error) {
			path, err := subscriptionSubPath(in.ID, "")
			if err != nil {
				return nil, err
			}
			return c.Do(ctx, http.MethodGet, path, nil, nil)
		})

	addReadTool(s, "list_certificates",
		"List TLS certificates with status, expiry, issuer, provider and challenge type. Private key material is redacted.",
		func(ctx context.Context, in listCertificatesInput) (any, error) {
			q := map[string]string{}
			setIntQuery(q, "limit", in.Limit)
			setIntQuery(q, "offset", in.Offset)
			return c.Do(ctx, http.MethodGet, "/api/v1/certificates", q, nil)
		})

	addReadTool(s, "get_metrics_overview",
		"Get the admin metrics overview (traffic, clients, nodes, certificates and security counters).",
		func(ctx context.Context, _ emptyInput) (any, error) {
			return c.Do(ctx, http.MethodGet, "/api/v1/metrics/overview", nil, nil)
		})

	addReadTool(s, "get_node_metrics",
		"Get node-level metrics (resource usage, connection/traffic time series summary).",
		func(ctx context.Context, _ emptyInput) (any, error) {
			return c.Do(ctx, http.MethodGet, "/api/v1/metrics/nodes", nil, nil)
		})

	addReadTool(s, "get_certificate_metrics",
		"Get certificate metrics (counts by status and upcoming expirations).",
		func(ctx context.Context, _ emptyInput) (any, error) {
			return c.Do(ctx, http.MethodGet, "/api/v1/metrics/certificates", nil, nil)
		})

	addReadTool(s, "list_audit_events",
		"List admin/client security audit events with optional category, event_type, result and email filters. Includes api_token attribution metadata when present.",
		func(ctx context.Context, in listAuditEventsInput) (any, error) {
			q := map[string]string{}
			setStrQuery(q, "category", in.Category)
			setStrQuery(q, "event_type", in.EventType)
			setStrQuery(q, "result", in.Result)
			setStrQuery(q, "email", in.Email)
			setIntQuery(q, "limit", in.Limit)
			setIntQuery(q, "offset", in.Offset)
			return c.Do(ctx, http.MethodGet, "/api/v1/security/audit-events", q, nil)
		})

	addReadTool(s, "list_subscription_access_logs",
		"List subscription fetch access logs with optional subscription_id, client IP and client email filters.",
		func(ctx context.Context, in listAccessLogsInput) (any, error) {
			q := map[string]string{}
			if in.SubscriptionID > 0 {
				q["subscription_id"] = strconv.FormatInt(in.SubscriptionID, 10)
			}
			setStrQuery(q, "ip", in.IP)
			setStrQuery(q, "email", in.Email)
			setIntQuery(q, "limit", in.Limit)
			setIntQuery(q, "offset", in.Offset)
			return c.Do(ctx, http.MethodGet, "/api/v1/security/subscription-access-logs", q, nil)
		})

	addReadTool(s, "get_system_maintenance",
		"Get whether maintenance mode is enabled, its message and source.",
		func(ctx context.Context, _ emptyInput) (any, error) {
			return c.Do(ctx, http.MethodGet, "/api/v1/system/maintenance", nil, nil)
		})

	addReadTool(s, "get_database_stats",
		"Get database runtime statistics and connection-pool statistics (diagnostics for slow or failing requests).",
		func(ctx context.Context, _ emptyInput) (any, error) { return c.dbStats(ctx) })

	addReadTool(s, "panel_api_get",
		"Generic read-only admin API GET for long-tail queries not covered by curated tools. The path must be in the MCP read allowlist; sensitive/credential endpoints are blocked and responses are redacted. Non-object responses (arrays/scalars) are returned as {\"data\": ...}.",
		func(ctx context.Context, in apiGetInput) (any, error) {
			return c.panelGet(ctx, in.Path, in.Query)
		})
}
