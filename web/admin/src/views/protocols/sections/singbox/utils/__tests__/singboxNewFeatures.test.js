import { describe, it, expect } from 'vitest'
import {
  endpointDefaultsForType, buildEndpoint, parseEndpoint,
} from '../singboxEndpointBuild'
import { inboundDefaultsForType } from '../singboxDefaults'
import { buildInbound, parseInbound } from '../singboxBuild'
import { outboundDefaultsForType, buildOutbound, parseOutbound } from '../singboxBuildOutbound'
import { buildEndpointMeta, buildTagOption, formatTagOption, tagOptionTag } from '../singboxTagOptions'

describe('ikev2-client endpoint', () => {
  it('builds and parses fields', () => {
    const ep = endpointDefaultsForType('ikev2-client')
    ep.tag = 'ik-c-test'
    ep.server = 'vpn.example.com'
    ep.pre_shared_key = 'secret'
    ep._ikeProposalsStr = 'aes256gcm16-prfsha384-ecp384, aes256gcm16-prfsha512-ecp521'
    ep._espProposalsStr = 'aes256gcm16-ecp384'
    ep.tcp_fallback = true
    ep.eap_tls.identity = 'user1'
    ep.client_certificate = '-----BEGIN CERTIFICATE-----\nABC\n-----END CERTIFICATE-----'

    const cfg = buildEndpoint(ep)
    expect(cfg.type).toBe('ikev2-client')
    expect(cfg.server).toBe('vpn.example.com')
    expect(cfg.server_port).toBe(500)
    expect(cfg.transport).toBe('udp')
    expect(cfg.nat_traversal_port).toBe(4500)
    expect(cfg.tcp_fallback).toBe(true)
    expect(cfg.ike_proposals).toEqual(['aes256gcm16-prfsha384-ecp384', 'aes256gcm16-prfsha512-ecp521'])
    expect(cfg.esp_proposals).toEqual(['aes256gcm16-ecp384'])
    expect(cfg.eap_tls).toEqual({ identity: 'user1' })
    expect(cfg.client_certificate).toHaveLength(1)
    expect(cfg).not.toHaveProperty('eap_tls.client_certificate')

    const back = parseEndpoint(cfg)
    expect(back.server_port).toBe(500)
    expect(back._ikeProposalsStr).toBe('aes256gcm16-prfsha384-ecp384, aes256gcm16-prfsha512-ecp521')
    expect(back.eap_tls.identity).toBe('user1')
    expect(back.client_certificate).toContain('BEGIN CERTIFICATE')

    const rebuilt = buildEndpoint({ ...back, tag: 'ik-c-test' })
    expect(rebuilt.ike_proposals).toEqual(['aes256gcm16-prfsha384-ecp384', 'aes256gcm16-prfsha512-ecp521'])
    expect(rebuilt.eap_tls).toEqual({ identity: 'user1' })
    expect(rebuilt.client_certificate).toHaveLength(1)
  })

  it('omits transport-specific fields', () => {
    const ep = endpointDefaultsForType('ikev2-client')
    ep.tag = 'ik-c-tcp'
    ep.server = 'vpn.example.com'
    ep.transport = 'tcp'
    ep.tcp_fallback = true
    const cfg = buildEndpoint(ep)
    expect(cfg.transport).toBe('tcp')
    expect(cfg).not.toHaveProperty('nat_traversal_port')
    expect(cfg).not.toHaveProperty('tcp_fallback')
  })
})

