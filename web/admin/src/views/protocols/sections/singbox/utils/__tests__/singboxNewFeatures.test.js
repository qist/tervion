import { describe, it, expect } from 'vitest'
import {
  endpointDefaultsForType, buildEndpoint, parseEndpoint,
} from '../singboxEndpointBuild'
import { inboundDefaultsForType } from '../singboxDefaults'
import { buildInbound, parseInbound } from '../singboxBuild'
import { outboundDefaultsForType, buildOutbound, parseOutbound } from '../singboxBuildOutbound'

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
  it('round-trips protocol / http2_connect_mode / capsule flag / address', () => {
    const ep = endpointDefaultsForType('masque-client')
    ep.tag = 'mq-c-test'
    ep.server = 'masque.example.com'
    ep.protocol = 'connect-ip'
    ep.http2_connect_mode = 'plain'
    ep.capsule_include_context_id = false
    ep._addressStr = '192.0.2.2/32, 2001:db8::2/128'
    ep.address = ['192.0.2.2/32', '2001:db8::2/128']

    const cfg = buildEndpoint(ep)
    expect(cfg.protocol).toBe('connect-ip')
    expect(cfg.http2_connect_mode).toBe('plain')
    expect(cfg.capsule_include_context_id).toBe(false)
    expect(cfg.address).toEqual(['192.0.2.2/32', '2001:db8::2/128'])

    const back = parseEndpoint(cfg)
    expect(back.http2_connect_mode).toBe('plain')
    expect(back.capsule_include_context_id).toBe(false)
    expect(back._addressStr).toBe('192.0.2.2/32, 2001:db8::2/128')
  })

  it('omits unset capsule flag and empty address', () => {
    const ep = endpointDefaultsForType('masque-client')
    ep.tag = 'mq-c-default'
    ep.server = 'masque.example.com'
    const cfg = buildEndpoint(ep)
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
})
