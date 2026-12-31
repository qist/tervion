// XDRIVE 传输（streamSettings.xdriveSettings）与 uTLS 指纹的共享工具。
// 入站表单（XrayInbounds）与出站表单（XrayOutbounds）共用同一套字段映射，
// 避免两边 parse/build 口径漂移。

export const UTLS_FINGERPRINTS = [
  'chrome', 'firefox', 'safari', 'ios', 'android', 'edge',
  '360', 'qq', 'random', 'randomized', 'randomizednoalpn', 'unsafe',
]

export const XDRIVE_SERVICES = ['google-drive', 's3', 'db', 'local', 'template']

const XDRIVE_UINT_FIELDS = [
  'segmentBytes', 'flushIntervalMs', 'pollIntervalMs', 'maxPollIntervalMs',
  'sessionTtlSeconds', 'concurrency', 'eagerWindowMs', 'holeTimeoutMs',
]

function emptyXmux() {
  return {
    maxConcurrency: '',
    maxConnections: '',
    cMaxReuseTimes: '',
    hMaxRequestTimes: '',
    hMaxReusableSecs: '',
    hKeepAlivePeriod: 0,
  }
}

export function defaultXdriveSettings() {
  return {
    service: 'google-drive',
    endpoint: '',
    secretsStr: '',
    segmentBytes: 0,
    flushIntervalMs: 0,
    pollIntervalMs: 0,
    maxPollIntervalMs: 0,
    sessionTtlSeconds: 0,
    concurrency: 0,
    eagerWindowMs: 0,
    holeTimeoutMs: 0,
    templateStr: '',
    s3: { prefix: '', region: '' },
    db: {
      prefix: '', autoCreateTable: true, deleteBatchSize: 0,
      prefetchCount: 0, prefetchBytes: 0, disablePrefetch: false,
      maxOpenConns: 0, maxIdleConns: 0,
    },
    xmux: emptyXmux(),
  }
}

function rangeString(v) {
  if (v === undefined || v === null) return ''
  return String(v)
}

export function parseXdriveSettings(raw) {
  const out = defaultXdriveSettings()
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return out
  const xmux = raw.xmux || {}
  const s3 = raw.s3 || {}
  const db = raw.db || {}
  out.service = raw.service || 'google-drive'
  // 兼容旧存储：remoteFolder（非 S3 时等同 endpoint；S3 时是对象前缀）
  let endpoint = raw.endpoint || ''
  if (!endpoint && raw.service !== 's3') endpoint = raw.remoteFolder || ''
  if (!endpoint && raw.service === 's3' && s3.endpoint) {
    endpoint = legacyS3Endpoint(raw)
  }
  out.endpoint = endpoint
  out.secretsStr = Array.isArray(raw.secrets) ? raw.secrets.join('\n') : ''
  for (const key of XDRIVE_UINT_FIELDS) {
    const n = Number(raw[key])
    out[key] = Number.isFinite(n) && n > 0 ? Math.trunc(n) : 0
  }
  if (raw.template !== undefined && raw.template !== null && raw.template !== '') {
    out.templateStr = typeof raw.template === 'string'
      ? raw.template
      : JSON.stringify(raw.template, null, 2)
  }
  out.s3 = {
    prefix: s3.prefix || (raw.service === 's3' ? (raw.remoteFolder || '') : ''),
    region: s3.region || '',
  }
  out.db = {
    prefix: db.prefix || '',
    autoCreateTable: db.autoCreateTable === undefined ? true : !!db.autoCreateTable,
    deleteBatchSize: Number(db.deleteBatchSize) > 0 ? Math.trunc(Number(db.deleteBatchSize)) : 0,
    prefetchCount: Number(db.prefetchCount) > 0 ? Math.trunc(Number(db.prefetchCount)) : 0,
    prefetchBytes: Number(db.prefetchBytes) > 0 ? Math.trunc(Number(db.prefetchBytes)) : 0,
    disablePrefetch: !!db.disablePrefetch,
    maxOpenConns: Number(db.maxOpenConns) > 0 ? Math.trunc(Number(db.maxOpenConns)) : 0,
    maxIdleConns: Number(db.maxIdleConns) > 0 ? Math.trunc(Number(db.maxIdleConns)) : 0,
  }
  out.xmux = {
    maxConcurrency: rangeString(xmux.maxConcurrency),
    maxConnections: rangeString(xmux.maxConnections),
    cMaxReuseTimes: rangeString(xmux.cMaxReuseTimes),
    hMaxRequestTimes: rangeString(xmux.hMaxRequestTimes),
    hMaxReusableSecs: rangeString(xmux.hMaxReusableSecs),
    hKeepAlivePeriod: Number(xmux.hKeepAlivePeriod) || 0,
  }
  return out
}

