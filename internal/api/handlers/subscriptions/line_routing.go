package subscriptions

import (
	"context"
	"log"
	"strings"

	"github.com/qist/tervion/internal/model/entity"
)

// 订阅线路路由（批次 B）：
//   - 全局开关 system_settings["subscription.line_routing_enabled"] 默认关闭；
//   - 线路名为自由文本（可手动添加任意名称，如 telecom/电信/HK-CN2；匹配大小写不敏感），
//     开启后订阅 URL 可带 ?line=<线路名>；telecom/unicom/mobile 仅作前端建议项；
//   - 过滤规则：节点标签包含目标线路 或 节点未打标签（通用）→ 保留；
//     标签非空且不含目标线路 → 排除；过滤后为空则回退未过滤全集；
//   - subscription.line_names 仅用于前端生成「按线路复制」按钮列表；
//   - 不做来源 IP/ASN 识别（见私有设计 SUBSCRIPTION_LINE_ROUTING_DESIGN.md）。

const lineRoutingSettingKey = "subscription.line_routing_enabled"

func (h *PublicHandler) lineRoutingEnabled(ctx context.Context) bool {
	if h.systemSettingRepo == nil {
		return false
	}
	v, err := h.systemSettingRepo.GetByKey(ctx, lineRoutingSettingKey)
	if err != nil {
		return false
	}
	v = strings.TrimSpace(v)
	return strings.EqualFold(v, "true") || v == "1"
}

// filterMembersByLineWithTags 按线路过滤成员（纯函数，便于单测）。
// inboundServer：入站配置 ID → 所属节点服务器 ID；serverTags：节点服务器 ID → 线路标签；
// extTags：外部节点 ID → 线路标签。未知成员（找不到映射）保守保留。
func filterMembersByLineWithTags(
	members []entity.NodeGroupMember,
	inboundServer map[int64]int64,
	serverTags map[int64]string,
	extTags map[int64]string,
	line string,
) []entity.NodeGroupMember {
	if line == "" || len(members) == 0 {
		return members
	}
	kept := make([]entity.NodeGroupMember, 0, len(members))
	for _, m := range members {
		tags := ""
		known := false
		if m.InboundConfigID > 0 {
			if sid, ok := inboundServer[m.InboundConfigID]; ok {
				if t, ok2 := serverTags[sid]; ok2 {
					known = true
					tags = t
				}
			}
		} else if m.ExternalNodeID > 0 {
			if t, ok := extTags[m.ExternalNodeID]; ok {
				known = true
				tags = t
			}
		}
		if !known || entity.NodeMatchesLine(tags, line) {
			kept = append(kept, m)
		}
	}
	return kept
}

// filterMembersByLine 从仓储加载线路标签后过滤成员。
func (h *PublicHandler) filterMembersByLine(ctx context.Context, members []entity.NodeGroupMember, line string) []entity.NodeGroupMember {
	if line == "" || len(members) == 0 {
		return members
	}
	serverTags := make(map[int64]string)
	if h.nodeServerRepo != nil {
		if servers, err := h.nodeServerRepo.ListAll(ctx); err == nil {
			for i := range servers {
				serverTags[servers[i].ID] = servers[i].LineTags
			}
		}
	}
	inboundServer := make(map[int64]int64)
	if h.inboundRepo != nil {
		for _, coreType := range []string{"xray", "singbox"} {
			if cfgs, err := h.inboundRepo.ListAll(ctx, coreType); err == nil {
				for i := range cfgs {
					inboundServer[cfgs[i].ID] = cfgs[i].ServerID
				}
			}
		}
	}
	extTags := make(map[int64]string)
	if h.extNodeRepo != nil {
		if nodes, err := h.extNodeRepo.ListAll(ctx); err == nil {
			for i := range nodes {
				extTags[nodes[i].ID] = nodes[i].LineTags
			}
		}
	}
	return filterMembersByLineWithTags(members, inboundServer, serverTags, extTags, line)
}

// applySubscriptionLineFilter 在渲染前半段应用线路过滤；返回过滤后的成员与是否启用线路变体。
// 开关关闭 / 未传 line / line 非法 → 原样返回、不视为线路变体。
// 过滤后为空 → 回退全集并记录日志（避免错误标签配置导致空订阅）。
func (h *PublicHandler) applySubscriptionLineFilter(ctx context.Context, members []entity.NodeGroupMember, rawLine string) ([]entity.NodeGroupMember, string, bool) {
	line := entity.NormalizeLineParam(rawLine)
	if line == "" || !h.lineRoutingEnabled(ctx) {
		return members, "", false
	}
	if len(members) == 0 {
		return members, line, true
	}
	filtered := h.filterMembersByLine(ctx, members, line)
	if len(filtered) == 0 {
		log.Printf("[subscription] line=%s filtered all %d members, falling back to unfiltered", line, len(members))
		return members, line, true
	}
	if len(filtered) != len(members) {
		log.Printf("[subscription] line=%s filtered members: %d -> %d", line, len(members), len(filtered))
	}
	return filtered, line, true
}
