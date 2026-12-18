import { describe, it, expect } from 'vitest'
import {
  UTLS_FINGERPRINTS,
  defaultXdriveSettings,
  parseXdriveSettings,
  buildXdriveSettings,
} from '../../views/protocols/sections/xray/utils/xdrive.js'
import { validateXmcEntries } from '../../views/protocols/sections/xray/utils/finalmask.js'

describe('XDRIVE settings helpers', () => {
  it('builds google-drive settings from form fields', () => {
    const form = defaultXdriveSettings()
    form.service = 'google-drive'
    form.remoteFolder = 'folder-id'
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
      remoteFolder: 'folder-id',
      secrets: ['client-id', 'client-secret', 'refresh-token'],
      segmentBytes: 262144,
      flushIntervalMs: 20,
      concurrency: 8,
      xmux: { maxConnections: '4', hMaxReusableSecs: '1800-3000', hKeepAlivePeriod: 15 },
    })

    const back = parseXdriveSettings(config)
    expect(back.secretsStr).toBe('client-id\nclient-secret\nrefresh-token')
    expect(back.segmentBytes).toBe(262144)
    expect(back.xmux.maxConnections).toBe('4')
    expect(back.xmux.hMaxReusableSecs).toBe('1800-3000')
    expect(back.xmux.hKeepAlivePeriod).toBe(15)
  })

  it('serializes template and s3 objects', () => {
    const tpl = defaultXdriveSettings()
    tpl.service = 'template'
    tpl.remoteFolder = 'folder'
    tpl.templateStr = '{"auth":{"type":"none"}}'
    const built = buildXdriveSettings(tpl)
    expect(built.errors).toEqual([])
    expect(built.config.template).toEqual({ auth: { type: 'none' } })
    expect(built.config).not.toHaveProperty('s3')

    const s3 = defaultXdriveSettings()
    s3.service = 's3'
    s3.remoteFolder = 'prefix'
    s3.secretsStr = 'ak\nsk'
    s3.s3 = { endpoint: 'https://s3.example.com', region: 'us-east-1', bucket: 'bkt', pathStyle: false }
    const builtS3 = buildXdriveSettings(s3)
    expect(builtS3.errors).toEqual([])
    expect(builtS3.config.s3).toEqual({
      endpoint: 'https://s3.example.com', region: 'us-east-1', bucket: 'bkt', pathStyle: false,
    })
    expect(parseXdriveSettings(builtS3.config).s3.pathStyle).toBe(false)
  })

  it('reports validation errors', () => {
    const empty = buildXdriveSettings({ service: 'google-drive' })
    expect(empty.errors).toContain('xdriveRemoteFolderRequired')
    expect(empty.errors).toContain('xdriveGoogleSecretsRequired')

    const badTpl = buildXdriveSettings({ service: 'template', remoteFolder: 'f', templateStr: '[]' })
    expect(badTpl.errors).toContain('xdriveTemplateInvalid')

    const conflict = buildXdriveSettings({
      service: 'local',
      remoteFolder: '/tmp/x',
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
