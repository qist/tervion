<!-- source: AGENT-UPGRADE.md | locale: ko | updated: 2026-12-14 -->
# TERVION Agent 업그레이드 가이드

> 언어: [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · 한국어 · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> 이 가이드는 패널을 통해 Agent를 업그레이드하는 운영자를 위한 것입니다. linux/amd64 및 linux/arm64 이외의 플랫폼과 Agent를 직접 빌드하는 방법에 중점을 둡니다. 공식 릴리스는 linux/amd64 및 linux/arm64 바이너리만 제공합니다. 다른 플랫폼은 귀하가 빌드하고 배포해야 합니다.

## 최단 경로(자체 빌드, 비공식 플랫폼)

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

자세한 제약 사항(호스트 허용 목록, 버전 확인, 롤백)은 섹션 3을 참조하세요.

---

## 1. 플랫폼 및 사용 가능한 방법을 확인하세요.

Agent는 하트비트에서 `GOOS` / `GOARCH`를 보고하고 패널은 해당 값을 기반으로 업그레이드 패키지를 선택합니다. 노드에서 다음을 실행합니다.

```bash
uname -s -m
```

패널은 업데이트를 푸시할 때 실제로 사용하는 플랫폼을 기록합니다.

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| 플랫폼 | 공식 릴리스 애셋 | 패널 로컬 바이너리 | 맞춤형 URL | 수동 교체 |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| 기타 linux GOARCH (arm, 386, riscv64, loong64, ppc64le, s390x, …) | ❌ | ❌ (다운로드 엔드포인트 제한됨) | ✅ | ✅ |
| darwin/amd64, darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd 및 기타 유닉스 | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> 패널-로컬 배포가 제한되는 이유: 패널 엔드포인트 `/api/v1/agent/download`는 `arch=amd64|arm64`가 있는 `os=linux`만 허용하고 ELF 파일만 제공합니다. `tervion-agent-linux-arm`가 디렉터리에 있더라도 엔드포인트는 `400 unsupported os/arch`를 반환합니다. 다른 플랫폼의 경우 섹션 3의 사용자 지정 URL 흐름을 사용하거나 섹션 5의 수동 교체를 사용하세요.
>
> Agent는 현재 Windows에 대해 크로스 컴파일할 수 없으므로(일부 플랫폼별 코드는 적용되지 않음) Windows는 지원되지 않는 것으로 표시됩니다.

---

## 2. 방법 1: 패널 UI에서 업그레이드(공식 linux/amd64, linux/arm64)

### 2.1 전제 조건

- 노드가 패널에서 온라인 상태입니다.
- 다음 중 하나:
 - 패널에는 노드 플랫폼에 대한 로컬 Agent 바이너리가 있습니다(섹션 4 참조). 또는
 - 패널은 GitHub 릴리스에 도달할 수 있습니다(또는 시스템 설정 → GitHub 가속에서 작업 채널을 구성했습니다).

### 2.2 단계

1. 노드 관리를 열고 대상 노드의 세부정보를 엽니다.
2. Agent 업데이트 카드에서 현재 Agent 버전을 확인하세요.
3. 소스를 선택하세요:
 - 패널에서 업데이트: 패널 로컬 바이너리를 사용합니다(패널 로컬 버전이 옆에 표시됨).
 - GitHub에서 업데이트: 릴리스를 선택합니다(패널은 노드 플랫폼에 대한 `tervion-agent-{os}-{arch}` 애셋을 확인합니다).
4. 업데이트를 클릭하세요. Agent는 패키지를 다운로드하고 SHA-256을 확인한 후 현재 바이너리를 `<binary>.bak`로 백업하고 자체를 다시 시작합니다.
5. Agent가 다시 연결될 때까지 기다립니다. 노드에서 이미 실행 중인 코어/프록시는 재활용되지 않습니다(systemd 장치는 `KillMode=process`를 사용함).
6. 현재 Agent 버전은 업데이트가 완료되면 대상 버전으로 변경됩니다.

### 2.3 일괄 업그레이드

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: 각 노드는 자체 OS/아키에 대한 공식 애셋을 확인합니다.
- `source=panel`: 패널 로컬 바이너리를 사용합니다.
- `download_url`를 배치 엔드포인트에 전달하지 마십시오. 하나의 URL는 모든 노드에 사용되며 모든 노드가 동일한 플랫폼을 공유하는 클러스터에만 적합합니다.

---

## 3. 방법 2: Agent를 직접 빌드하고 패널을 통해 밀어 넣습니다(다른 플랫폼에 권장됨)

패널의 `update-agent` API는 명시적인 `download_url` + `checksum`를 허용하므로 빌드하고 호스팅할 수 있는 모든 플랫폼을 패널을 통해 업그레이드할 수 있습니다.

### 3.1 빌드

linux/arm(armv7)의 예:

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent`는 Makefile 저장소의 Agent 빌드와 일치합니다.
- linux/arm64의 경우 `GOARCH=arm64`를 사용하세요. linux/386의 경우 `GOARCH=386`를 사용합니다.
- macOS: `GOOS=darwin GOARCH=arm64`(Agent 빌드이지만 방화벽, 속도 제한 및 코어 관리와 같은 Linux 전용 기능을 사용할 수 없습니다. 실행하는 것은 공식적으로 검증되지 않았습니다.)
- 버전 문자열을 제어해야 합니다. `-X ...Version=`가 없으면 바이너리는 저장소에 포함된 버전을 보고합니다(`internal/constants/version` 참조). 노드의 현재 버전과의 충돌을 방지하려면 사용자 정의 빌드에 접미사를 추가하세요.

### 3.2 버전은 패널 요청과 일치해야 합니다.

패널은 요청의 `version`를 대상 버전으로 사용한 다음 다시 연결한 후 새 Agent가 보고하는 버전으로 성공을 확인합니다. 따라서:

- `version` 요청은 새 바이너리의 시작 로그에 있는 `version=` 값과 동일해야 합니다.

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- 대상 버전이 노드의 현재 버전과 동일한 경우 패널은 푸시를 거부합니다: `server N already on version ...`.
- 맞춤형 빌드의 경우 `-ldflags "-X ...Version=v1.1.2+custom.1"`를 사용하고 요청에 `v1.1.2+custom.1`를 보냅니다. 이렇게 하면 강제로 푸시되고 패널에서 이를 확인할 수 있습니다.

### 3.3 바이너리 호스팅(노드는 허용된 호스트에서 바이너리를 다운로드할 수 있어야 함)

Agent는 다음에서만 업데이트를 다운로드합니다.

- 패널 자체 호스트: `panel.host`, `panel.public_host`, `panel.grpc_host`(노드의 `/opt/tervion-agent/config.yaml` 참조)
- 루프백 주소(로컬 테스트)
- GitHub 호스트(HTTPS 필요): `github.com`, `api.github.com`, `objects.githubusercontent.com`, `raw.githubusercontent.com`, `codeload.github.com`, `release-assets.githubusercontent.com`.

다른 모든 타사 호스트는 거부됩니다.

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> GitHub 가속 URL(예: `https://gh-proxy.com/https://github.com/...`)를 `download_url`로 직접 사용하지 마세요. 호스트가 허용 목록에 없습니다. 원래 `https://github.com/...` URL를 사용하십시오. Agent는 자체 GitHub 가속 설정에 따라 이를 다시 작성합니다.

두 가지 일반적인 호스팅 옵션:

A. GitHub 릴리스(GitHub에 도달할 수 있는 노드에 권장)

공개 저장소에서 릴리스를 생성하고, 바이너리 및 일치하는 `.sha256` 파일을 업로드하고, 애셋 다운로드 URL(릴리스 페이지 URL 아님)를 사용합니다.

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

B. 패널과 동일한 호스트

Agent 구성에서 `panel.host` / `public_host` / `grpc_host`와 동일한 호스트의 파일을 제공합니다. 빠른 테스트를 위해:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

URL 다운로드: `http://<panel-host>:18080/tervion-agent-linux-arm`.
호스트 이름은 Agent 구성과 정확히 일치해야 합니다(IP와 도메인 이름은 서로 바꿔서 사용할 수 없습니다). 노드의 방화벽이 포트를 허용하는지 확인하세요.

### 3.4 체크섬 계산

Agent는 SHA-256이 없는 업데이트를 거부합니다. 계산합니다(macOS에서는 `shasum -a 256`를 사용합니다).

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

요청에 `checksum`를 전달하는 것이 가장 간단한 옵션입니다. 생략하면 Agent는 `<download_url>.sha256`를 가져옵니다(기본 64진수 문자열 또는 `sha256sum` 스타일 라인 모두 작동함).

### 3.5 패널 API 호출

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

참고:

- `download_url`가 설정된 경우 `version`가 필요합니다. `source`는 라벨일 뿐이며 애셋 선택에 영향을 미치지 않습니다.
- 모든 플랫폼에는 서로 다른 URL가 있습니다. 한 번에 하나의 노드를 푸시합니다. 플랫폼별 패키지에는 배치 엔드포인트를 사용하지 마세요.
- 노드에 `update.public_key`가 구성되어 있으면 패널이 자동으로 체크섬에 서명합니다. 손으로 만든 gRPC 명령은 서명을 위조할 수 없기 때문에 거부됩니다.

### 3.6 진행 상황 보기

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

작업 상태: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- `done`는 재접속 후 Agent가 보고하는 버전으로 확인됩니다.
- 패널 측 작업은 40분 후에 시간 초과되며 최대 3번의 시도(초기 + 2번의 재시도)가 허용됩니다.
- UI의 현재 Agent 버전은 하트비트 후에 업데이트됩니다. 노드 목록을 쿼리할 수도 있습니다.

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. 방법 3: 패널 로컬 바이너리 디렉터리(linux/amd64, linux/arm64에만 해당)

인트라넷/오프라인 환경에 적합합니다. 디렉토리:

```text
<panel data dir>/binaries/active/tervion-agent/
```

기본 설치에서 데이터 디렉토리는 `<install dir>/data`이므로 일반적으로 다음과 같습니다.

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

예시 내용:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

규칙:

- 파일 이름은 `tervion-agent-{GOOS}-{GOARCH}`여야 합니다(`GOARCH`는 `go env GOARCH`의 값이며 `arm`는 armv6/v7을 구분하지 않습니다).
- `VERSION`에는 대상 버전이 포함되어 있으며 바이너리가 보고하는 버전과 일치해야 합니다. 디렉토리에는 모든 플랫폼에 대해 하나의 `VERSION` 파일만 있습니다.
- 푸시할 때마다 디렉터리가 다시 검색되므로 바이너리를 추가하거나 교체한 후 패널을 다시 시작할 필요가 없습니다.
- 패널은 SHA-256을 자동으로 계산합니다. 제공할 필요는 없습니다.
- UI에 패널에서 업데이트가 표시되는지 여부는 패널의 자체 플랫폼(linux/amd64)에 로컬 바이너리가 있는지 여부에 따라 다릅니다. 다른 아키텍처의 노드의 경우 버튼이 나타날 수 있지만 다운로드가 실패합니다. 대신 섹션 3을 사용하세요.
- `source=panel`를 사용하면 대상 버전은 `VERSION` 파일에서 나옵니다. 요청의 `version`는 이를 재정의하지 않습니다.

배포 예(파일 모드 `0755` 유지):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

이전 버전에서 업그레이드된 설치에서는 여전히 `corefusion-agent` 디렉터리 및 파일 이름을 사용할 수 있습니다. 패널의 스캐너는 레거시 디렉토리와 호환되지만 `/api/v1/agent/download`는 `tervion-agent`의 파일만 제공합니다. 패널-로컬 업그레이드가 404를 반환하는 경우 바이너리를 `tervion-agent` 디렉터리에 복사하고 `VERSION`를 업데이트합니다.

---

## 5. 방법 4: 수동 교체(모든 플랫폼, 오프라인, 패널 사용 불가)

수동 교체는 패널 푸시를 우회합니다. 일회성 작업 또는 Linux가 아닌 시스템에 적합합니다. 현재 바이너리를 먼저 백업하세요.

### 5.1 Linux(systemd, 신규 설치)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

이전 설치에서는 `/opt/corefusion-agent`, `corefusion-agent.service` 및 `corefusion-agent` 바이너리를 사용할 수 있습니다. 실제 경로는 `systemctl cat corefusion-agent`를 확인하세요.

### 5.2 컨테이너

Agent는 일반적으로 컨테이너 내부에 systemd가 없습니다.

1. 컨테이너에 마운트된 Agent 바이너리 경로를 찾습니다.
2. 컨테이너를 중지합니다.
3. 바이너리를 교체하고 `.bak`를 유지하세요.
4. 컨테이너를 시작하고 로그에서 `version=`를 확인하세요.

### 5.3 macOS / FreeBSD

실제 프로세스 관리자(launchd, rc.d, Supervisor 등)를 사용하여 프로세스를 중지, 교체 및 시작합니다. Agent는 이러한 플랫폼을 기반으로 빌드되지만 노드 코어, 방화벽, 속도 제한 및 검사와 같은 패널 기능은 Linux 도구에 따라 달라지며 이를 실행하는 것은 공식적으로 검증되지 않습니다.

### 5.4 교체 후 확인

Agent가 다시 연결되면 패널의 현재 Agent 버전이 업데이트됩니다. 수동 교체는 패널측 업데이트 작업을 생성하지 않습니다. 이것은 예상됩니다.

---

## 6. 롤백

- 패널 푸시 업데이트: 패널은 `<binary>.bak`를 생성하고 교체하기 전에 `.update-pending` 마커를 씁니다. 새 바이너리가 마커와 일치하지 않는 버전으로 시작하면 Agent는 `.bak`에서 롤백을 시도합니다. 새 바이너리를 전혀 시작할 수 없는 경우 섹션 5에 설명된 대로 `.bak`를 수동으로 복원하세요.
- 수동 교체: 자신만의 `.bak.<timestamp>`를 유지하세요. 서비스를 중지하고 복원한 후 다시 시작하세요.
- 패널 UI 롤백 버튼은 Agent가 아닌 패널 바이너리에 적용됩니다.

---

## 7. 문제 해결

| 증상/오류 | 원인 | 액션 |
|-----------------|-------|--------|
| `400 unsupported os/arch` | linux/amd64 또는 linux/arm64가 아닌 노드에 패널 로컬 소스 사용 | 맞춤형 URL(섹션 3) 또는 수동 교체(섹션 5) 사용 |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | 패널 로컬 디렉터리에 해당 플랫폼에 대한 파일이 없습니다. | 올바른 이름의 바이너리를 추가하거나 맞춤 URL를 사용하세요. |
| `release vX has no asset tervion-agent-linux-arm` | 공식 릴리스에는 해당 플랫폼에 대한 애셋이 없습니다. | 직접 빌드하고 `download_url`를 사용하세요. |
| `refuse agent update from untrusted host` | 다운로드 호스트가 panel-host/GitHub 허용 목록에 없습니다. | 패널 호스트 또는 GitHub 릴리스 URL를 사용하십시오. |
| `refuse agent update ... over http (https required)` | GitHub 호스트는 HTTPS를 사용해야 합니다. | HTTPS URL를 사용하세요 |
| `checksum unavailable, refusing update` | 제공된 `checksum`가 없으며 `<url>.sha256`에 연결할 수 없습니다. | `checksum`를 전달하거나 일치하는 `.sha256`를 호스팅하세요. |
| `version mismatch: expected X, got Y` | 요청 `version`가 바이너리 보고 버전과 다릅니다. | `-ldflags -X ...Version=`와 정렬하거나 요청을 수정하세요. |
| `server N already on version X` | 대상 버전은 노드의 현재 버전과 같습니다. | 사용자 정의 접미사를 추가하거나 업그레이드가 정말로 필요한지 확인하세요. |
| `update signature rejected` | 노드에 `update.public_key`가 있지만 명령 서명이 유효하지 않습니다. | 패널 API를 밀어 넣으세요. 명령을 직접 작성하지 마십시오 |
| `server N is offline, cannot push update` | 노드가 온라인 상태가 아닙니다. | 먼저 Agent 연결을 복원하십시오. |
| `server N already has an update in progress` | 이 노드에 대한 다른 업데이트가 실행 중입니다. | 완료되거나 시간이 초과될 때까지 기다립니다(패널 측에서 40분). |
| Agent는 다시 시작한 후 다시 연결되지 않습니다. | 바이너리를 시작할 수 없음, 잘못된 구성, 포트/인증서 문제 | `journalctl -u tervion-agent`를 확인하세요. `.bak`를 복원하고 시작하십시오. |

---

## 8. 빠른 참조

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
