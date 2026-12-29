<!-- source: LEGAL.md | locale: en | updated: 2026-12-29 -->
# Legal and Compliance Notes

> Languages: [简体中文](LEGAL.md) · English · [繁體中文](LEGAL.zh-TW.md) · [Русский](LEGAL.ru.md) · [日本語](LEGAL.ja.md) · [한국어](LEGAL.ko.md) · [Deutsch](LEGAL.de.md) · [Français](LEGAL.fr.md) · [Español](LEGAL.es.md) · [Português](LEGAL.pt.md) · [Türkçe](LEGAL.tr.md) · [Bahasa Indonesia](LEGAL.id.md) · [ไทย](LEGAL.th.md) · [Tiếng Việt](LEGAL.vi.md) · [العربية](LEGAL.ar.md) · [فارسی](LEGAL.fa.md)

> This document explains TERVION's license, commercial-use policy, third-party obligations, and the compliance points users should watch in their own jurisdictions.
>
> **This document is not legal advice.** Compliance depends on your deployment region, customers and operating model; consult a qualified local lawyer.
>
> *This translation is provided for convenience. If it differs from the Chinese original, the Chinese version prevails.*

## 1. Project license

TERVION is released under the **MIT + No Capture License (MITNC-1.1)** (source-available, not OSI open source); see [LICENSE](./LICENSE) for the full text.

```
Copyright (c) 2026 qist
SPDX-License-Identifier: LicenseRef-MITNC-1.1
```

The license grants MIT-style rights to use, copy, modify, merge, publish, distribute, sublicense and sell to everyone except Excluded Parties. An Excluded Party is an entity that trains or commissions a general-purpose or foundation AI model on publicly available third-party works and imposes an "Asymmetric Research Restriction" or "Asymmetric VIP Gating" on that model (including its Controlled Group, personnel acting for it, and intermediaries hosting or distributing the restricted model to the extent covered). No copyright, patent or other rights are granted to Excluded Parties, and all text-and-data-mining rights are expressly reserved; prospective rights resume automatically after 30 consecutive days of publicly verifiable cure.
## 2. Commercial use and commercial hosting: explicitly permitted

**Any individual or organization may use TERVION for commercial purposes, including:**

- self-hosting and internal deployment;
- paid proxy / node operation services;
- SaaS, hosting, managed operations and system integration for third parties;
- modification, customization and distribution (including with hardware or as part of a solution).

**Except for Excluded Parties, no additional authorization or license fee is required.**

The MITNC-1.1 terms apply:

- Redistributions and derivative works (including datasets, benchmarks and fine-tuned weights derived from the project) must retain the copyright notice, the full license text (including Sections 1 and 2) and the SPDX identifier; no license may be passed through to Excluded Parties.
- Third-party components (see section 3) remain under their own licenses and are not affected by the exclusion.
- No rights are granted to Excluded Parties, and all text-and-data-mining rights are reserved.
## 3. Third-party components and redistribution

The main third-party components and their licenses are listed in [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md).

Special notes:

- The current dependency tree does not link `github.com/sagernet/sing` or `sing-shadowsocks`. The only strong-copyleft source dependency is `github.com/juju/ratelimit` (LGPL-3.0 with a static-linking exception); retain its license notices and a source-access route when distributing binaries.
- At runtime the panel may download or invoke standalone programs such as Xray-core, sing-box and Caddy. These are **not distributed in this repository**, but if you ship them with your deliverables you must comply with their licenses (especially sing-box's GPL-3.0: provide its corresponding source). Hysteria2 and TUIC are protocols carried by sing-box, not standalone binaries.
- Bundled GeoIP/GeoSite data (GeoLite2, `geoip.dat`, `geosite.dat`) is subject to its own data licenses; verify the terms before commercial use.

## 4. Regional compliance and user responsibility

TERVION is **general-purpose software**: it does not provide any proxy or network service, ships no nodes, bandwidth or credentials, and collects no fees. Operations are the deployer's responsibility.

Deployers/operators must determine whether their business requires licenses, filings or security assessments in their jurisdiction, including but not limited to:

- **Mainland China**: value-added telecom business licenses (ICP/IDC/ISP, etc.), ICP filing, MLPS, cross-border data transfer security assessment, and obligations under the Cybersecurity Law, Data Security Law and Personal Information Protection Law. Do not use this software for purposes that violate local laws.
- **EU/UK**: GDPR / UK GDPR, ePrivacy, Digital Services Act (DSA) processor/controller obligations, logging and cookie compliance.
- **United States**: state privacy laws, encryption export controls (EAR) and sanctions screening.
- **Other regions**: local telecom, encrypted communications, content management, data localization and consumer protection rules.

Users agree not to use this software for:

- Activities that violate applicable law or export control/sanctions rules;
- Infringing intellectual property, privacy or other lawful rights;
- Distributing illegal content, network attacks, fraud or other criminal activity.

**Any legal liability arising from use or misuse of this software rests with the user.**

## 5. Data protection and privacy

The panel may store accounts, contact details, orders, payment callbacks, subscriptions, traffic statistics and sign-in/operation logs. As processor/controller, operators must:

- Provide users with a privacy policy and obtain necessary consent;
- Follow data minimization and set reasonable retention periods for logs and statistics (the project provides log cleanup policies that operators must configure);
- Support requests to access, correct and delete personal information;
- Apply access control and encryption to databases, backups, certificate private keys and payment credentials;
- Complete cross-border data transfer assessments when deploying across borders.

## 6. Disclaimer

This software is provided “as is” under MITNC-1.1, without any express or implied warranty, including but not limited to merchantability, fitness for a particular purpose and non-infringement. The copyright holder is not liable for direct, indirect, incidental or consequential damages arising from use of this software.
## 7. Contact

- Project: <https://github.com/qist/tervion>
- Commercial licensing / compliance questions: use the project Issues or the contact details published on the repository page.
