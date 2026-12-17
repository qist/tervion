import { describe, it, expect } from 'vitest'
import { ROLE_RANK, hasRole } from '../permission.js'

describe('permission utils', () => {
  it('keeps role ranks aligned with backend role order', () => {
    expect(ROLE_RANK.viewer).toBeLessThan(ROLE_RANK.operator)
    expect(ROLE_RANK.operator).toBeLessThan(ROLE_RANK.admin)
    expect(ROLE_RANK.admin).toBeLessThan(ROLE_RANK.super_admin)
  })

  it('allows roles at or above the required rank', () => {
    expect(hasRole('admin', 'admin')).toBe(true)
    expect(hasRole('admin', 'super_admin')).toBe(true)
    expect(hasRole('viewer', 'operator')).toBe(true)
    expect(hasRole(undefined, 'admin')).toBe(true)
  })

  it('denies lower or unknown roles (fail closed)', () => {
    expect(hasRole('admin', 'operator')).toBe(false)
    expect(hasRole('super_admin', 'viewer')).toBe(false)
    expect(hasRole('admin', '')).toBe(false)
    expect(hasRole('admin', 'unknown')).toBe(false)
    expect(hasRole('unknown', 'super_admin')).toBe(false)
  })
})
