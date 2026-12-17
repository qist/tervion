import { describe, it, expect } from 'vitest'
import {
  CURRENCIES,
  getCurrencyInfo,
  yuanToMinor,
  minorToYuan,
  formatAmount,
  getAmountStep,
} from '../currency.js'

describe('currency utils', () => {
  it('falls back to CNY for unknown currency codes', () => {
    expect(getCurrencyInfo('UNKNOWN').code).toBe('CNY')
  })

  it('converts decimal currencies between major and minor units', () => {
    expect(yuanToMinor(12.34, 'CNY')).toBe(1234)
    expect(yuanToMinor(12.345, 'USD')).toBe(1235)
    expect(minorToYuan(1234, 'CNY')).toBeCloseTo(12.34, 5)
    expect(getAmountStep('CNY')).toBeCloseTo(0.01, 5)
  })

  it('handles zero-decimal currencies without scaling', () => {
    expect(yuanToMinor(123.6, 'JPY')).toBe(124)
    expect(minorToYuan(123, 'JPY')).toBe(123)
    expect(getAmountStep('JPY')).toBe(1)
  })

  it('formats amounts with symbol and proper decimals', () => {
    expect(formatAmount(1050, 'CNY')).toBe('¥10.50')
    expect(formatAmount(100, 'JPY')).toBe('¥100')
  })

  it('has unique currency codes', () => {
    const codes = CURRENCIES.map(c => c.code)
    expect(new Set(codes).size).toBe(codes.length)
  })
})
