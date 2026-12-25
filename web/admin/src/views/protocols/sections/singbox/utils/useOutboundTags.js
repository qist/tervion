import client from '../../../../../api/client'
import { buildEndpointMeta } from './singboxTagOptions'

// sing-box 可选出口 tag = 出站 + 端点 + direct/block（与路由页、DetourSelect 同口径）。
// 按节点缓存，多个编辑器实例只拉一次；缺失 API 不阻塞编辑（仍可 allow-create 手填）。
const tagCache = new Map()
const endpointMetaCache = new Map()
const metaLoading = new Map()
const tagsLoading = new Map()

export function cachedOutboundTags(serverId) {
  return tagCache.get(serverId) || ['direct', 'block']
}

export function cachedEndpointMeta(serverId) {
  return endpointMetaCache.get(serverId) || {}
}

export function invalidateOutboundTags(serverId) {
  if (serverId) {
    tagCache.delete(serverId)
    endpointMetaCache.delete(serverId)
  } else {
    tagCache.clear()
    endpointMetaCache.clear()
  }
}

async function fetchEndpointConfigs(serverId) {
  try {
    const eps = await client.get(`/node-servers/${serverId}/endpoint-configs`, { params: { core_type: 'singbox' } })
    return Array.isArray(eps) ? eps : (eps?.items || [])
  } catch {
    return null
  }
}

// 端点元数据（类型 + WireGuard peers[].tag），供 Tag Options 判断 exit_node/peer 能力。
// 失败也写入空表，避免每次打开编辑器都重复请求失败接口。
export async function loadEndpointMeta(serverId) {
  if (!serverId) return {}
  if (endpointMetaCache.has(serverId)) return cachedEndpointMeta(serverId)
  if (metaLoading.has(serverId)) return metaLoading.get(serverId)
  const pending = fetchEndpointConfigs(serverId)
    .then(list => {
      const meta = list ? buildEndpointMeta(list) : (endpointMetaCache.get(serverId) || {})
      endpointMetaCache.set(serverId, meta)
      return meta
    })
    .finally(() => metaLoading.delete(serverId))
  metaLoading.set(serverId, pending)
  return pending
}

export async function loadOutboundTags(serverId) {
  if (!serverId) return cachedOutboundTags(serverId)
  if (tagCache.has(serverId)) {
    await loadEndpointMeta(serverId)
    return cachedOutboundTags(serverId)
  }
  if (tagsLoading.has(serverId)) return tagsLoading.get(serverId)
  const pending = (async () => {
    let tags = ['direct', 'block']
    let fetched = false
    const metaPromise = loadEndpointMeta(serverId)
    // 后端统一接口已排除停用出站、带 `_disabled: true` 的配置段出站与停用端点。
    try {
      const res = await client.get(`/node-servers/${serverId}/routing-presets/outbound-tags`, { params: { core_type: 'singbox' } })
      if (Array.isArray(res?.tags)) {
        fetched = true
        tags = tags.concat(res.tags.filter(Boolean))
      }
    } catch {}
    if (!fetched) {
      try {
        const res = await client.get(`/node-servers/${serverId}/outbound-configs`, { params: { core_type: 'singbox' } })
        tags = tags.concat((res || []).filter(o => o?.enabled !== false && o?.tag).map(o => o.tag))
      } catch {}
      const meta = await metaPromise
      tags = tags.concat(Object.keys(meta || {}))
    } else {
      await metaPromise
    }
    tags = [...new Set(tags)]
    tagCache.set(serverId, tags)
    return tags
  })()
  tagsLoading.set(serverId, pending)
  try {
    return await pending
  } finally {
    tagsLoading.delete(serverId)
  }
}
