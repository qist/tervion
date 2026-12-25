// sing-box 1.15.0-beta.5 Tag Options 引用统一模型：
//   字符串 "tag" 或对象 { tag, exit_node?, peer? }
// 旧核心由后端按版本降级为 tag 字符串；前端保持对象形状并在能力不匹配时降级。
//   - Tailscale 端点：exit_node（exit node 名称或 IP，自由字符串）
//   - WireGuard 端点：peer（endpoints[].peers[].tag 之一）

export function isTagOptionObject(value) {
  return !!value && typeof value === 'object' && !Array.isArray(value)
}

export function normalizeTagOption(value) {
  if (typeof value === 'string') {
    return { tag: value.trim(), exit_node: '', peer: '' }
  }
  if (isTagOptionObject(value)) {
    const tag = typeof value.tag === 'string' ? value.tag.trim() : ''
    const exit = value.exit_node
    const peer = value.peer
    return {
      tag,
      exit_node: typeof exit === 'string' ? exit : (exit == null ? '' : String(exit)),
      peer: typeof peer === 'string' ? peer : (peer == null ? '' : String(peer)),
    }
  }
  return { tag: '', exit_node: '', peer: '' }
}

export function tagOptionTag(value) {
  return normalizeTagOption(value).tag
}

// 组合最终引用：空 tag 返回 ''；无额外选项返回字符串 tag。
// metaEntry 为 undefined / null 表示端点元数据未知（如订阅模板编辑），此时保留已填选项；
// 已知端点类型时只保留该类型支持的选项，避免把 exit_node 写到 WireGuard 等非法配置。
export function buildTagOption(tag, opts = {}, metaEntry = null) {
  const t = String(tag || '').trim()
  if (!t) return ''
  const out = { tag: t }
  const type = metaEntry?.type || ''
  const known = metaEntry != null
  const exit = String(opts.exit_node || '').trim()
  const peer = String(opts.peer || '').trim()
  if (exit && (!known || type === 'tailscale')) out.exit_node = exit
  if (peer && (!known || type === 'wireguard')) out.peer = peer
  return Object.keys(out).length > 1 ? out : t
}

export function formatTagOption(value) {
  const { tag, exit_node, peer } = normalizeTagOption(value)
  if (!tag) return ''
  const extras = []
  if (exit_node) extras.push(`exit_node=${exit_node}`)
  if (peer) extras.push(`peer=${peer}`)
  return extras.length ? `${tag} (${extras.join(', ')})` : tag
}

export function isValidTagOption(value) {
  if (typeof value === 'string') return !!value.trim()
  if (isTagOptionObject(value)) {
    return typeof value.tag === 'string' && !!value.tag.trim()
  }
  return false
}

// 端点配置（API 行或完整配置 endpoints 项）→ 引用能力元数据
export function buildEndpointMeta(endpoints) {
  const meta = {}
  for (const raw of Array.isArray(endpoints) ? endpoints : []) {
    if (!raw || typeof raw !== 'object') continue
    if (raw.enabled === false) continue
    let cfg = raw.config_json ?? raw.config ?? raw
    if (typeof cfg === 'string') {
      try { cfg = JSON.parse(cfg) } catch { cfg = null }
    }
    const tag = typeof raw.tag === 'string' ? raw.tag.trim() : ''
    if (!tag) continue
    const type = raw.endpoint_type || raw.type || (cfg && cfg.type) || ''
    const peers = Array.isArray(cfg?.peers)
      ? cfg.peers
          .map(p => (typeof p === 'string' ? p.trim() : (typeof p?.tag === 'string' ? p.tag.trim() : '')))
          .filter(Boolean)
      : []
    meta[tag] = { type, peers }
  }
  return meta
}