describe('ikev2-server endpoint', () => {
  it('uses standard IKE ports and builds server fields', () => {
    const ep = endpointDefaultsForType('ikev2-server', 45678)
    expect(ep.listen_port).toBe(500)
    expect(ep.nat_traversal_port).toBe(4500)
    ep.tag = 'ik-s-test'
    ep.certificate_path = '/etc/certs/server.crt'
    ep.key_path = '/etc/certs/server.key'
    ep._addressStr = '10.20.0.1/24, fd00::1/64'
    ep._advertiseRoutesStr = '0.0.0.0/0'
    ep._dnsStr = '10.20.0.2, fd00::2'
    ep._splitDnsDomainsStr = 'corp.example.com, lan'
    ep.users = [{ username: 'u1', password: 'p1' }]
    ep.tcp_encapsulation = true
    ep._certificateProviderStr = 'acme-provider'
    ep.eap_tls.client_certificate = '-----BEGIN CERTIFICATE-----'

    const cfg = buildEndpoint(ep)
    expect(cfg.listen_port).toBe(500)
    expect(cfg.nat_traversal_port).toBe(4500)
    expect(cfg.tcp_encapsulation).toBe(true)
    expect(cfg.tcp_port).toBe(4500)
    expect(cfg.address).toEqual(['10.20.0.1/24', 'fd00::1/64'])
    expect(cfg.advertise_routes).toEqual(['0.0.0.0/0'])
    expect(cfg.dns).toEqual(['10.20.0.2', 'fd00::2'])
    expect(cfg.split_dns_domains).toEqual(['corp.example.com', 'lan'])
    expect(cfg.users).toEqual([{ username: 'u1', password: 'p1' }])
    expect(cfg.certificate_path).toBe('/etc/certs/server.crt')
    expect(cfg.key_path).toBe('/etc/certs/server.key')
    expect(cfg.certificate_provider).toBe('acme-provider')
    expect(cfg.eap_tls).toEqual({ client_certificate: ['-----BEGIN CERTIFICATE-----'] })
    expect(cfg).not.toHaveProperty('tls')

    const back = parseEndpoint(cfg)
    expect(back.listen_port).toBe(500)
    expect(back._addressStr).toBe('10.20.0.1/24, fd00::1/64')
    expect(back._dnsStr).toBe('10.20.0.2, fd00::2')
    expect(back._splitDnsDomainsStr).toBe('corp.example.com, lan')
    expect(back._certificateProviderStr).toBe('acme-provider')
    expect(back.eap_tls.client_certificate).toContain('BEGIN CERTIFICATE')
  })

  it('parses JSON certificate_provider into object', () => {
    const ep = endpointDefaultsForType('ikev2-server')
    ep.tag = 'ik-s-obj'
    ep._certificateProviderStr = '{"type":"acme","domain":["vpn.example.com"]}'
    const cfg = buildEndpoint(ep)
    expect(cfg.certificate_provider).toEqual({ type: 'acme', domain: ['vpn.example.com'] })
  })
})

describe('masque-client 1.15 fields', () => {
  it('round-trips protocol / http2_connect_mode / disable_capsule_context_id / address', () => {
    const ep = endpointDefaultsForType('masque-client')
    ep.tag = 'mq-c-test'
    ep.server = 'masque.example.com'
    ep.protocol = 'connect-ip'
    ep.http2_connect_mode = 'plain'
    ep.disable_capsule_context_id = true
    ep._addressStr = '192.0.2.2/32, 2001:db8::2/128'
    ep.address = ['192.0.2.2/32', '2001:db8::2/128']

    const cfg = buildEndpoint(ep)
    expect(cfg.protocol).toBe('connect-ip')
    expect(cfg.http2_connect_mode).toBe('plain')
    expect(cfg.disable_capsule_context_id).toBe(true)
    expect(cfg).not.toHaveProperty('capsule_include_context_id')
    expect(cfg.address).toEqual(['192.0.2.2/32', '2001:db8::2/128'])

    const back = parseEndpoint(cfg)
    expect(back.http2_connect_mode).toBe('plain')
    expect(back.disable_capsule_context_id).toBe(true)
    expect(back._addressStr).toBe('192.0.2.2/32, 2001:db8::2/128')
  })

  it('converts legacy capsule_include_context_id without leaking it', () => {
    const ep = endpointDefaultsForType('masque-client')
    ep.tag = 'mq-c-legacy'
    ep.capsule_include_context_id = false
    const cfg = buildEndpoint(ep)
    expect(cfg.disable_capsule_context_id).toBe(true)
    expect(cfg).not.toHaveProperty('capsule_include_context_id')
    const back = parseEndpoint({ type: 'masque-client', capsule_include_context_id: false })
    expect(back.disable_capsule_context_id).toBe(true)
    expect(back).not.toHaveProperty('capsule_include_context_id')
  })

  it('omits unset capsule flag and empty address', () => {
    const ep = endpointDefaultsForType('masque-client')
    ep.tag = 'mq-c-default'
    ep.server = 'masque.example.com'
    const cfg = buildEndpoint(ep)
    expect(cfg).not.toHaveProperty('disable_capsule_context_id')
    expect(cfg).not.toHaveProperty('capsule_include_context_id')
    expect(cfg).not.toHaveProperty('address')
    expect(cfg).not.toHaveProperty('protocol')
    expect(cfg).not.toHaveProperty('http2_connect_mode')
  })
})

