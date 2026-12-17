package subscriptions

import (
	"context"
	"encoding/json"
	"math/rand"
	"strings"

	"github.com/qist/tervion/internal/model/entity"
)

// 订阅线路路由（批次 B，2026-12-17 按用户要求调整）：
//   - 全局开关 system_settings["subscription.line_routing_enabled"] 默认关闭；
//   - 线路名为自由文本（可手动添加任意名称，如 telecom/电信/HK-CN2；匹配大小写不敏感），
//     开启后订阅 URL 可带 ?line=<线路名>；telecom/unicom/mobile 仅作前端建议项；
//   - 线路标签挂在「分享域名 → 直连访问」条目（share_domain_configs.line_tags）上，
//     不再挂在节点主机（node_servers / external_nodes）上，也不按主机过滤节点；
//   - 选择规则：请求带有效 line 时，在绑定到当前节点的 direct 入口里优先选
//     标签包含该线路的条目作为客户端连接地址；没有匹配条目时保持原显式直连域名不变；
//     未打标签的条目视为通用入口，不抢占显式直连域名；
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

// effectiveLine 归一线路参数：仅在总开关开启时生效，否则返回空串。
func (h *PublicHandler) effectiveLine(ctx context.Context, rawLine string) string {
	line := entity.NormalizeLineParam(rawLine)
	if line == "" || !h.lineRoutingEnabled(ctx) {
		return ""
	}
	return line
}

// matchesServer 判断分享域名条目是否对指定节点服务器生效。
// serverID=0 时仅全局条目（server_id=0 且未绑定多节点）匹配。
func (e shareDomainEntry) matchesServer(serverID int64) bool {
	if e.ServerID == 0 && e.ServerIDs == "" {
		return true
	}
	if serverID <= 0 {
		return false
	}
	if e.ServerID == serverID {
		return true
	}
	if e.ServerIDs != "" {
		var ids []int64
		if json.Unmarshal([]byte(e.ServerIDs), &ids) == nil {
			for _, id := range ids {
				if id == serverID {
					return true
				}
			}
		}
	}
	return false
}

// pickDirectAccessDomainByLine 从分享域名池里挑一个与线路匹配的直连访问入口。
// 仅考虑 type=direct、启用且健康（loadShareDomains 已过滤）、明确打了目标线路标签、
// 且绑定到当前节点服务器的条目；没有匹配项返回 nil。
func pickDirectAccessDomainByLine(shareDomains []shareDomainEntry, line string, serverID int64) *shareDomainEntry {
	if line == "" {
		return nil
	}
	candidates := make([]*shareDomainEntry, 0, 4)
	for i := range shareDomains {
		e := &shareDomains[i]
		if e.Type != "direct" || e.Host == "" {
			continue
		}
		if !e.matchesServer(serverID) {
			continue
		}
		if !entity.LineTagsContain(e.LineTags, line) {
			continue
		}
		candidates = append(candidates, e)
	}
	if len(candidates) == 0 {
		return nil
	}
	return candidates[rand.Intn(len(candidates))]
}
