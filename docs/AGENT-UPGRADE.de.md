<!-- source: AGENT-UPGRADE.md | locale: de | updated: 2026-12-14 -->
# TERVION Agent Upgrade-Anleitung

> Sprachen: [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · Deutsch · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> Diese Anleitung richtet sich an Betreiber, die den Agent über das Panel aktualisieren. Der Schwerpunkt liegt auf anderen Plattformen als linux/amd64 und linux/arm64 sowie darauf, den Agent selbst zu erstellen. Offizielle Versionen enthalten nur die Binärdateien linux/amd64 und linux/arm64. Andere Plattformen müssen von Ihnen erstellt und vertrieben werden.

## Kürzester Weg (selbstgebaute, nicht offizielle Plattform)

```bash
# 1) Build (choose a version; it must match the version in the request below)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# 2) Host on the panel host or a GitHub Release, then compute the checksum
sha256sum tervion-agent-linux-arm

# 3) Push through the panel API (see 3.5 for how to get TOKEN)
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'
```

Die detaillierten Einschränkungen (Host-Zulassungsliste, Versionsbestätigung, Rollback) finden Sie in Abschnitt 3.

---

## 1. Überprüfen Sie die Plattform und die verfügbaren Methoden

Der Agent meldet `GOOS` / `GOARCH` in seinem Heartbeat und das Panel wählt das Upgrade-Paket basierend auf diesen Werten aus. Führen Sie auf dem Knoten Folgendes aus:

```bash
uname -s -m
```

Das Panel protokolliert die Plattform, die es beim Pushen eines Updates tatsächlich verwendet:

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| Plattform | Offizielles Release-Asset | Panel-lokale Binärdatei | Benutzerdefinierte URL | Manueller Austausch |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| Andere linux GOARCH (arm, 386, riscv64, loong64, ppc64le, s390x, …) | ❌ | ❌ (Download-Endpunkt eingeschränkt) | ✅ | ✅ |
| darwin/amd64, darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd und andere Unix | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> Warum die Panel-lokale Verteilung begrenzt ist: Der Panel-Endpunkt `/api/v1/agent/download` akzeptiert nur `os=linux` mit `arch=amd64|arm64` und stellt nur ELF-Dateien bereit. Selbst wenn `tervion-agent-linux-arm` im Verzeichnis abgelegt wird, gibt der Endpunkt `400 unsupported os/arch` zurück. Für andere Plattformen verwenden Sie den benutzerdefinierten URL-Ablauf in Abschnitt 3 oder den manuellen Austausch in Abschnitt 5.
>
> Der Agent kann derzeit auch nicht für Windows überkompiliert werden (einiger plattformspezifischer Code ist nicht angepasst), sodass Windows als nicht unterstützt markiert ist.

---

## 2. Methode 1: Upgrade über die Panel-Benutzeroberfläche (offiziell linux/amd64, linux/arm64)

### 2.1 Voraussetzungen

- Der Knoten ist im Panel online.
- Entweder:
 - Das Panel verfügt über eine lokale Agent-Binärdatei für die Plattform des Knotens (siehe Abschnitt 4); oder
 - Das Panel kann GitHub-Releases erreichen (oder Sie haben unter Systemeinstellungen → GitHub-Beschleunigung einen Arbeitskanal konfiguriert).

### 2.2 Schritte

1. Öffnen Sie die Knotenverwaltung und dann die Details des Zielknotens.
2. Überprüfen Sie auf der Agent-Update-Karte die aktuelle Agent-Version.
3. Wählen Sie eine Quelle:
 - Update vom Panel: Verwendet die Panel-lokale Binärdatei (die lokale Panel-Version wird daneben angezeigt).
 - Update von GitHub: Wählen Sie eine Version aus (das Panel löst das `tervion-agent-{os}-{arch}`-Asset für die Plattform des Knotens auf).
4. Klicken Sie auf „Aktualisieren“. Der Agent lädt das Paket herunter, überprüft SHA-256, sichert die aktuelle Binärdatei als `<binary>.bak` und startet sich selbst neu.
5. Warten Sie, bis der Agent die Verbindung wiederhergestellt hat. Kerne/Proxys, die bereits auf dem Knoten ausgeführt werden, werden nicht recycelt (die systemd-Einheit verwendet `KillMode=process`).
6. Die aktuelle Agent-Version wechselt zur Zielversion, wenn das Update abgeschlossen ist.

### 2.3 Batch-Upgrade

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: Jeder Knoten löst das offizielle Asset für sein eigenes Betriebssystem/Architektur auf.
- `source=panel`: Verwendet die Panel-lokalen Binärdateien.
- Übergeben Sie `download_url` nicht an den Batch-Endpunkt: Ein URL wird für jeden Knoten verwendet und passt nur zu Clustern, bei denen alle Knoten dieselbe Plattform nutzen.

---

## 3. Methode 2: Den Agent selbst bauen und durch das Panel schieben (empfohlen für andere Plattformen)

Das `update-agent` API des Panels akzeptiert ein explizites `download_url` + `checksum`, sodass jede Plattform, die Sie erstellen und hosten können, über das Panel aktualisiert werden kann.

### 3.1 Aufbau

Beispiel für linux/arm (armv7):

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` entspricht dem Agent-Build im Repository-Makefile.
- Für linux/arm64 verwenden Sie `GOARCH=arm64`; für linux/386 verwenden Sie `GOARCH=386` usw.
- macOS: `GOOS=darwin GOARCH=arm64` (die Agent-Builds, aber nur Linux-Funktionen wie Firewall, Ratenbegrenzung und Kernverwaltung sind nicht verfügbar; die Ausführung ist nicht offiziell validiert).
- Sie müssen die Versionszeichenfolge kontrollieren: Ohne `-X ...Version=` meldet die Binärdatei die im Repository eingebettete Version (siehe `internal/constants/version`). Fügen Sie ein Suffix für benutzerdefinierte Builds hinzu, um eine Kollision mit der aktuellen Version des Knotens zu vermeiden.

### 3.2 Die Version muss mit der Panelanfrage übereinstimmen

Das Panel verwendet den `version` in der Anfrage als Zielversion und bestätigt den Erfolg dann anhand der Version, die der neue Agent nach der erneuten Verbindung meldet. Deshalb:

- Die Anforderung `version` muss dem `version=`-Wert im Startprotokoll der neuen Binärdatei entsprechen:

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- Wenn die Zielversion mit der aktuellen Version des Knotens übereinstimmt, lehnt das Panel den Push ab: `server N already on version ...`.
- Verwenden Sie für benutzerdefinierte Builds `-ldflags "-X ...Version=v1.1.2+custom.1"` und senden Sie `v1.1.2+custom.1` in der Anfrage. Dies erzwingt sowohl den Push als auch die Bestätigung durch das Panel.

### 3.3 Hosten Sie die Binärdatei (der Knoten muss sie von einem zugelassenen Host herunterladen können)

Der Agent lädt nur Updates herunter von:

- Die eigenen Hosts des Panels: `panel.host`, `panel.public_host`, `panel.grpc_host` (siehe `/opt/tervion-agent/config.yaml` auf dem Knoten).
- Loopback-Adressen (lokale Tests).
- GitHub-Hosts (HTTPS erforderlich): `github.com`, `api.github.com`, `objects.githubusercontent.com`, `raw.githubusercontent.com`, `codeload.github.com`, `release-assets.githubusercontent.com`.

Jeder andere Drittanbieter-Host wird abgelehnt:

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> Verwenden Sie eine GitHub-Beschleunigung URL (z. B. `https://gh-proxy.com/https://github.com/...`) nicht direkt als `download_url`: Der Host befindet sich nicht in der Zulassungsliste. Verwenden Sie das Original `https://github.com/...` URL; Der Agent schreibt es gemäß seinen eigenen GitHub-Beschleunigungseinstellungen neu.

Zwei gängige Hosting-Optionen:

A. GitHub-Version (empfohlen für Knoten, die GitHub erreichen können)

Erstellen Sie ein Release in einem beliebigen öffentlichen Repository, laden Sie die Binärdatei und eine passende `.sha256`-Datei hoch und verwenden Sie den Asset-Download URL (nicht die Release-Seite URL):

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

B. Derselbe Host wie das Panel

Stellen Sie die Datei vom selben Host wie `panel.host` / `public_host` / `grpc_host` in der Agent-Konfiguration bereit. Für einen Schnelltest:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

Laden Sie URL herunter: `http://<panel-host>:18080/tervion-agent-linux-arm`.
Der Hostname muss genau mit der Agent-Konfiguration übereinstimmen (eine IP und ein Domänenname sind nicht austauschbar). Stellen Sie sicher, dass die Firewall des Knotens den Port zulässt.

### 3.4 Berechnen Sie die Prüfsumme

Der Agent lehnt Updates ohne SHA-256 ab. Berechnen Sie es (auf macOS verwenden Sie `shasum -a 256`):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

Die Übergabe von `checksum` in der Anfrage ist die einfachste Option. Wenn es weggelassen wird, ruft Agent `<download_url>.sha256` ab (ein einfacher 64-Hex-String oder eine Zeile im `sha256sum`-Stil funktionieren beide).

### 3.5 Rufen Sie das Panel API auf

```bash
TOKEN=$(curl -sS -X POST 'https://<panel-host>/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"<password>"}' | jq -r '.data.access_token')

curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "version": "v1.1.2+custom.1",
    "download_url": "https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm",
    "checksum": "<64-hex sha256>",
    "source": "custom"
  }'
```

Hinweise:

- Wenn `download_url` eingestellt ist, ist `version` erforderlich; `source` ist nur eine Bezeichnung und hat keinen Einfluss auf die Asset-Auswahl.
- Jede Plattform hat einen anderen URL. Pushen Sie jeweils einen Knoten. Verwenden Sie den Batch-Endpunkt nicht für plattformspezifische Pakete.
- Wenn für den Knoten `update.public_key` konfiguriert ist, signiert das Panel die Prüfsumme automatisch. Handgefertigte gRPC-Befehle werden abgelehnt, da die Signatur nicht gefälscht werden kann.

### 3.6 Beobachten Sie den Fortschritt

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

Aufgabenstatus: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- `done` wird durch die Version bestätigt, die Agent nach der erneuten Verbindung meldet.
- Panelseitige Aufgaben enden nach 40 Minuten und erlauben bis zu 3 Versuche (anfängliche + 2 Wiederholungsversuche).
- Die aktuelle Agent-Version in der Benutzeroberfläche wird nach dem Heartbeat aktualisiert. Sie können auch die Knotenliste abfragen:

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. Methode 3: Panel-lokales Binärverzeichnis (nur linux/amd64, linux/arm64)

Geeignet für Intranet-/Offline-Umgebungen. Verzeichnis:

```text
<panel data dir>/binaries/active/tervion-agent/
```

Bei der Standardinstallation ist das Datenverzeichnis `<install dir>/data`, also ist dies normalerweise:

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

Beispielinhalte:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

Regeln:

- Dateinamen müssen `tervion-agent-{GOOS}-{GOARCH}` lauten (`GOARCH` ist der Wert von `go env GOARCH`; `arm` unterscheidet nicht zwischen armv6/v7).
- `VERSION` enthält die Zielversion und muss mit der Version übereinstimmen, die die Binärdateien melden. Es gibt nur eine `VERSION`-Datei für alle Plattformen im Verzeichnis.
- Das Verzeichnis wird bei jedem Push erneut gescannt, sodass nach dem Hinzufügen oder Ersetzen von Binärdateien kein Neustart des Panels erforderlich ist.
- Das Panel berechnet SHA-256 automatisch; Sie müssen es nicht bereitstellen.
- Ob auf der Benutzeroberfläche „Update vom Panel“ angezeigt wird, hängt davon ab, ob die eigene Plattform des Panels (linux/amd64) über eine lokale Binärdatei verfügt. Bei Knoten auf anderen Architekturen wird die Schaltfläche möglicherweise angezeigt, der Download schlägt jedoch fehl. Verwenden Sie stattdessen Abschnitt 3.
- Bei `source=panel` stammt die Zielversion aus der Datei `VERSION`; Der `version` in der Anfrage überschreibt ihn nicht.

Bereitstellungsbeispiel (Dateimodus beibehalten `0755`):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

Von älteren Versionen aktualisierte Installationen verwenden möglicherweise weiterhin das Verzeichnis und die Dateinamen `corefusion-agent`. Der Scanner des Panels ist mit dem Legacy-Verzeichnis kompatibel, `/api/v1/agent/download` stellt jedoch nur Dateien aus `tervion-agent` bereit. Wenn ein Panel-lokales Upgrade 404 zurückgibt, kopieren Sie die Binärdatei in das Verzeichnis `tervion-agent` und aktualisieren Sie `VERSION`.

---

## 5. Methode 4: Manueller Austausch (beliebige Plattform, offline, Panel nicht verfügbar)

Der manuelle Austausch umgeht den Panel-Push. Es eignet sich für Einzelarbeiten oder Nicht-Linux-Systeme. Sichern Sie zuerst die aktuelle Binärdatei.

### 5.1 Linux (systemd, Neuinstallation)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

Ältere Installationen verwenden möglicherweise `/opt/corefusion-agent`, `corefusion-agent.service` und die Binärdatei `corefusion-agent`. Überprüfen Sie `systemctl cat corefusion-agent` auf die tatsächlichen Pfade.

### 5.2 Container

Der Agent enthält normalerweise keinen systemd in einem Container:

1. Suchen Sie den Binärpfad Agent, der im Container bereitgestellt ist.
2. Stoppen Sie den Behälter.
3. Ersetzen Sie die Binärdatei und behalten Sie einen `.bak`.
4. Starten Sie den Container und überprüfen Sie `version=` in den Protokollen.

### 5.3 macOS / FreeBSD

Stoppen, ersetzen und starten Sie den Prozess mit dem eigentlichen Prozessmanager (launchd, rc.d, supervisor, …). Der Agent baut auf diesen Plattformen auf, aber Panelfunktionen wie Knotenkerne, Firewall, Ratenbegrenzung und Überprüfungen hängen von den Linux-Tools ab und ihre Ausführung ist nicht offiziell validiert.

### 5.4 Nach dem Austausch bestätigen

Nachdem der Agent die Verbindung wiederhergestellt hat, wird die aktuelle Agent-Version des Panels aktualisiert. Durch den manuellen Austausch wird keine Panel-seitige Update-Aufgabe erstellt; das wird erwartet.

---

## 6. Rollback

- Panel-Push-Updates: Das Panel erstellt einen `<binary>.bak` und schreibt vor dem Ersetzen einen `.update-pending`-Marker. Wenn die neue Binärdatei mit einer Version beginnt, die nicht mit der Markierung übereinstimmt, versucht Agent, ein Rollback von `.bak` durchzuführen. Wenn die neue Binärdatei überhaupt nicht starten kann, stellen Sie `.bak` manuell wieder her, wie in Abschnitt 5 beschrieben.
- Manueller Austausch: Behalten Sie Ihr eigenes `.bak.<timestamp>`; Stoppen Sie den Dienst, stellen Sie ihn wieder her und starten Sie ihn erneut.
- Die Rollback-Schaltfläche der Panel-Benutzeroberfläche gilt für die Panel-Binärdatei, nicht für Agent.

---

## 7. Fehlerbehebung

| Symptom/Fehler | Ursache | Aktion |
|-----------------|-------|--------|
| `400 unsupported os/arch` | Verwenden der Panel-lokalen Quelle für einen Knoten, der nicht linux/amd64 oder linux/arm64 ist | Verwenden Sie einen benutzerdefinierten URL (Abschnitt 3) oder einen manuellen Austausch (Abschnitt 5). |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | Keine Datei für diese Plattform im Panel-lokalen Verzeichnis | Fügen Sie eine korrekt benannte Binärdatei hinzu oder verwenden Sie eine benutzerdefinierte URL |
| `release vX has no asset tervion-agent-linux-arm` | Die offizielle Veröffentlichung enthält keinen Asset für diese Plattform | Bauen Sie es selbst und verwenden Sie `download_url` |
| `refuse agent update from untrusted host` | Der Download-Host befindet sich nicht in der Panel-Host/GitHub-Zulassungsliste | Verwenden Sie den Panel-Host oder ein GitHub-Release URL |
| `refuse agent update ... over http (https required)` | GitHub-Hosts müssen HTTPS verwenden | Verwenden Sie einen HTTPS URL |
| `checksum unavailable, refusing update` | Kein `checksum` bereitgestellt und `<url>.sha256` ist nicht erreichbar | Übergeben Sie `checksum` oder hosten Sie einen passenden `.sha256` |
| `version mismatch: expected X, got Y` | Die Anfrage `version` unterscheidet sich von der Version, die die Binärdatei meldet | Richten Sie sie an `-ldflags -X ...Version=` aus oder beheben Sie die Anforderung |
| `server N already on version X` | Die Zielversion entspricht der aktuellen Version des Knotens | Fügen Sie ein benutzerdefiniertes Suffix hinzu oder bestätigen Sie, dass das Upgrade wirklich erforderlich ist |
| `update signature rejected` | Der Knoten hat `update.public_key`, aber die Befehlssignatur ist ungültig | Durch die Platte schieben API; Machen Sie keine manuellen Befehle |
| `server N is offline, cannot push update` | Der Knoten ist nicht online | Stellen Sie zunächst die Agent-Verbindung wieder her |
| `server N already has an update in progress` | Für diesen Knoten läuft ein weiteres Update | Warten Sie, bis der Vorgang beendet ist oder eine Zeitüberschreitung auftritt (40 Minuten auf der Panel-Seite). |
| Agent stellt nach dem Neustart nie wieder eine Verbindung her | Die Binärdatei kann nicht gestartet werden, schlechte Konfiguration, Port-/Zertifikatsproblem | Überprüfen Sie `journalctl -u tervion-agent`; `.bak` wiederherstellen und starten |

---

## 8. Kurzreferenz

```bash
# Node platform
uname -s -m

# Build linux/armv7 (adjust the version as needed)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# Checksum
sha256sum tervion-agent-linux-arm

# Panel push
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'

# Watch tasks
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN"

# Verify on the node
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```
