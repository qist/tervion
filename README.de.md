<!-- source: README.md | locale: de | updated: 2026-12-29 -->
# TERVION

> Sprachen: [简体中文](README.md) · [English](README.en.md) · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · Deutsch · [Français](README.fr.md) · [Español](README.es.md) · [Português](README.pt.md) · [Türkçe](README.tr.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

Proxy-Service-Betriebspanel (Panel + Agent + Kundenportal): Verwalten Sie Knoten und Agenten, eingehende und Abonnementzustellung, Pläne/Bestellungen/Zahlungen, Zertifikatsausstellung, Verkehrsabrechnung und Ratenbegrenzung von einem Ort aus.

## Dokumentation

- [docs/README.de.md](./docs/README.de.md) – Dokumentationsindex
- [docs/USER-GUIDE.de.md](./docs/USER-GUIDE.de.md) – Installations- und Betriebshandbuch
- [docs/node-tuning.de.md](./docs/node-tuning.de.md) — Kernel-Tuning und Härtung
- Entwicklungs- und Architekturdokumente sind intern und werden nicht mit diesem Repository verteilt

## Lizenz

Dieses Projekt wird unter der **MIT + No Capture License (MITNC-1.1)** (source-available, kein OSI-Open-Source) veröffentlicht; den vollständigen Text finden Sie unter [LICENSE](./LICENSE).

```
Copyright (c) 2026 qist
```

### Kommerzielle Nutzung und kommerzielles Hosting

**Jede Einzelperson oder Organisation kann dieses Projekt für kommerzielle Zwecke nutzen, einschließlich selbst gehosteter Vorgänge, kostenpflichtiger Dienste, SaaS/Hosting/verwalteter Vorgänge sowie Änderung oder Weiterverbreitung, ohne zusätzliche Autorisierung oder Lizenzgebühren, mit Ausnahme der unten definierten ausgeschlossenen Parteien.**

MITNC-1.1-Kernpunkte:

- MIT-artige Rechte zur Nutzung, Vervielfältigung, Änderung, Zusammenführung, Veröffentlichung, Verteilung, Unterlizenzierung und Veräußerung werden allen außer Excluded Parties gewährt. Eine Excluded Party ist eine Einrichtung, die ein allgemeines oder Basis-KI-Modell auf öffentlich verfügbaren Werken Dritter trainiert oder trainieren lässt und für dieses Modell eine „Asymmetrische Forschungsbeschränkung“ (Asymmetric Research Restriction) oder ein „Asymmetrisches VIP-Gating“ (Asymmetric VIP Gating) anwendet (einschließlich ihrer Controlled Group, der für sie handelnden Personen und der Vermittler, die das beschränkte Modell im erfassten Umfang hosten oder verbreiten); nach 30 aufeinanderfolgenden Tagen der Abstellung werden die Rechte für die Zukunft wiederhergestellt.
- Weiterverbreitungen und abgeleitete Werke (einschließlich aus dem Projekt abgeleiteter Datensätze, Benchmarks und fein abgestimmter Gewichte) müssen den Urheberrechtshinweis, den vollständigen Lizenztext (einschließlich der Abschnitte 1 und 2) und die SPDX-Kennung beibehalten; eine Lizenz darf nicht an Excluded Parties weitergegeben werden; die Rechte auf Text- und Data-Mining bleiben ausdrücklich vorbehalten.
- Komponenten Dritter (einschließlich `juju/ratelimit` unter LGPL-3.0, xray-core unter MPL-2.0 und der separaten `sing-box`-Binärdatei) unterliegen ihren eigenen Lizenzen und sind vom Ausschluss nicht betroffen (siehe [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).

Ausführliche Informationen und regionale Compliance-Hinweise finden Sie unter:

- [LEGAL.de.md](./LEGAL.de.md) – rechtliche Hinweise und Compliance-Hinweise
- [THIRD_PARTY_LICENSES.de.md](./THIRD_PARTY_LICENSES.de.md) – Komponenten und Lizenzen von Drittanbietern
> Hinweis: Der aktuelle Abhängigkeitsbaum enthält kein `sing` / `sing-shadowsocks`. Das separat verteilte `sing-box`-Programm steht unter GPL-3.0-or-later; wenn Sie es mitliefern, stellen Sie den entsprechenden Quellcode bereit (siehe [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).
