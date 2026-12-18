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
