// FinalMask 条目校验（目前只覆盖 xmc，因为 xray 对它的字段格式要求严格）。
const XMC_USERNAME_RE = /^[A-Za-z0-9_]{3,16}$/
const UUID_RE = /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/

export function validateXmcEntries(entries) {
  for (const entry of entries || []) {
    if (!entry || entry.type !== 'xmc') continue
    const s = entry.settings || {}
    if (!s.password) return false
    const profiles = (s.profiles || []).filter(p => p && (String(p.username || '').trim() || String(p.uuid || '').trim()))
    if (!profiles.length) return false
    for (const p of profiles) {
      if (!XMC_USERNAME_RE.test(String(p.username || '').trim())) return false
      if (!UUID_RE.test(String(p.uuid || '').trim())) return false
      if (!String(p.texturesValue || '').trim() || !String(p.texturesSignature || '').trim()) return false
    }
  }
  return true
}

// tsudoku 是 Xray 26.12.31 起替换 sudoku 的 finalmask（sudoku 已移除）。
// 密码必须是 UUID；paddingRate 0..1；lowEntropy 对应旧 ascii=prefer_entropy。
export function genUuid() {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0
    const v = c === 'x' ? r : (r & 0x3) | 0x8
    return v.toString(16)
  })
}

export function newTsudokuSettings() {
  return { password: genUuid(), paddingRate: 0.1, lowEntropy: false }
}

// 解析旧 sudoku 存档（数据库里存量配置）：转成 tsudoku 表单字段，
// 后端渲染时会把非 UUID 密码确定性映射为 UUID，因此两端仍能匹配。
export function legacySudokuToTsudokuSettings(s = {}) {
  const minV = Number(s.paddingMin || s.padding_min || 0) || 0
  const maxV = Number(s.paddingMax || s.padding_max || 0) || 0
  let rate = Number(s.paddingRate)
  if (!Number.isFinite(rate)) rate = minV || maxV ? (minV + maxV) / 2 / 64 : 0
  rate = Math.min(1, Math.max(0, rate))
  const ascii = String(s.ascii || '').toLowerCase()
  const lowEntropy = s.lowEntropy !== undefined ? !!s.lowEntropy : ascii.includes('entropy')
  return { password: s.password || genUuid(), paddingRate: rate, lowEntropy }
}

export function validateTsudokuEntries(entries) {
  for (const entry of entries || []) {
    if (!entry || entry.type !== 'tsudoku') continue
    const s = entry.settings || {}
    if (!UUID_RE.test(String(s.password || '').trim())) return false
    const rate = Number(s.paddingRate)
    if (!Number.isFinite(rate) || rate < 0 || rate > 1) return false
  }
  return true
}