describe('tailcat inbound', () => {
  it('builds DERP options and dial fields without listen options', () => {
    const ib = inboundDefaultsForType('tailcat')
    expect(ib.listen_port).toBe(0)
    ib.tag = 'tc-in'
    ib.private_key = 'priv'
    ib.pre_shared_key = 'psk'
    ib.users = [{ name: 'client1', public_key: 'pub1' }]
    ib.derp_region = 302
    ib.derp_map_url = 'https://example.com/map.json'
    ib._httpClientStr = 'http-client-tag'
    ib.detour = 'direct'
    ib.bind_interface = 'eth0'
    ib.sniff = true

    const cfg = buildInbound(ib)
    expect(cfg.type).toBe('tailcat')
    expect(cfg.private_key).toBe('priv')
    expect(cfg.pre_shared_key).toBe('psk')
    expect(cfg.users).toEqual([{ public_key: 'pub1', name: 'client1' }])
    expect(cfg.derp_region).toBe(302)
    expect(cfg.derp_map_url).toBe('https://example.com/map.json')
    expect(cfg.http_client).toBe('http-client-tag')
    expect(cfg.detour).toBe('direct')
    expect(cfg.bind_interface).toBe('eth0')
    expect(cfg).not.toHaveProperty('listen')
    expect(cfg).not.toHaveProperty('listen_port')
    expect(cfg).not.toHaveProperty('sniff')
    expect(cfg).not.toHaveProperty('udp_timeout')
    expect(cfg).not.toHaveProperty('domain_strategy')
  })

  it('derp_servers conflicts with map / region / http_client', () => {
    const ib = inboundDefaultsForType('tailcat')
    ib.tag = 'tc-in-servers'
    ib.private_key = 'priv'
    ib._derpServersStr = '["derp1.example.com:443", {"host":"derp2.example.com","derp_port":443}]'
    const cfg = buildInbound(ib)
    expect(cfg.derp_servers).toHaveLength(2)
    expect(cfg).not.toHaveProperty('derp_region')
    expect(cfg).not.toHaveProperty('derp_map_url')
    expect(cfg).not.toHaveProperty('http_client')

    const back = parseInbound(cfg)
    expect(back._derpServersStr).toContain('derp1.example.com:443')
  })
})

describe('tailcat outbound', () => {
  it('builds DERP fields without server/server_port', () => {
    const ob = outboundDefaultsForType('tailcat')
    expect(ob).not.toHaveProperty('server')
    expect(ob).not.toHaveProperty('server_port')
    expect(ob.derp_region).toBe(301)
    ob.tag = 'tc-out'
    ob.private_key = 'priv'
    ob.server_public_key = 'spub'
    ob.server_disco_key = 'sdisco'
    ob.pre_shared_key = 'psk'
    ob.detour = 'direct'

    const cfg = buildOutbound(ob)
    expect(cfg.type).toBe('tailcat')
    expect(cfg.server_public_key).toBe('spub')
    expect(cfg.server_disco_key).toBe('sdisco')
    expect(cfg.pre_shared_key).toBe('psk')
    expect(cfg.derp_region).toBe(301)
    expect(cfg.detour).toBe('direct')
    expect(cfg).not.toHaveProperty('server')
    expect(cfg).not.toHaveProperty('server_port')

    const back = parseOutbound(cfg)
    expect(back.server_public_key).toBe('spub')
    expect(back.derp_region).toBe(301)
  })

  it('uses derp_servers from JSON text when present', () => {
    const ob = outboundDefaultsForType('tailcat')
    ob.tag = 'tc-out-servers'
    ob._derpServersStr = '["derp.example.com"]'
    const cfg = buildOutbound(ob)
    expect(cfg.derp_servers).toEqual(['derp.example.com'])
    expect(cfg).not.toHaveProperty('derp_region')
  })

  it('accepts beta.5 derp_servers object format', () => {
    const ob = outboundDefaultsForType('tailcat')
    ob.tag = 'tc-out-b5'
    ob._derpServersStr = '[{"server":"derp.example.com","server_port":443,"stun_port":3478,"tls":{"enabled":true}}]'
    const cfg = buildOutbound(ob)
    expect(cfg.derp_servers[0].server).toBe('derp.example.com')
    expect(cfg.derp_servers[0].tls.enabled).toBe(true)
    const back = parseOutbound(cfg)
    expect(back._derpServersStr).toContain('"server": "derp.example.com"')
  })
})

