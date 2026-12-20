<!-- source: LEGAL.md | locale: de | updated: 2026-10-23 -->
# Rechtliche Hinweise und Compliance-Hinweise

> Diese Übersetzung dient nur der Orientierung. Bei Abweichungen ist der chinesische Originaltext maßgeblich.

> Sprachen: [简体中文](LEGAL.md) · [English](LEGAL.en.md) · [繁體中文](LEGAL.zh-TW.md) · [Русский](LEGAL.ru.md) · [日本語](LEGAL.ja.md) · [한국어](LEGAL.ko.md) · Deutsch · [Français](LEGAL.fr.md) · [Español](LEGAL.es.md) · [Português](LEGAL.pt.md) · [Türkçe](LEGAL.tr.md) · [Bahasa Indonesia](LEGAL.id.md) · [ไทย](LEGAL.th.md) · [Tiếng Việt](LEGAL.vi.md) · [العربية](LEGAL.ar.md) · [فارسی](LEGAL.fa.md)

> In diesem Dokument werden die Lizenz von TERVION, die Richtlinie zur kommerziellen Nutzung, die Verpflichtungen Dritter und die Compliance-Punkte erläutert, die Benutzer in ihren eigenen Gerichtsbarkeiten beachten sollten.
>
> **Dieses Dokument stellt keine Rechtsberatung dar.** Die Einhaltung hängt von Ihrer Bereitstellungsregion, Ihren Kunden und Ihrem Betriebsmodell ab. Konsultieren Sie einen qualifizierten Anwalt vor Ort.
>
> *Diese Übersetzung dient der Vereinfachung. Bei Abweichungen vom chinesischen Original gilt die chinesische Version.*

## 1. Projektlizenz

TERVION wird unter der **MIT + NO CLAUDE License (MITNC-1.0)** veröffentlicht; den vollständigen Text finden Sie unter [LICENSE](./LICENSE).

```
Copyright (c) 2026 qist
SPDX-License-Identifier: LicenseRef-MITNC-1.0
```

Die Lizenz gewährt MIT-artige Rechte zur Nutzung, Vervielfältigung, Änderung, Zusammenführung, Veröffentlichung, Verteilung, Unterlizenzierung und Veräußerung an alle außer Excluded Parties (Anthropic, PBC, verbundenen Unternehmen, Bevollmächtigten und automatisierten Systemen). Excluded Parties werden keine Urheberrechts-, Patent- oder sonstigen Rechte gewährt; alle Rechte zur Text- und Datenextraktion bleiben vorbehalten.
## 2. Kommerzielle Nutzung und kommerzielles Hosting: ausdrücklich erlaubt

**Jede Einzelperson oder Organisation kann TERVION für kommerzielle Zwecke nutzen, einschließlich:**

- Self-Hosting und interne Bereitstellung;
- kostenpflichtige Proxy-/Node-Dienste;
- SaaS, Hosting, verwaltete Vorgänge und Systemintegration gegen Entgelt;
- Änderung, Anpassung und Verteilung (auch mit Hardware oder als Gesamtlösung).

**Mit Ausnahme der Excluded Parties ist keine zusätzliche Genehmigung und keine Lizenzgebühr erforderlich.**

Zu beachten sind die Bedingungen von MITNC-1.0:

- Weiterverbreitung und abgeleitete Werke müssen Urheberrechts-, Lizenz- und Ausschlusshinweise bewahren; eine Weitergabe an Excluded Parties ist unzulässig.
- Komponenten Dritter (siehe Abschnitt 3) unterliegen weiterhin ihren eigenen Lizenzen und sind vom Ausschluss nicht betroffen.
- Excluded Parties werden keine Rechte gewährt; Rechte zur Text- und Datenextraktion bleiben vorbehalten.
## 3. Komponenten von Drittanbietern und Weiterverbreitung

Die wichtigsten Komponenten von Drittanbietern und ihre Lizenzen sind in [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.de.md) aufgeführt.

Besondere Hinweise:

- Der aktuelle Abhängigkeitsbaum verlinkt weder `github.com/sagernet/sing` noch `sing-shadowsocks`. Die einzige nennenswerte Strong-Copyleft-Quellabhängigkeit ist `github.com/juju/ratelimit` (LGPL-3.0 mit Ausnahme für statische Verknüpfung); bewahren Sie bei der Verteilung von Binärdateien dessen Lizenzhinweise und einen Quellcode-Zugangsweg auf.
- Zur Laufzeit kann das Panel eigenständige Programme wie Xray-core, sing-box und Caddy herunterladen oder aufrufen. Diese werden **nicht in diesem Repository verteilt**, aber wenn Sie sie mit Ihren Lieferungen versenden, müssen Sie deren Lizenzen einhalten (insbesondere sing-boxs GPL-3.0: Geben Sie die entsprechende Quelle an). Hysteria2 und TUIC sind Protokolle, die von sing-box getragen werden, keine eigenständigen Binärdateien.
- Gebündelte GeoIP-/GeoSite-Daten (GeoLite2, `geoip.dat`, `geosite.dat`) unterliegen eigenen Datenlizenzen; Überprüfen Sie die Bedingungen vor der kommerziellen Nutzung.

