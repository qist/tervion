<!-- source: README.md | locale: en | updated: 2026-12-29 -->
# TERVION

> Languages: [简体中文](README.md) · English · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Español](README.es.md) · [Português](README.pt.md) · [Türkçe](README.tr.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

Proxy service operations panel (Panel + Agent + client portal): manage nodes and Agents, inbound and subscription delivery, plans / orders / payments, certificate issuance, traffic accounting and rate limiting from one place.

## Screenshots

> Captured in a test environment; IPs, domains, e-mail addresses and node names have been redacted.

| Dashboard | Node management |
|:---:|:---:|
| [![Dashboard](./docs/screenshots/dashboard.png)](./docs/screenshots/dashboard.png) | [![Node management](./docs/screenshots/node-servers.png)](./docs/screenshots/node-servers.png) |

| Routing resources (direct domains) | Routing resources (global WAF rules) |
|:---:|:---:|
| [![Direct domains](./docs/screenshots/services-domains.png)](./docs/screenshots/services-domains.png) | [![Global WAF rules](./docs/screenshots/services-waf.png)](./docs/screenshots/services-waf.png) |

| Subscription center | Plan templates |
|:---:|:---:|
| [![Subscription center](./docs/screenshots/subscriptions.png)](./docs/screenshots/subscriptions.png) | [![Plan templates](./docs/screenshots/plans.png)](./docs/screenshots/plans.png) |

| Audit log | Runtime console |
|:---:|:---:|
| [![Audit log](./docs/screenshots/audit.png)](./docs/screenshots/audit.png) | [![Runtime console](./docs/screenshots/runtime.png)](./docs/screenshots/runtime.png) |

## Documentation

- [docs/README.en.md](./docs/README.en.md) — documentation index
- [docs/USER-GUIDE.en.md](./docs/USER-GUIDE.en.md) — installation and operations guide
- [docs/node-tuning.en.md](./docs/node-tuning.en.md) — kernel tuning and hardening
- Docs are available in 16 languages (简体中文, English, 繁體中文, …); start at `docs/README.md`
- Development and architecture documents are internal and are not distributed with this repository

## License

This project is released under the **MIT + No Capture License (MITNC-1.1)** (source-available, not OSI open source); see [LICENSE](./LICENSE) for the full text.

```
Copyright (c) 2026 qist
```

### Commercial use and commercial hosting

**Any individual or organization may use this project for commercial purposes, including self-hosted operations, paid services, SaaS / hosting / managed operations, and modification or redistribution, without additional authorization or license fees, except for the excluded parties described below.**

MITNC-1.1 key points:

- MIT-style rights to use, copy, modify, merge, publish, distribute, sublicense and sell are granted to everyone except Excluded Parties. An Excluded Party is an entity that trains or commissions a general-purpose or foundation AI model on publicly available third-party works and imposes an "Asymmetric Research Restriction" or "Asymmetric VIP Gating" on that model (including its Controlled Group, personnel acting for it, and intermediaries hosting or distributing the restricted model to the extent covered); rights resume prospectively after 30 consecutive days of cure.
- Redistributions and derivative works (including datasets, benchmarks and fine-tuned weights derived from the project) must retain the copyright notice, the full license text (including Sections 1 and 2) and the SPDX identifier; no license may be passed through to Excluded Parties; text-and-data-mining rights are expressly reserved.
- Third-party components (including LGPL-3.0 `juju/ratelimit`, MPL-2.0 xray-core and the standalone `sing-box` binary) remain under their own licenses and are not affected by the exclusion (see [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).

For full details and regional compliance notes, see:

- [LEGAL.en.md](./LEGAL.en.md) — legal and compliance notes
- [THIRD_PARTY_LICENSES.en.md](./THIRD_PARTY_LICENSES.en.md) — third-party components and licenses
> Note: the current dependency tree does not include `sing` / `sing-shadowsocks`. The separately distributed `sing-box` binary is GPL-3.0-or-later; if you ship it, provide its corresponding source (see [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).
