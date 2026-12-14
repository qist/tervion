<!-- source: AGENT-UPGRADE.md | locale: ru | updated: 2026-12-14 -->
# TERVION Agent Руководство по обновлению

> Языки: [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · Русский · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> Это руководство предназначено для операторов, которые обновляют Agent через панель. Основное внимание уделяется платформам, отличным от linux/amd64 и linux/arm64, а также самостоятельной сборке Agent. Официальные выпуски поставляются только с двоичными файлами linux/amd64 и linux/arm64; другие платформы должны создаваться и распространяться вами.

## Кратчайший путь (собственная неофициальная платформа)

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

Подробные ограничения (список разрешенных хостов, подтверждение версии, откат) см. в разделе 3.

---

## 1. Проверьте платформу и доступные методы

Agent мгновенно сообщает `GOOS`/`GOARCH`, и панель выбирает пакет обновления на основе этих значений. На узле запустите:

```bash
uname -s -m
```

Панель регистрирует платформу, которую она фактически использует при отправке обновления:

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| Платформа | Официальный релизный актив | Панельно-локальный двоичный файл | Пользовательский URL | Ручная замена |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| Другое linux GOARCH (arm, 386, riscv64, loong64, ppc64le, s390x, …) | ❌ | ❌ (конечная точка загрузки ограничена) | ✅ | ✅ |
| darwin/amd64, darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd и другие Unix | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> Почему локальное распространение панели ограничено: конечная точка панели `/api/v1/agent/download` принимает только `os=linux` с `arch=amd64|arm64` и обслуживает только файлы ELF. Даже если `tervion-agent-linux-arm` помещен в каталог, конечная точка возвращает `400 unsupported os/arch`. Для других платформ используйте собственный поток URL в разделе 3 или замену вручную в разделе 5.
>
> Agent в настоящее время не может быть кросс-компилирован для Windows (некоторый код для конкретной платформы не адаптирован), поэтому Windows помечен как неподдерживаемый.

---

## 2. Способ 1: обновление из пользовательского интерфейса панели (официальные linux/amd64, linux/arm64)

### 2.1 Предварительные условия

- Узел онлайн в панели.
- Либо:
 - на панели имеется локальный бинарный файл Agent для платформы узла (см. раздел 4); или
 - панель может достигать выпусков GitHub (или вы настроили рабочий канал в разделе «Настройки системы» → «Ускорение GitHub»).

### 2.2 Шаги

1. Откройте «Управление узлами», а затем сведения о целевом узле.
2. В карточке обновления Agent проверьте текущую версию Agent.
3. Выберите источник:
 - Обновление с панели: используется локальный двоичный файл панели (рядом с ним отображается локальная версия Panel).
 - Обновление от GitHub: выберите выпуск (панель разрешает актив `tervion-agent-{os}-{arch}` для платформы узла).
4. Нажмите «Обновить». Agent загружает пакет, проверяет SHA-256, создает резервную копию текущего двоичного файла как `<binary>.bak` и перезагружается.
5. Подождите, пока Agent повторно подключится. Ядра/прокси, уже работающие на узле, не перерабатываются (модуль systemd использует `KillMode=process`).
6. Текущая версия Agent изменится на целевую версию после завершения обновления.

### 2.3 Пакетное обновление

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: каждый узел разрешает официальный актив для своей собственной ОС/архи.
- `source=panel`: использует локальные двоичные файлы панели.
- Не передавайте `download_url` в конечную точку пакета: один URL используется для каждого узла и подходит только для кластеров, в которых все узлы используют одну и ту же платформу.

---

## 3. Способ 2: собрать Agent самостоятельно и протолкнуть его через панель (рекомендуется для других платформ)

`update-agent` API панели принимает явные `download_url` + `checksum`, поэтому любую платформу, которую вы можете построить, и хост можно обновить через панель.

### 3.1 Сборка

Пример для linux/arm (armv7):

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` соответствует сборке Agent в Makefile репозитория.
- Для linux/arm64 используйте `GOARCH=arm64`; для linux/386 используйте `GOARCH=386` и так далее.
- macOS: `GOOS=darwin GOARCH=arm64` (сборки Agent, но функции только для Linux, такие как брандмауэр, ограничение скорости и управление ядром, недоступны; их запуск официально не подтвержден).
- Вы должны контролировать строку версии: без `-X ...Version=` двоичный файл сообщает версию, встроенную в репозиторий (см. `internal/constants/version`). Добавьте суффикс для пользовательских сборок, чтобы избежать конфликта с текущей версией узла.

### 3.2 Версия должна соответствовать запросу панели

Панель использует `version` в запросе в качестве целевой версии, а затем подтверждает успех по версии, о которой сообщает новый Agent после повторного подключения. Поэтому:

- Запрос `version` должен соответствовать значению `version=` в журнале запуска нового двоичного файла:

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- Если целевая версия равна текущей версии узла, панель отклоняет отправку: `server N already on version ...`.
- Для пользовательских сборок используйте `-ldflags "-X ...Version=v1.1.2+custom.1"` и отправьте `v1.1.2+custom.1` в запросе. Это одновременно и усилит нажатие, и позволит панели подтвердить его.

### 3.3 Разместите двоичный файл (узел должен иметь возможность загрузить его с разрешенного хоста)

Agent загружает обновления только с:

- Собственные хосты панели: `panel.host`, `panel.public_host`, `panel.grpc_host` (см. `/opt/tervion-agent/config.yaml` на узле).
- Шлейфовые адреса (локальное тестирование).
- Хосты GitHub (требуется HTTPS): `github.com`, `api.github.com`, `objects.githubusercontent.com`, `raw.githubusercontent.com`, `codeload.github.com`, `release-assets.githubusercontent.com`.

Любой другой сторонний хост отклонен:

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> Не используйте ускорение GitHub URL (например, `https://gh-proxy.com/https://github.com/...`) непосредственно как `download_url`: его хост не находится в белом списке. Используйте оригинальный `https://github.com/...` URL; Agent переписывает его в соответствии со своими собственными настройками ускорения GitHub.

Два распространенных варианта хостинга:

A. Выпуск GitHub (рекомендуется для узлов, которые могут достичь GitHub)

Создайте выпуск в любом общедоступном репозитории, загрузите двоичный файл и соответствующий файл `.sha256` и используйте загрузку ресурса URL (а не страницу выпуска URL):

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

Б. Тот же хост, что и панель

Подавать файл с того же хоста, что и `panel.host`/`public_host`/`grpc_host` в конфиге Agent. Для быстрого теста:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

Скачать URL: `http://<panel-host>:18080/tervion-agent-linux-arm`.
Имя хоста должно точно соответствовать конфигурации Agent (IP-адрес и имя домена не являются взаимозаменяемыми). Убедитесь, что брандмауэр узла разрешает этот порт.

### 3.4 Вычисление контрольной суммы

Agent отказывается от обновлений без SHA-256. Вычислите (на macOS используйте `shasum -a 256`):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

Передача `checksum` в запросе — самый простой вариант. Если этот параметр опущен, Agent извлекает `<download_url>.sha256` (работает как простая 64-шестнадцатеричная строка, так и строка в стиле `sha256sum`).

### 3.5 Вызов панели API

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

Примечания:

- Если установлен `download_url`, требуется `version`; `source` — это всего лишь метка, которая не влияет на выбор актива.
- Каждая платформа имеет свой URL. Нажимайте по одному узлу за раз; не используйте конечную точку пакета для пакетов, специфичных для платформы.
- Если на узле настроен `update.public_key`, панель подписывает контрольную сумму автоматически. Созданные вручную команды gRPC отклоняются, поскольку подпись невозможно подделать.

### 3.6 Следите за прогрессом

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

Состояние задачи: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- `done` подтверждается версией, которую сообщает Agent после повторного подключения.
- Тайм-аут задач на стороне панели истекает через 40 минут и разрешается до 3 попыток (начальная + 2 повтора).
- Текущая версия Agent в пользовательском интерфейсе обновляется после контрольного сигнала; вы также можете запросить список узлов:

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. Способ 3: локальный двоичный каталог панели (только linux/amd64, linux/arm64)

Подходит для интранет-/офлайн-сред. Каталог:

```text
<panel data dir>/binaries/active/tervion-agent/
```

При установке по умолчанию каталогом данных является `<install dir>/data`, поэтому обычно это так:

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

Пример содержания:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

Правила:

- Имена файлов должны быть `tervion-agent-{GOOS}-{GOARCH}` (`GOARCH` — это значение из `go env GOARCH`; `arm` не различает Armv6/v7).
- `VERSION` содержит целевую версию и должен соответствовать версии, сообщаемой двоичными файлами. В каталоге имеется только один файл `VERSION` для всех платформ.
- Каталог повторно сканируется при каждом нажатии, поэтому после добавления или замены двоичных файлов перезапуск панели не требуется.
- Панель автоматически вычисляет SHA-256; вам не нужно его предоставлять.
- Отображается ли в пользовательском интерфейсе Обновление с панели, зависит от того, имеет ли собственная платформа панели (linux/amd64) локальный двоичный файл. Для узлов на других архитектурах кнопка может появиться, но загрузка не удастся; вместо этого используйте раздел 3.
- В случае `source=panel` целевая версия берется из файла `VERSION`; `version` в запросе не отменяет его.

Пример развертывания (сохранение файлового режима `0755`):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

Установки, обновленные со старых версий, могут по-прежнему использовать каталог и имена файлов `corefusion-agent`. Сканер панели совместим с устаревшим каталогом, но `/api/v1/agent/download` обслуживает только файлы из `tervion-agent`. Если обновление на локальной панели возвращает 404, скопируйте двоичный файл в каталог `tervion-agent` и обновите `VERSION`.

---

## 5. Способ 4: ручная замена (любая платформа, оффлайн, панель недоступна)

Ручная замена не требует нажатия на панель. Подходит для разовых работ или систем, отличных от Linux. Сначала создайте резервную копию текущего двоичного файла.

### 5.1 Linux (systemd, новая установка)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

В более старых установках могут использоваться `/opt/corefusion-agent`, `corefusion-agent.service` и двоичный файл `corefusion-agent`; проверьте `systemctl cat corefusion-agent` на предмет фактических путей.

### 5.2 Контейнеры

Agent обычно не имеет systemd внутри контейнера:

1. Найдите двоичный путь Agent, смонтированный в контейнере.
2. Остановите контейнер.
3. Замените двоичный файл и сохраните `.bak`.
4. Запустите контейнер и проверьте в логах `version=`.

### 5.3 macOS / FreeBSD

Остановите, замените и запустите процесс, используя текущий менеджер процессов (launchd, rc.d, Supervisor, …). Agent построен на этих платформах, но такие функции панели, как ядра узлов, межсетевой экран, ограничение скорости и проверки, зависят от инструментов Linux, и их запуск официально не проверен.

### 5.4 Подтверждение после замены

После повторного подключения Agent текущая версия Agent панели обновится. Ручная замена не создает задачу обновления на стороне панели; это ожидаемо.

---

## 6. Откат

- Обновления, отправляемые панелью: панель создает `<binary>.bak` и записывает маркер `.update-pending` перед заменой. Если новый двоичный файл начинается с версии, которая не соответствует маркеру, Agent пытается выполнить откат от `.bak`; если новый двоичный файл вообще не запускается, восстановите `.bak` вручную, как описано в разделе 5.
- Ручная замена: сохраните свой `.bak.<timestamp>`; остановите службу, восстановите ее и запустите снова.
- Кнопка отката пользовательского интерфейса панели применяется к двоичному файлу панели, а не к Agent.

---

## 7. Устранение неполадок

| Симптом/ошибка | Причина | Действие |
|-----------------|-------|--------|
| `400 unsupported os/arch` | Использование локального источника панели для узла, отличного от linux/amd64 или linux/arm64. | Используйте собственный URL (раздел 3) или замену вручную (раздел 5). |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | В локальном каталоге панели нет файла для этой платформы. | Добавьте бинарный файл с правильным именем или используйте собственный URL. |
| `release vX has no asset tervion-agent-linux-arm` | Официальный релиз не содержит актива для этой платформы. | Создайте его самостоятельно и используйте `download_url`. |
| `refuse agent update from untrusted host` | Хост загрузки отсутствует в белом списке Panel-host/GitHub. | Используйте хост панели или версию GitHub URL. |
| `refuse agent update ... over http (https required)` | Хосты GitHub должны использовать HTTPS. | Используйте HTTPS URL |
| `checksum unavailable, refusing update` | `checksum` не предоставлен, а `<url>.sha256` недоступен. | Передайте `checksum` или разместите соответствующий `.sha256`. |
| `version mismatch: expected X, got Y` | Запрос `version` отличается от версии двоичных отчетов. | Выровняйте их по `-ldflags -X ...Version=` или исправьте запрос |
| `server N already on version X` | Целевая версия равна текущей версии узла. | Добавьте собственный суффикс или подтвердите, что обновление действительно необходимо. |
| `update signature rejected` | Узел имеет `update.public_key`, но подпись команды недействительна. | Протолкните панель API; не создавать команды вручную |
| `server N is offline, cannot push update` | Узел не в сети | Сначала восстановите соединение Agent. |
| `server N already has an update in progress` | Для этого узла выполняется другое обновление. | Подождите, пока он завершится или истечет время ожидания (40 минут на стороне панели) |
| Agent никогда не подключается после перезапуска | Бинарный файл не запускается, неверная конфигурация, проблема с портом/сертификатом. | Проверьте `journalctl -u tervion-agent`; восстанови `.bak` и запусти |

---

## 8. Краткая справка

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