## 4. Regionale Compliance und Benutzerverantwortung

TERVION ist **Allzwecksoftware**: Sie stellt keinen Proxy oder Netzwerkdienst bereit, versendet keine Knoten, Bandbreite oder Anmeldeinformationen und erhebt keine Gebühren. Der Betrieb liegt in der Verantwortung des Bereitstellers.

Betreiber/Betreiber müssen feststellen, ob für ihr Unternehmen in ihrem Zuständigkeitsbereich Lizenzen, Einreichungen oder Sicherheitsbewertungen erforderlich sind, einschließlich, aber nicht beschränkt auf:

- **Festlandchina**: Mehrwertlizenzen für Telekommunikationsunternehmen (ICP/IDC/ISP usw.), ICP-Einreichung, MLPS, Sicherheitsbewertung der grenzüberschreitenden Datenübertragung sowie Verpflichtungen gemäß dem Cybersicherheitsgesetz, dem Datensicherheitsgesetz und dem Gesetz zum Schutz personenbezogener Daten. Verwenden Sie diese Software nicht für Zwecke, die gegen lokale Gesetze verstoßen.
- **EU/UK**: DSGVO/UK DSGVO, ePrivacy, Digital Services Act (DSA) Verarbeiter-/Controller-Pflichten, Protokollierung und Cookie-Compliance.
- **Vereinigte Staaten**: staatliche Datenschutzgesetze, Verschlüsselungsexportkontrollen (EAR) und Sanktionsprüfung.
- **Andere Regionen**: lokale Telekommunikation, verschlüsselte Kommunikation, Inhaltsverwaltung, Datenlokalisierung und Verbraucherschutzregeln.

Benutzer erklären sich damit einverstanden, diese Software nicht für Folgendes zu verwenden:

- Aktivitäten, die gegen geltendes Recht oder Exportkontroll-/Sanktionsvorschriften verstoßen;
- Verletzung des geistigen Eigentums, der Privatsphäre oder anderer gesetzlicher Rechte;
- Verbreitung illegaler Inhalte, Netzwerkangriffe, Betrug oder andere kriminelle Aktivitäten.

**Jede rechtliche Haftung, die sich aus der Nutzung oder dem Missbrauch dieser Software ergibt, liegt beim Benutzer.**

## 5. Datenschutz und Privatsphäre

Das Panel kann Konten, Kontaktdaten, Bestellungen, Zahlungsrückrufe, Abonnements, Verkehrsstatistiken und Anmelde-/Vorgangsprotokolle speichern. Als Auftragsverarbeiter/Verantwortlicher müssen Betreiber:

- Stellen Sie den Benutzern eine Datenschutzrichtlinie zur Verfügung und holen Sie die erforderliche Einwilligung ein.
- Befolgen Sie die Datenminimierung und legen Sie angemessene Aufbewahrungsfristen für Protokolle und Statistiken fest (das Projekt stellt Protokollbereinigungsrichtlinien bereit, die Betreiber konfigurieren müssen);
- Supportanfragen zum Zugriff, zur Korrektur und Löschung personenbezogener Daten;
- Wenden Sie Zugriffskontrolle und Verschlüsselung auf Datenbanken, Backups, private Schlüssel von Zertifikaten und Zahlungsanmeldeinformationen an.
- Führen Sie bei der grenzüberschreitenden Bereitstellung grenzüberschreitende Datenübertragungsbewertungen durch.

## 6. Haftungsausschluss

Diese Software wird nach MITNC-1.0 „wie besehen“ bereitgestellt, ohne jegliche ausdrückliche oder stillschweigende Garantie, einschließlich Marktgängigkeit, Eignung für einen bestimmten Zweck und Nichtverletzung. Der Urheberrechtsinhaber haftet nicht für direkte, indirekte, zufällige oder Folgeschäden, die sich aus der Nutzung dieser Software ergeben.
## 7. Kontakt

- Projekt: <https://github.com/qist/tervion>
- Fragen zur kommerziellen Lizenzierung/Compliance: Nutzen Sie die Projektprobleme oder die auf der Repository-Seite veröffentlichten Kontaktdaten.
