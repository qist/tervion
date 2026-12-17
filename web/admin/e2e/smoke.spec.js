import { test, expect } from '@playwright/test'

const TOKEN = 'smoke-access-token'
const REFRESH = 'smoke-refresh-token'
const NOW = '2026-12-17T10:00:00Z'

const USER = { id: 1, username: 'admin', role: 'super_admin', status: 1, email: 'admin@example.com' }

const NODE = {
  id: 1,
  name: 'smoke-node-01',
  hostname: '203.0.113.10',
  region: 'HK',
  region_label: 'Hong Kong',
  node_type: 'standalone',
  partner_server_id: 0,
  failover_role: '',
  failover_priority: 0,
  recover_mode: 'auto_switch_back',
  chain_config: '',
  agent_port: 18443,
  agent_status: 'online',
  agent_version: 'v1.1.4',
  last_heartbeat_at: NOW,
  bootstrap_required: false,
  agent_cert_invalid: false,
  certificate_id: 0,
  is_local: false,
  supported_cores: '["xray","singbox"]',
  max_inbounds: 0,
  public_ip: '203.0.113.10',
  internal_ip: '10.0.0.10',
  bandwidth_mbps: 1000,
  billing_enabled: true,
  metadata: '{}',
  sort_order: 0,
  line_tags: 'telecom',
  enabled: true,
  created_at: NOW,
  updated_at: NOW,
  egress_interface: 'eth0',
  traffic_quota_bytes: 0,
  traffic_quota_reset_day: 1,
  traffic_suspended: false,
  traffic_used_bytes: 0,
  resource_usage: {
    cpu_usage: 12.5,
    mem_usage: 33.3,
    disk_usage: 45.6,
    net_tx_bytes_sec: 1024,
    net_rx_bytes_sec: 2048,
    traffic_uplink: 1024,
    traffic_downlink: 2048,
    uptime_seconds: 3600,
    last_updated: NOW,
  },
}

const SUBSCRIPTION = {
  id: 1,
  client_id: 1,
  client_email: 'user@example.com',
  token_masked: 'smoke-tok***',
  status: 'active',
  quota_state: 'normal',
  used_bytes_cache: 1024,
  quota_bytes: 1073741824,
  format: 'mihomo_yaml',
  expires_at: '2027-01-01T00:00:00Z',
}

function ok(data) {
  return {
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify({ code: 'OK', data }),
  }
}

