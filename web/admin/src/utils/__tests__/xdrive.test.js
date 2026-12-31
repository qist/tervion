import { describe, it, expect } from 'vitest'
import {
  UTLS_FINGERPRINTS,
  defaultXdriveSettings,
  parseXdriveSettings,
  buildXdriveSettings,
} from '../../views/protocols/sections/xray/utils/xdrive.js'
import { validateXmcEntries, validateTsudokuEntries, legacySudokuToTsudokuSettings } from '../../views/protocols/sections/xray/utils/finalmask.js'

describe('XDRIVE settings helpers', () => {
  it('builds google-drive settings from form fields', () => {
    const form = defaultXdriveSettings()
    form.service = 'google-drive'
    form.endpoint = 'folder-id'
    form.secretsStr = 'client-id\nclient-secret\nrefresh-token'
    form.segmentBytes = 262144
    form.flushIntervalMs = 20
    form.concurrency = 8
    form.xmux.maxConnections = '4'
    form.xmux.hMaxReusableSecs = '1800-3000'
    form.xmux.hKeepAlivePeriod = 15

    const { config, errors } = buildXdriveSettings(form)
    expect(errors).toEqual([])
    expect(config).toEqual({
      service: 'google-drive',
      endpoint: 'folder-id',
      secrets: ['client-id', 'client-secret', 'refresh-token'],
      segmentBytes: 262144,
      flushIntervalMs: 20,
      concurrency: 8,
      xmux: { maxConnections: '4', hMaxReusableSecs: '1800-3000', hKeepAlivePeriod: 15 },
    })

    const back = parseXdriveSettings(config)
    expect(back.endpoint).toBe('folder-id')
    expect(back.secretsStr).toBe('client-id\nclient-secret\nrefresh-token')
    expect(back.segmentBytes).toBe(262144)
    expect(back.xmux.maxConnections).toBe('4')
    expect(back.xmux.hMaxReusableSecs).toBe('1800-3000')
    expect(back.xmux.hKeepAlivePeriod).toBe(15)
  })

  it('serializes template and s3 objects', () => {
    const tpl = defaultXdriveSettings()
    tpl.service = 'template'
    tpl.endpoint = 'folder'
    tpl.templateStr = '{"auth":{"type":"none"}}'
    const built = buildXdriveSettings(tpl)
    expect(built.errors).toEqual([])
    expect(built.config.template).toEqual({ auth: { type: 'none' } })
    expect(built.config).not.toHaveProperty('s3')

    const s3 = defaultXdriveSettings()
    s3.service = 's3'
    s3.endpoint = 'https://bkt.s3.example.com'
    s3.secretsStr = 'ak\nsk'
    s3.s3 = { prefix: 'prefix', region: 'us-east-1' }
    const builtS3 = buildXdriveSettings(s3)
    expect(builtS3.errors).toEqual([])
    expect(builtS3.config.endpoint).toBe('https://bkt.s3.example.com')
    expect(builtS3.config.s3).toEqual({ prefix: 'prefix', region: 'us-east-1' })
    expect(parseXdriveSettings(builtS3.config).s3.prefix).toBe('prefix')

    const db = defaultXdriveSettings()
    db.service = 'db'
    db.endpoint = 'mysql://db.example.org/mydb/objects'
    db.secretsStr = 'user\npass'
    db.db.prefix = 'p1'
    db.db.maxOpenConns = 12
    const builtDb = buildXdriveSettings(db)
    expect(builtDb.errors).toEqual([])
    expect(builtDb.config.db).toEqual({ prefix: 'p1', maxOpenConns: 12 })
    // 旧版 S3 存储读取时转换为新 endpoint
    const legacy = parseXdriveSettings({
      service: 's3', remoteFolder: 'prefix-a',
      s3: { endpoint: 'https://s3.example.com', bucket: 'bkt', region: 'us-east-1', pathStyle: true },
    })
    expect(legacy.endpoint).toBe('https://s3.example.com/bkt')
    expect(legacy.s3.prefix).toBe('prefix-a')
  })

  it('reports validation errors', () => {
    const empty = buildXdriveSettings({ service: 'google-drive' })
    expect(empty.errors).toContain('xdriveEndpointRequired')
    expect(empty.errors).toContain('xdriveGoogleSecretsRequired')

    const badTpl = buildXdriveSettings({ service: 'template', endpoint: 'f', templateStr: '[]' })
    expect(badTpl.errors).toContain('xdriveTemplateInvalid')

    const conflict = buildXdriveSettings({
      service: 'local',
      endpoint: '/tmp/x',
      xmux: { maxConcurrency: '16-32', maxConnections: '4' },
    })
    expect(conflict.errors).toContain('xdriveXmuxConflict')
  })

  it('exposes the full xray uTLS preset list', () => {
    for (const fp of ['chrome', 'firefox', 'safari', 'ios', 'android', 'edge', '360', 'qq', 'random', 'randomized', 'randomizednoalpn', 'unsafe']) {
      expect(UTLS_FINGERPRINTS).toContain(fp)
    }
  })
})

describe('FinalMask tsudoku helpers', () => {
  it('maps legacy sudoku settings to tsudoku and validates UUID/paddingRate', () => {
    const mapped = legacySudokuToTsudokuSettings({ password: 'pw', ascii: 'prefer_entropy', paddingMin: 2, paddingMax: 7 })
    expect(mapped.lowEntropy).toBe(true)
    expect(mapped.paddingRate).toBeGreaterThan(0)
    expect(validateTsudokuEntries([{ type: 'tsudoku', settings: { password: '11111111-1111-1111-1111-111111111111', paddingRate: 0.1 } }])).toBe(true)
    expect(validateTsudokuEntries([{ type: 'tsudoku', settings: { password: 'pw', paddingRate: 0.1 } }])).toBe(false)
    expect(validateTsudokuEntries([{ type: 'tsudoku', settings: { password: '11111111-1111-1111-1111-111111111111', paddingRate: 2 } }])).toBe(false)
  })
})

describe('FinalMask xmc validation', () => {
  const validProfile = {
    username: 'Steve_01',
    uuid: '11111111-1111-1111-1111-111111111111',
    texturesValue: 'abc',
    texturesSignature: 'sig',
  }
  it('accepts a complete xmc entry', () => {
    expect(validateXmcEntries([{ type: 'xmc', settings: { password: 'pw', profiles: [validProfile] } }])).toBe(true)
    expect(validateXmcEntries([{ type: 'filter', settings: {} }])).toBe(true)
  })
  it('rejects missing password, invalid profile fields', () => {
    expect(validateXmcEntries([{ type: 'xmc', settings: { password: '', profiles: [validProfile] } }])).toBe(false)
    expect(validateXmcEntries([{ type: 'xmc', settings: { password: 'pw', profiles: [] } }])).toBe(false)
    expect(validateXmcEntries([{ type: 'xmc', settings: { password: 'pw', profiles: [{ ...validProfile, username: 'ab' }] } }])).toBe(false)
    expect(validateXmcEntries([{ type: 'xmc', settings: { password: 'pw', profiles: [{ ...validProfile, uuid: 'bad' }] } }])).toBe(false)
    expect(validateXmcEntries([{ type: 'xmc', settings: { password: 'pw', profiles: [{ ...validProfile, texturesSignature: '' }] } }])).toBe(false)
  })
})