describe('1.15.0-beta.x normalized fields', () => {
  it('naive outbound uses connection_receive_window and reads legacy quic window', () => {
    const ob = outboundDefaultsForType('naive')
    ob.tag = 'nv-b4'
    ob.quic = true
    ob.connection_receive_window = '20MB'
    const cfg = buildOutbound(ob)
    expect(cfg.connection_receive_window).toBe('20MB')
    expect(cfg).not.toHaveProperty('quic_session_receive_window')

    const back = parseOutbound({ type: 'naive', quic: true, quic_session_receive_window: '8MB' })
    expect(back.connection_receive_window).toBe('8MB')
  })

  it('outbound TLS fragment uses segment/disorder/record strings', () => {
    const ob = outboundDefaultsForType('vless')
    ob.tag = 'vless-b2'
    ob._tlsEnabled = true
    ob._tlsFragment = 'disorder'
    const cfg = buildOutbound(ob)
    expect(cfg.tls.fragment).toBe('disorder')
    expect(cfg.tls).not.toHaveProperty('record_fragment')

    const back = parseOutbound({ type: 'vless', tls: { record_fragment: true } })
    expect(back._tlsFragment).toBe('record')
  })

  it('wireguard peer tag is preserved', () => {
    const ep = endpointDefaultsForType('wireguard')
    ep.tag = 'wg-b5'
    ep.peers = [{ public_key: 'pub', tag: 'peer-b', _allowedIPsStr: '10.0.0.0/8' }]
    const cfg = buildEndpoint(ep)
    expect(cfg.peers[0].tag).toBe('peer-b')
    expect(parseEndpoint(cfg).peers[0].tag).toBe('peer-b')
  })
})

describe('tailscale 1.15.0-beta.5 fields', () => {
  it('round-trips DERP options, dialers and on_demand', () => {
    const ep = endpointDefaultsForType('tailscale')
    ep.tag = 'ts-b5'
    ep._derpServersStr = '[{"server":"derp.example.com","server_port":443,"stun_port":3478,"tls":{"enabled":true}}]'
    ep.disable_control_derp_servers = true
    ep.derp_dialer.detour = 'proxy'
    ep.derp_dialer._networkType = 'tcp, udp'
    ep.wireguard_dialer.bind_interface = 'eth0'
    ep.wireguard_dialer.routing_mark = 100
    ep.on_demand = true

    const cfg = buildEndpoint(ep)
    expect(cfg.derp_servers).toHaveLength(1)
    expect(cfg.derp_servers[0].server).toBe('derp.example.com')
    expect(cfg.derp_servers[0].tls.enabled).toBe(true)
    expect(cfg.disable_control_derp_servers).toBe(true)
    expect(cfg.derp_dialer).toEqual({ detour: 'proxy', network_type: ['tcp', 'udp'] })
    expect(cfg.wireguard_dialer).toEqual({ bind_interface: 'eth0', routing_mark: 100 })
    expect(cfg.on_demand).toBe(true)
    expect(cfg).not.toHaveProperty('derp_region')

    const back = parseEndpoint(cfg)
    expect(back._derpServersStr).toContain('"server": "derp.example.com"')
    expect(back.disable_control_derp_servers).toBe(true)
    expect(back.derp_dialer.detour).toBe('proxy')
    expect(back.derp_dialer._networkType).toBe('tcp, udp')
    expect(back.wireguard_dialer.bind_interface).toBe('eth0')
    expect(back.wireguard_dialer.routing_mark).toBe(100)
    expect(back.on_demand).toBe(true)

    const rebuilt = buildEndpoint(back)
    expect(rebuilt.derp_servers).toHaveLength(1)
    expect(rebuilt.derp_dialer).toEqual({ detour: 'proxy', network_type: ['tcp', 'udp'] })
    expect(rebuilt.wireguard_dialer).toEqual({ bind_interface: 'eth0', routing_mark: 100 })
  })

  it('derp_region conflicts with derp_servers and disable flag', () => {
    const ep = endpointDefaultsForType('tailscale')
    ep.tag = 'ts-region'
    ep.derp_region = 301
    ep.disable_control_derp_servers = true
    let cfg = buildEndpoint(ep)
    expect(cfg.derp_region).toBe(301)
    expect(cfg).not.toHaveProperty('derp_servers')
    expect(cfg).not.toHaveProperty('disable_control_derp_servers')

    ep._derpServersStr = '["derp.example.com"]'
    cfg = buildEndpoint(ep)
    expect(cfg.derp_servers).toEqual(['derp.example.com'])
    expect(cfg).not.toHaveProperty('derp_region')
    expect(cfg.disable_control_derp_servers).toBe(true)
  })

  it('omits unset DERP fields and empty dialers', () => {
    const ep = endpointDefaultsForType('tailscale')
    ep.tag = 'ts-empty'
    const cfg = buildEndpoint(ep)
    expect(cfg).not.toHaveProperty('derp_region')
    expect(cfg).not.toHaveProperty('derp_servers')
    expect(cfg).not.toHaveProperty('disable_control_derp_servers')
    expect(cfg).not.toHaveProperty('derp_dialer')
    expect(cfg).not.toHaveProperty('wireguard_dialer')
  })

  it('preserves Tag Options object in endpoint dialer detour', () => {
    const ep = endpointDefaultsForType('tailscale')
    ep.tag = 'ts-dialer'
    ep.derp_dialer.detour = { tag: 'wg-hub', peer: 'peer-a' }
    const cfg = buildEndpoint(ep)
    expect(cfg.derp_dialer.detour).toEqual({ tag: 'wg-hub', peer: 'peer-a' })
    const back = parseEndpoint(cfg)
    expect(back.derp_dialer.detour).toEqual({ tag: 'wg-hub', peer: 'peer-a' })
    expect(buildEndpoint(back).derp_dialer.detour).toEqual({ tag: 'wg-hub', peer: 'peer-a' })
  })
})