async function mockApi(page) {
  await page.route('**/api/v1/**', async (route) => {
    const req = route.request()
    const url = new URL(req.url())
    const path = url.pathname.replace(/^\/api\/v1/, '')
    const method = req.method()

    if (path === '/auth/me') return route.fulfill(ok(USER))
    if (path === '/auth/login' && method === 'POST') {
      return route.fulfill(ok({ access_token: TOKEN, refresh_token: REFRESH, user: USER }))
    }
    if (path === '/auth/login/2fa-status') return route.fulfill(ok({ enabled: false }))
    if (path === '/auth/passkey/status') return route.fulfill(ok({ available: false, enabled: false }))
    if (path === '/auth/2fa/status') return route.fulfill(ok({ enabled: false }))

    if (path === '/node-servers/dashboard') {
      return route.fulfill(ok({
        total: 1,
        online: 1,
        offline: 0,
        degraded: 0,
        servers: [{ ...NODE, status: 'online', online: true }],
        by_region: { HK: 1 },
      }))
    }
    if (path === '/node-servers/metrics/aggregated') {
      return route.fulfill(ok({
        1: {
          cpu_usage: 12.5,
          mem_usage: 33.3,
          disk_usage: 45.6,
          net_tx_bytes: 1024,
          net_rx_bytes: 2048,
          traffic_uplink: 1024,
          traffic_downlink: 2048,
          uptime_seconds: 3600,
        },
      }))
    }
    if (path === '/metrics/overview') {
      return route.fulfill(ok({
        node_count: 1,
        online_node_count: 1,
        active_subscription_count: 1,
        active_client_count: 1,
        active_cert_count: 1,
        expiring_cert_count: 0,
        quota_warning_count: 0,
        service_count: 1,
        service_running_count: 1,
        service_crashed_count: 0,
        service_stopped_count: 0,
        service_unknown_count: 0,
        service_abnormal_services: [],
      }))
    }
    if (path === '/system/stats') {
      return route.fulfill(ok({ panel_cpu_usage: 1.2, panel_mem_usage: 20, panel_mem_bytes: 1048576 }))
    }
    if (path === '/node-servers/online-summary') {
      return route.fulfill(ok({ total_subscriptions: 1, total_devices: 2, total_ips: 2, nodes: {} }))
    }
    if (path === '/node-servers' && method === 'GET') {
      return route.fulfill(ok({ items: [NODE], total: 1, limit: 20, offset: 0 }))
    }
    if (path === '/regions/overview') return route.fulfill(ok([]))
    if (path === '/node-servers/speed-test-results') return route.fulfill(ok({ results: [] }))
    if (path === '/node-servers/traffic/stats') return route.fulfill(ok({ enabled: false }))

    if (path === '/subscriptions' && method === 'GET') {
      return route.fulfill(ok({ items: [SUBSCRIPTION], total: 1 }))
    }
    if (path === '/clients' && method === 'GET') {
      return route.fulfill(ok({ items: [{ id: 1, email: 'user@example.com', status: 'active' }], total: 1 }))
    }
    if (path === '/mihomo/configs') return route.fulfill(ok({ items: [], total: 0 }))
    if (path === '/subscription-endpoints') return route.fulfill(ok({ items: [], total: 0 }))
    if (path === '/plan-templates') return route.fulfill(ok({ items: [], total: 0 }))
    if (path === '/system/settings') return route.fulfill(ok({ items: [] }))

    return route.fulfill(ok({}))
  })
}

async function seedAuth(page) {
  await page.addInitScript(([token, refresh]) => {
    localStorage.setItem('locale', 'zh-CN')
    localStorage.setItem('access_token', token)
    localStorage.setItem('refresh_token', refresh)
    localStorage.setItem('theme', 'light')
  }, [TOKEN, REFRESH])
}

test('login smoke: renders TERVION login and signs in to dashboard', async ({ page }) => {
  await mockApi(page)
  await page.addInitScript(() => localStorage.setItem('locale', 'zh-CN'))
  await page.goto('/login')
  await expect(page.locator('body')).toContainText('TERVION')

  const inputs = page.locator('input')
  await inputs.nth(0).fill('admin')
  await inputs.nth(1).fill('smoke-password')
  await page.locator('.el-button--primary').first().click()

  await expect(page).toHaveURL(/\/dashboard$/)
  await expect(page.locator('body')).toContainText('仪表盘')
})

test('dashboard smoke: renders fleet summary and fixture node', async ({ page }) => {
  await mockApi(page)
  await seedAuth(page)
  await page.goto('/dashboard')
  await expect(page.locator('body')).toContainText('TERVION')
  await expect(page.locator('body')).toContainText('仪表盘')
  await expect(page.locator('body')).toContainText('smoke-node-01')
})

test('nodes smoke: renders node list with line tag', async ({ page }) => {
  await mockApi(page)
  await seedAuth(page)
  await page.goto('/node-servers')
  await expect(page.locator('body')).toContainText('smoke-node-01')
  await expect(page.locator('body')).toContainText('203.0.113.10')
})

test('subscriptions smoke: renders subscription list', async ({ page }) => {
  await mockApi(page)
  await seedAuth(page)
  await page.goto('/subscriptions')
  await expect(page.locator('body')).toContainText('订阅中心')
  await expect(page.locator('body')).toContainText('user@example.com')
  await expect(page.locator('body')).toContainText('smoke-tok***')
})
