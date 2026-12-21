import client from './client'

// 长期 API 令牌（供 MCP / 自动化客户端使用）。仅能管理当前账号自己的令牌。

// 列出当前账号的令牌（返回 { items, total }，不含明文与哈希）
export async function listAPITokens() {
  return await client.get('/auth/api-tokens')
}

// 创建令牌（明文只在本次响应返回一次）
export async function createAPIToken(data) {
  return await client.post('/auth/api-tokens', data)
}

// 吊销自己的令牌（立即生效）
export async function revokeAPIToken(id) {
  return await client.delete(`/auth/api-tokens/${id}`)
}