// legacyS3Endpoint 把旧 S3 字段（s3.endpoint + s3.bucket + s3.pathStyle）
// 拼成新核心要求的完整 bucket URL（26.12.31+）。
function legacyS3Endpoint(raw) {
  const s3 = raw.s3 || {}
  const base = String(s3.endpoint || '').trim().replace(/\/+$/, '')
  const bucket = String(s3.bucket || '').trim()
  if (!base) return raw.endpoint || raw.remoteFolder || ''
  if (!bucket) return base
  try {
    const u = new URL(base)
    const pathStyle = s3.pathStyle === undefined ? true : !!s3.pathStyle
    if (pathStyle) {
      u.pathname = (u.pathname.replace(/\/+$/, '') + '/' + bucket)
      return u.toString().replace(/\/$/, '')
    }
    u.host = bucket + '.' + u.host
    return u.toString()
  } catch {
    return base
  }
}

function splitLines(v) {
  return String(v || '').split(/\r?\n/).map(s => s.trim()).filter(Boolean)
}

function toUint(v) {
  const n = Number(v)
  return Number.isFinite(n) && n > 0 ? Math.floor(n) : 0
}

// Int32Range（"16-32" / "0" / "-1"）的上界；冲突判断对齐 xray 的 To > 0。
function rangeUpper(v) {
  const s = String(v ?? '').trim()
  if (!s) return 0
  const m = s.match(/^(-?\d+)-(-?\d+)$/)
  if (m) return Math.max(Number(m[1]), Number(m[2]))
  const n = Number(s)
  return Number.isFinite(n) ? n : 0
}

// buildXdriveSettings 返回 { config, errors }。
// errors 里是 i18n key（挂在 xrayIn 段下），由调用方在保存前拦截。
export function buildXdriveSettings(form = {}) {
  const errors = []
  const f = form && typeof form === 'object' ? form : {}
  const cfg = {}

  const service = String(f.service || '').trim()
  if (!service) errors.push('xdriveServiceRequired')
  else if (!XDRIVE_SERVICES.includes(service)) errors.push('xdriveServiceInvalid')
  if (service) cfg.service = service

  const endpoint = String(f.endpoint || f.remoteFolder || '').trim()
  if (!endpoint) errors.push('xdriveEndpointRequired')
  else cfg.endpoint = endpoint

  const secrets = splitLines(f.secretsStr)
  if (service === 'google-drive') {
    if (secrets.length !== 3) errors.push('xdriveGoogleSecretsRequired')
  } else if (service === 's3') {
    if (secrets.length < 2 || secrets.length > 3) errors.push('xdriveS3SecretsRequired')
  } else if (service === 'db') {
    if (secrets.length < 1 || secrets.length > 2) errors.push('xdriveDbSecretsRequired')
  }
  if (secrets.length) cfg.secrets = secrets

  if (service === 's3') {
    if (!/^https?:\/\//i.test(endpoint)) errors.push('xdriveS3EndpointRequired')
    const s3 = f.s3 || {}
    const s3cfg = {}
    if (String(s3.region || '').trim()) s3cfg.region = String(s3.region).trim()
    if (String(s3.prefix || '').trim()) s3cfg.prefix = String(s3.prefix).trim()
    if (Object.keys(s3cfg).length) cfg.s3 = s3cfg
  }
  if (service === 'db') {
    const db = f.db || {}
    const dbcfg = {}
    if (String(db.prefix || '').trim()) dbcfg.prefix = String(db.prefix).trim()
    if (db.autoCreateTable === false) dbcfg.autoCreateTable = false
    for (const key of ['deleteBatchSize', 'prefetchCount', 'prefetchBytes', 'maxOpenConns', 'maxIdleConns']) {
      const n = toUint(db[key])
      if (n > 0) dbcfg[key] = n
    }
    if (db.disablePrefetch) dbcfg.disablePrefetch = true
    if (Object.keys(dbcfg).length) cfg.db = dbcfg
  }

  if (service === 'template') {
    const raw = String(f.templateStr || '').trim()
    if (!raw) {
      errors.push('xdriveTemplateRequired')
    } else {
      try {
        const parsed = JSON.parse(raw)
        if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
          errors.push('xdriveTemplateInvalid')
        } else {
          cfg.template = parsed
        }
      } catch {
        errors.push('xdriveTemplateInvalid')
      }
    }
  }

  for (const key of XDRIVE_UINT_FIELDS) {
    const n = toUint(f[key])
    if (n > 0) cfg[key] = n
  }

  const xm = f.xmux || {}
  const xmux = {}
  for (const key of ['maxConcurrency', 'maxConnections', 'cMaxReuseTimes', 'hMaxRequestTimes', 'hMaxReusableSecs']) {
    const s = String(xm[key] ?? '').trim()
    if (s && s !== '0') xmux[key] = s
  }
  const keepAlive = Number(xm.hKeepAlivePeriod)
  if (Number.isFinite(keepAlive) && keepAlive !== 0) xmux.hKeepAlivePeriod = Math.trunc(keepAlive)
  if (rangeUpper(xm.maxConcurrency) > 0 && rangeUpper(xm.maxConnections) > 0) {
    errors.push('xdriveXmuxConflict')
  }
  if (Object.keys(xmux).length) cfg.xmux = xmux

  return { config: cfg, errors }
}
