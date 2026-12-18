import { describe, it, expect } from 'vitest'
import {
  rewriteVlessEncRtt,
  vlessEncRttOf,
} from '../../views/protocols/sections/xray/utils/xrayInboundUtils.js'

const ENC_0RTT = 'mlkem768x25519plus.native.0rtt.zMfP19axGGW5nooaknK5HAoQI5Kcyqek8qlLyNNHJPM6W8yKErCoQygjzg'
const ENC_1RTT = 'mlkem768x25519plus.native.1rtt.zMfP19axGGW5nooaknK5HAoQI5Kcyqek8qlLyNNHJPM6W8yKErCoQygjzg'

describe('VLESS encryption RTT helpers', () => {
  it('rewrites only the handshake segment and keeps the key', () => {
    expect(rewriteVlessEncRtt(ENC_0RTT, '1rtt')).toBe(ENC_1RTT)
    expect(rewriteVlessEncRtt(ENC_1RTT, '0rtt')).toBe(ENC_0RTT)
  })

  it('detects mode from existing encryption string, defaulting to 1rtt', () => {
    expect(vlessEncRttOf(ENC_0RTT)).toBe('0rtt')
    expect(vlessEncRttOf(ENC_1RTT)).toBe('1rtt')
    expect(vlessEncRttOf('none')).toBe('1rtt')
    expect(vlessEncRttOf('')).toBe('1rtt')
  })

  it('leaves decryption and malformed values unchanged', () => {
    const dec = 'mlkem768x25519plus.native.600s.PHv3kVBTnSli_Rui3ePwrozIqXbMW5Kfqfr5D7ddUKNgPRFYmKY89C24JpkxwSAq48wjhdO9X8L1ONZr5h5r0A'
    expect(rewriteVlessEncRtt(dec, '1rtt')).toBe(dec)
    expect(rewriteVlessEncRtt('none', '1rtt')).toBe('none')
    expect(rewriteVlessEncRtt(ENC_0RTT, '2rtt')).toBe(ENC_0RTT)
  })
})