describe('sing-box 1.15.0-beta.5 Tag Options references', () => {
  it('round-trips selector/urltest outbounds and default objects', () => {
    const ob = outboundDefaultsForType('selector')
    ob.tag = 'sel'
    const members = [
      { tag: 'ts-exit', exit_node: '100.64.0.1' },
      { tag: 'wg-peer', peer: 'peer-a' },
      'direct',
    ]
    ob._outbounds = members
    ob.default = { tag: 'wg-peer', peer: 'peer-a' }
    const cfg = buildOutbound(ob)
    expect(cfg.outbounds).toEqual(members)
    expect(cfg.default).toEqual({ tag: 'wg-peer', peer: 'peer-a' })

    const parsed = parseOutbound(cfg)
    expect(parsed._outbounds).toEqual(members)
    expect(parsed._outboundsStr).toBe('ts-exit, wg-peer, direct')
    expect(parsed.default).toEqual({ tag: 'wg-peer', peer: 'peer-a' })

    const rebuilt = buildOutbound(parsed)
    expect(rebuilt.outbounds).toEqual(members)
    expect(rebuilt.default).toEqual({ tag: 'wg-peer', peer: 'peer-a' })
  })

  it('keeps legacy _outboundsStr building compatible', () => {
    const ob = outboundDefaultsForType('urltest')
    ob.tag = 'auto'
    ob._outboundsStr = 'a, b'
    expect(buildOutbound(ob).outbounds).toEqual(['a', 'b'])
  })

  it('builds/parses tag options with endpoint capabilities', () => {
    const meta = buildEndpointMeta([
      { tag: 'ts1', endpoint_type: 'tailscale', config_json: JSON.stringify({ peers: [] }) },
      { tag: 'wg1', endpoint_type: 'wireguard', config_json: JSON.stringify({ peers: [{ tag: 'peer-a' }, { tag: 'peer-b' }, {}] }) },
      { tag: 'off', endpoint_type: 'wireguard', enabled: false, config_json: JSON.stringify({ peers: [{ tag: 'x' }] }) },
    ])
    expect(meta.ts1).toEqual({ type: 'tailscale', peers: [] })
    expect(meta.wg1).toEqual({ type: 'wireguard', peers: ['peer-a', 'peer-b'] })
    expect(meta.off).toBeUndefined()

    expect(tagOptionTag('ts1')).toBe('ts1')
    expect(tagOptionTag({ tag: 'ts1', exit_node: 'exit-a' })).toBe('ts1')
    expect(formatTagOption({ tag: 'wg1', peer: 'peer-a' })).toBe('wg1 (peer=peer-a)')

    expect(buildTagOption('ts1', { exit_node: '100.64.0.1' }, meta.ts1))
      .toEqual({ tag: 'ts1', exit_node: '100.64.0.1' })
    expect(buildTagOption('ts1', { exit_node: 'exit-a', peer: 'peer-a' }, meta.ts1))
      .toEqual({ tag: 'ts1', exit_node: 'exit-a' })
    expect(buildTagOption('wg1', { exit_node: 'exit-a', peer: 'peer-a' }, meta.wg1))
      .toEqual({ tag: 'wg1', peer: 'peer-a' })
    expect(buildTagOption('wg1', { peer: '' }, meta.wg1)).toBe('wg1')
    expect(buildTagOption('direct', { peer: 'peer-a' }, { type: '', peers: [] })).toBe('direct')
    expect(buildTagOption('', { exit_node: 'x' }, meta.ts1)).toBe('')
    // 元数据未知（订阅模板）时保留已有选项
    expect(buildTagOption('custom', { exit_node: 'exit-x' }, null))
      .toEqual({ tag: 'custom', exit_node: 'exit-x' })
  })

  it('preserves nested inbound handshake detour objects', () => {
    const ib = inboundDefaultsForType('shadowtls')
    ib.tag = 'st'
    ib._shadowtlsHandshakeServer = 'example.com'
    ib._shadowtlsHandshakeDetour = { tag: 'wg1', peer: 'peer-a' }
    const cfg = buildInbound(ib)
    expect(cfg.handshake.detour).toEqual({ tag: 'wg1', peer: 'peer-a' })
    const back = parseInbound(cfg)
    expect(back._shadowtlsHandshakeDetour).toEqual({ tag: 'wg1', peer: 'peer-a' })
    expect(buildInbound(back).handshake.detour).toEqual({ tag: 'wg1', peer: 'peer-a' })
  })
})

