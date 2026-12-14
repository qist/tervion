<!-- source: AGENT-UPGRADE.md | locale: zh-TW | updated: 2026-12-14 -->
# TERVION Agent 升級指南

> 語言： [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · 繁體中文 · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> 本指南適用於透過面板升級Agent的操作員。它專注於 linux/amd64 和 linux/arm64 以外的平台，以及自行建置 Agent。官方版本僅發布 linux/amd64 和 linux/arm64 二進位檔案；其他平台必須由您建置和分發。

## 最短路徑（自建、非官方平台）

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

有關詳細約束（主機白名單、版本確認、回溯），請參閱第 3 節。

---

## 1. 檢查平台和可用方法

Agent 在其心跳中報告 `GOOS` / `GOARCH`，面板根據這些值選擇升級包。在節點上運行：

```bash
uname -s -m
```

此面板會記錄推送更新時實際使用的平台：

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| 平台 | 正式發布產物 | 面板本地二進位文件 | 客製化URL | 手動更換 |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| 其他 linux GOARCH（arm、386、riscv64、loong64、ppc64le、s390x，...） | ❌ | ❌（下載端點受限） | ✅ | ✅ |
| darwin/amd64、darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd和其他Unix | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> 為什麼面板本地分發受到限制：面板端點 `/api/v1/agent/download` 僅接受 `os=linux` 和 `arch=amd64|arm64`，並且僅提供 ELF 檔案。即使 `tervion-agent-linux-arm` 放入目錄中，端點也會回傳 `400 unsupported os/arch`。對於其他平台，請使用第 3 節中的自訂 URL 流程，或第 5 節中的手動替換。
>
> Agent 目前也無法交叉編譯 Windows（某些平台特定的程式碼未適配），因此 Windows 被標記為不支援。

---

## 2. 方法一：從面板UI升級（官方linux/amd64、linux/arm64）

### 2.1 先決條件

- 該節點在面板中處於線上狀態。
- 要麼：
 - 此面板有一個用於節點平台的本機 Agent 二進位（請參閱第 4 節）；或
 - 主機可以達到GitHub發布（或您已經在系統設定→GitHub加速下配置了工作通道）。

### 2.2 步驟

1. 開啟節點管理，然後開啟目標節點的詳細資訊。
2. 在 Agent 更新卡中，檢查目前 Agent 版本。
3. 選擇來源：
 - 從面板更新：使用面板本地二進位檔案（面板本地版本顯示在其旁邊）。
 - 來自 GitHub 的更新：選擇一個版本（面板解析節點平台的 `tervion-agent-{os}-{arch}` 產物）。
4. 單擊更新。 Agent 下載軟體包，驗證 SHA-256，將目前二進位檔案備份為 `<binary>.bak`，然後自行重新啟動。
5. 等待Agent重新連線。已在節點上運行的核心/代理不會被回收（systemd 單元使用 `KillMode=process`）。
6. 更新完成後，目前Agent版本將變更為目標版本。

### 2.3 批量升級

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`：每個節點解析自己的作業系統/架構的官方產物。
- `source=panel`：使用面板本地二進位。
- 不要將 `download_url` 傳遞到批次端點：每個節點使用一個 URL，並且僅適合所有節點共用相同平台的叢集。

---

## 3. 方法二：自行搭建Agent，透過面板推送（推薦其他平台）

此面板的 `update-agent` API 接受顯式 `download_url` + `checksum`，因此您可以建置和託管的任何平台都可以透過該面板進行升級。

### 3.1 構建

linux/arm (armv7) 範例：

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` 與儲存庫 Makefile 中的 Agent 版本相符。
- 對於linux/arm64，請使用`GOARCH=arm64`；對於linux/386使用`GOARCH=386`，依此類推。
- macOS：`GOOS=darwin GOARCH=arm64`（Agent 已構建，但 Linux 獨有的功能（例如防火牆、速率限制和核心管理）不可用；運行它未經正式驗證）。
- 您必須控製版本字串：如果沒有 `-X ...Version=`，二進位檔案會報告儲存庫中嵌入的版本（請參閱 `internal/constants/version`）。為自訂建置新增後綴，以避免與節點的目前版本發生衝突。

### 3.2 版本必須符合面板要求

主機使用請求中的 `version` 作為目標版本，然後透過重新連接後新的 Agent 報告的版本確認成功。因此：

- 請求 `version` 必須等於新二進位檔案啟動日誌中的 `version=` 值：

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- 如果目標版本等於節點目前版本，則面板拒絕推送：`server N already on version ...`。
- 對於自訂構建，請使用 `-ldflags "-X ...Version=v1.1.2+custom.1"` 並在請求中發送 `v1.1.2+custom.1`。這既會強制推動並讓面板確認它。

### 3.3 託管二進位（節點必須能夠從允許的主機下載它）

Agent 僅從以下位置下載更新：

- 面板本身的主機：`panel.host`、`panel.public_host`、`panel.grpc_host`（請參閱節點上的 `/opt/tervion-agent/config.yaml`）。
- 環回位址（本地測試）。
- GitHub 主機（需 HTTPS）：`github.com`、`api.github.com`、`objects.githubusercontent.com`、`raw.githubusercontent.com`、`codeload.github.com`、`release-assets.githubusercontent.com`。

任何其他第三方主機都會被拒絕：

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> 請勿直接將 GitHub 加速 URL（例如 `https://gh-proxy.com/https://github.com/...`）用作 `download_url`：其主機不在允許清單中。使用原廠`https://github.com/...` URL；Agent根據自己的GitHub加速度設定重寫它。

兩種常見的託管選項：

A. GitHub版本（建議可到達GitHub的節點）

在任何公共儲存庫中建立一個版本，上傳二進位和匹配的 `.sha256` 文件，然後使用產物下載 URL（不是發布頁面 URL）：

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

B. 與面板相同的主機

從與 Agent 配置中的 `panel.host` / `public_host` / `grpc_host` 相同的主機提供檔案。快速測試：

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

下載URL：`http://<panel-host>:18080/tervion-agent-linux-arm`。
主機名稱必須與 Agent 配置完全相符（IP 和網域不可互換）。確保節點的防火牆允許該連接埠。

### 3.4 計算校驗和

Agent 拒絕沒有 SHA-256 的更新。計算它（在macOS上使用`shasum -a 256`）：

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

在請求中傳遞 `checksum` 是最簡單的選擇。如果省略，Agent 會取得 `<download_url>.sha256`（裸露的 64 十六進位字串或 `sha256sum` 樣式的行都可以）。

### 3.5 呼叫面板API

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

注意事項：

- 當設定`download_url`時，需要`version`；`source`只是一個標籤，不影響產物選擇。
- 每個平台都有不同的URL。一次推送一個節點；不要將批次端點用於特定於平台的套件。
- 如果節點配置了 `update.public_key`，面板會自動簽署校驗和。手工製作的 gRPC 指令會被拒絕，因為簽名無法偽造。

### 3.6 觀察進度

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

任務狀態：`pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`。

- `done` 透過重新連接後 Agent 報告的版本進行確認。
- 面板端任務在 40 分鐘後逾時，最多允許 3 次嘗試（初始 + 2 次重試）。
- UI中目前的Agent版本在心跳後更新；也可以查詢節點清單：

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. 方法3：面板本地二進位目錄（僅限linux/amd64、linux/arm64）

適用於內網/離線環境。目錄：

```text
<panel data dir>/binaries/active/tervion-agent/
```

預設安裝時，資料目錄是 `<install dir>/data`，因此通常是：

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

範例內容：

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

規則：

- 檔案名稱必須為`tervion-agent-{GOOS}-{GOARCH}`（`GOARCH`是來自`go env GOARCH`的值；`arm`不區分armv6/v7）。
- `VERSION` 包含目標版本，並且必須與二進位檔案報告的版本相符。該目錄中所有平台只有一個 `VERSION` 檔案。
- 每次推送時都會重新掃描目錄，因此在新增或取代二進位檔案後無需重新啟動面板。
- 面板自動計算SHA-256；您不需要提供它。
- UI 是否顯示「從面板更新」取決於面板本身的平台（linux/amd64）是否具有本機二進位。對於其他架構的節點，可能會出現該按鈕，但下載失敗；請改用第 3 節。
- 對於`source=panel`，目標版本來自`VERSION`檔案；請求中的 `version` 不會覆寫它。

部署範例（保持檔案模式`0755`）：

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

從舊版升級的安裝可能仍使用 `corefusion-agent` 目錄和檔案名稱。此面板的掃描器與舊目錄相容，但 `/api/v1/agent/download` 僅提供來自 `tervion-agent` 的檔案。如果面板本地升級返回 404，請將二進位檔案複製到 `tervion-agent` 目錄並更新 `VERSION`。

---

## 5. 方法四：手動更換（任意平台、離線、面板不可用）

手動更換繞過面板推播。適用於一次性工作或非Linux系統。首先備份目前的二進位。

### 5.1 Linux（systemd，新安裝）

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

較舊的安裝可能使用 `/opt/corefusion-agent`、`corefusion-agent.service` 和 `corefusion-agent` 二進位檔案；檢查 `systemctl cat corefusion-agent` 的實際路徑。

### 5.2 容器

Agent 容器內通常沒有 systemd：

1. 找到安裝到容器中的 Agent 二進位路徑。
2. 停止容器。
3. 替換二進位檔案並保留 `.bak`。
4. 啟動容器並檢查日誌中的 `version=`。

### 5.3 macOS / FreeBSD

使用實際的進程管理器（launchd、rc.d、supervisor，...）停止、替換和啟動進程。 Agent建構在這些平台上，但節點核心、防火牆、速率限制和檢查等面板功能依賴Linux工具，且其運作未經官方驗證。

### 5.4 更換後確認

Agent重新連接後，面板目前的Agent版本更新。手動替換不會建立面板端更新任務；這是預期的。

---

## 6. 復原

- 面板推送更新：面板在替換之前建立 `<binary>.bak` 並寫入 `.update-pending` 標記。如果新的二進位檔案以與標記不符的版本開頭，則 Agent 會嘗試從 `.bak` 回滾；如果新的二進位檔案根本無法啟動，請按照第 5 節中的說明手動復原 `.bak`。
- 手動更換：保留自己的`.bak.<timestamp>`；停止該服務，恢復它，然後重新啟動。
- 面板 UI 回滾按鈕適用於面板二進位文件，不適用於 Agent。

---

## 7. 故障排除

| 症狀/錯誤 | 原因 | 行動 |
|-----------------|-------|--------|
| `400 unsupported os/arch` | 對非 linux/amd64 或 linux/arm64 的節點使用面板本地來源 | 使用客製化 URL（第 3 節）或手動更換（第 5 節） |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | 面板本地目錄中沒有該平台的文件 | 新增正確命名的二進位文件，或使用自訂 URL |
| `release vX has no asset tervion-agent-linux-arm` | 官方版本沒有該平台的產物 | 自行建造並使用`download_url` |
| `refuse agent update from untrusted host` | 下載主機不在面板主機/GitHub白名單中 | 使用面板主機或GitHub版本URL |
| `refuse agent update ... over http (https required)` | GitHub主機必須使用HTTPS | 使用 HTTPS URL |
| `checksum unavailable, refusing update` | 未提供 `checksum`，且 `<url>.sha256` 不可達 | 透過`checksum`，或託管匹配的`.sha256` |
| `version mismatch: expected X, got Y` | 請求 `version` 與二進位報告的版本不同 | 將它們與 `-ldflags -X ...Version=` 對齊或修復請求 |
| `server N already on version X` | 目標版本等於節點的目前版本 | 添加自訂後綴，或確認確實需要升級 |
| `update signature rejected` | 節點有`update.public_key`，但指令簽章無效 | 推穿面板API；不要手工製作指令 |
| `server N is offline, cannot push update` | 節點不在線 | 先恢復Agent連接 |
| `server N already has an update in progress` | 正在為此節點運行另一個更新 | 等待它完成或超時（面板側為 40 分鐘） |
| Agent重啟後永不重新連接 | 二進位檔案無法啟動、設定錯誤、連接埠/憑證問題 | 檢查`journalctl -u tervion-agent`；恢復`.bak`並啟動 |

---

## 8. 快速參考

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