describe('sstp endpoints (1.15.0-beta.2)', () => {
  it('builds and parses sstp-client', () => {
    const ep = endpointDefaultsForType('sstp-client')
    ep.tag = 'ss-c-test'
    ep.server = 'vpn.example.com'
    ep.username = 'u1'
    ep.password = 'p1'
    ep._authMethodsStr = 'mschapv2, eap-mschapv2'
    ep.mppe = true
    ep.tls_enabled = true
    ep.tls_server_name = 'sstp.example.com'
    ep.eap_tls.server_name = 'radius.example.com'
    ep.eap_tls.client_certificate = '-----BEGIN CERTIFICATE-----\nABC\n-----END CERTIFICATE-----'
    const cfg = buildEndpoint(ep)
    expect(cfg.type).toBe('sstp-client')
    expect(cfg.server).toBe('vpn.example.com')
    expect(cfg.auth_methods).toEqual(['mschapv2', 'eap-mschapv2'])
    expect(cfg.mppe).toBe(true)
    expect(cfg.tls).toMatchObject({ enabled: true, server_name: 'sstp.example.com' })
    expect(cfg.eap_tls.server_name).toBe('radius.example.com')
    expect(cfg.eap_tls.client_certificate).toHaveLength(1)
    const back = parseEndpoint(cfg)
    expect(back._authMethodsStr).toBe('mschapv2, eap-mschapv2')
    expect(back.eap_tls.server_name).toBe('radius.example.com')
    expect(buildEndpoint(back).auth_methods).toEqual(['mschapv2', 'eap-mschapv2'])
  })

  it('builds and parses sstp-server', () => {
    const ep = endpointDefaultsForType('sstp-server', 4443)
    expect(ep.listen_port).toBe(4443)
    ep.tag = 'ss-s-test'
    ep._addressStr = '10.10.0.1/24'
    ep._advertiseRoutesStr = '0.0.0.0/0'
    ep._dnsStr = '1.1.1.1'
    ep._winsStr = '10.10.0.2'
    ep.users = [{ username: 'u1', password: 'p1', _addressStr: '10.10.0.10/32' }]
    ep.tls_certificate_path = '/etc/certs/s.crt'
    ep.tls_key_path = '/etc/certs/s.key'
    const cfg = buildEndpoint(ep)
    expect(cfg.type).toBe('sstp-server')
    expect(cfg.address).toEqual(['10.10.0.1/24'])
    expect(cfg.advertise_routes).toEqual(['0.0.0.0/0'])
    expect(cfg.dns).toEqual(['1.1.1.1'])
    expect(cfg.wins).toEqual(['10.10.0.2'])
    expect(cfg.users).toEqual([{ username: 'u1', password: 'p1', address: ['10.10.0.10/32'] }])
    expect(cfg.tls).toMatchObject({ enabled: true, certificate_path: '/etc/certs/s.crt', key_path: '/etc/certs/s.key' })
    const back = parseEndpoint(cfg)
    expect(back.users[0]._addressStr).toBe('10.10.0.10/32')
    expect(back.tls_key_path).toBe('/etc/certs/s.key')
  })
})
