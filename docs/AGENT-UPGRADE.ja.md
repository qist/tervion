<!-- source: AGENT-UPGRADE.md | locale: ja | updated: 2026-12-14 -->
# TERVION Agent アップグレードガイド

> 言語： [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · 日本語 · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> このガイドは、パネルを通じて Agent をアップグレードするオペレーターを対象としています。 linux/amd64 および linux/arm64 以外のプラットフォームと、Agent を自分でビルドすることに重点を置いています。公式リリースには、linux/amd64 および linux/arm64 バイナリのみが同梱されます。他のプラットフォームは自分でビルドして配布する必要があります。

## 最短パス (自作の非公式プラットフォーム)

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

詳細な制約 (ホスト許可リスト、バージョン確認、ロールバック) については、セクション 3 を参照してください。

---

## 1. プラットフォームと利用可能な方法を確認する

Agent はハートビートで `GOOS` / `GOARCH` を報告し、パネルはそれらの値に基づいてアップグレード パッケージを選択します。ノード上で次を実行します。

```bash
uname -s -m
```

パネルは、アップデートをプッシュするときに実際に使用するプラットフォームをログに記録します。

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| プラットフォーム | 正式リリースアセット | パネルローカルバイナリ | カスタムURL | 手動交換 |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| その他 linux GOARCH (arm、386、riscv64、loong64、ppc64le、s390x、…) | ❌ | ❌ (ダウンロードエンドポイントは制限されています) | ✅ | ✅ |
| darwin/amd64、darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd およびその他の Unix | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> パネルローカル配布が制限されている理由: パネル エンドポイント `/api/v1/agent/download` は、`arch=amd64|arm64` を含む `os=linux` のみを受け入れ、ELF ファイルのみを提供します。 `tervion-agent-linux-arm` がディレクトリに配置されている場合でも、エンドポイントは `400 unsupported os/arch` を返します。他のプラットフォームの場合は、セクション 3 のカスタム URL フローを使用するか、セクション 5 の手動置換を使用します。
>
> 現在、Agent は Windows 用にクロスコンパイルすることもできません (一部のプラットフォーム固有のコードが適応されていません)。そのため、Windows はサポート外としてマークされています。

---

## 2. 方法 1: パネル UI からアップグレードする (公式 linux/amd64、linux/arm64)

### 2.1 前提条件

- ノードはパネル内でオンラインになっています。
- 次のいずれか:
 - パネルにはノードのプラットフォーム用のローカル Agent バイナリがあります (セクション 4 を参照)。または
 - パネルは GitHub リリースに到達できます (または、[システム設定] → [GitHub 高速化] で動作チャネルを設定しています)。

### 2.2 手順

1. [ノード管理] を開き、ターゲット ノードの詳細を開きます。
2. Agent アップデート カードで、現在の Agent バージョンを確認します。
3. ソースを選択してください:
 - パネルから更新: パネルローカルバイナリを使用します (パネルローカルバージョンがその横に表示されます)。
 - GitHub から更新: リリースを選択します (パネルはノードのプラットフォームの `tervion-agent-{os}-{arch}` アセットを解決します)。
4. 「更新」をクリックします。 Agent はパッケージをダウンロードし、SHA-256 を検証し、現在のバイナリを `<binary>.bak` としてバックアップし、自身を再起動します。
5. Agent が再接続するまで待ちます。ノード上ですでに実行されているコア/プロキシはリサイクルされません (systemd ユニットは `KillMode=process` を使用します)。
6. アップデートが完了すると、現在の Agent バージョンがターゲット バージョンに変わります。

### 2.3 一括アップグレード

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: 各ノードは、独自の OS/アーキテクチャの公式アセットを解決します。
- `source=panel`: パネルローカルバイナリを使用します。
- `download_url` をバッチ エンドポイントに渡さないでください。1 つの URL がすべてのノードに使用され、すべてのノードが同じプラットフォームを共有するクラスターにのみ適合します。

---

## 3. 方法 2: Agent を自分でビルドし、パネルに押し込みます (他のプラットフォームに推奨)

パネルの `update-agent` API は明示的な `download_url` + `checksum` を受け入れるため、ビルドおよびホストできるプラットフォームはパネルを通じてアップグレードできます。

### 3.1 ビルド

linux/arm (armv7) の例:

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` は、リポジトリ Makefile の Agent ビルドと一致します。
- linux/arm64 の場合は、`GOARCH=arm64` を使用します。 linux/386 の場合は、`GOARCH=386` を使用します。
- macOS: `GOOS=darwin GOARCH=arm64` (Agent はビルドされますが、ファイアウォール、レート制限、コア管理などの Linux のみの機能は利用できません。実行は正式に検証されていません)。
- バージョン文字列を制御する必要があります。`-X ...Version=` を指定しないと、バイナリはリポジトリに埋め込まれたバージョンを報告します (`internal/constants/version` を参照)。ノードの現在のバージョンとの衝突を避けるために、カスタム ビルドにサフィックスを追加します。

### 3.2 バージョンはパネルのリクエストと一致する必要があります

パネルはリクエスト内の `version` をターゲット バージョンとして使用し、再接続後に新しい Agent が報告するバージョンによって成功を確認します。したがって:

- リクエスト `version` は、新しいバイナリの起動ログ内の `version=` 値と一致する必要があります。

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- ターゲット バージョンがノードの現在のバージョンと等しい場合、パネルはプッシュを拒否します: `server N already on version ...`。
- カスタム ビルドの場合は、`-ldflags "-X ...Version=v1.1.2+custom.1"` を使用し、リクエストで `v1.1.2+custom.1` を送信します。これにより、プッシュが強制されると同時に、パネルがそれを確認できるようになります。

### 3.3 バイナリをホストする (ノードは許可されたホストからバイナリをダウンロードできる必要があります)

Agent は次からのみアップデートをダウンロードします。

- パネル自身のホスト: `panel.host`、`panel.public_host`、`panel.grpc_host` (ノードの `/opt/tervion-agent/config.yaml` を参照)。
- ループバック アドレス (ローカル テスト)。
- GitHub ホスト (HTTPS が必要): `github.com`、`api.github.com`、`objects.githubusercontent.com`、`raw.githubusercontent.com`、`codeload.github.com`、`release-assets.githubusercontent.com`。

他のサードパーティ ホストは拒否されます。

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> GitHub アクセラレーション URL (`https://gh-proxy.com/https://github.com/...` など) を `download_url` として直接使用しないでください。そのホストは許可リストに含まれていません。オリジナルの `https://github.com/...` URL を使用してください。 Agent は、独自の GitHub アクセラレーション設定に従ってそれを書き換えます。

2 つの一般的なホスティング オプション:

A. GitHub リリース (GitHub に到達できるノードに推奨)

任意のパブリック リポジトリにリリースを作成し、バイナリと一致する `.sha256` ファイルをアップロードし、アセット ダウンロード URL (リリース ページ URL ではありません) を使用します。

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

B. パネルと同じホスト

Agent 構成の `panel.host` / `public_host` / `grpc_host` と同じホストからファイルを提供します。簡単なテストの場合:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

URL: `http://<panel-host>:18080/tervion-agent-linux-arm` をダウンロードします。
ホスト名は、Agent 構成と正確に一致する必要があります (IP とドメイン名は交換できません)。ノードのファイアウォールがポートを許可していることを確認してください。

### 3.4 チェックサムを計算する

Agent は、SHA-256 なしのアップデートを拒否します。それを計算します(macOSでは`shasum -a 256`を使用します):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

リクエストで `checksum` を渡すのが最も簡単なオプションです。省略した場合、Agent は `<download_url>.sha256` をフェッチします (裸の 64 16 進文字列または `sha256sum` スタイルの行は両方とも機能します)。

### 3.5 パネル API を呼び出します。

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

注:

- `download_url` が設定されている場合は、`version` が必要です。 `source` は単なるラベルであり、アセットの選択には影響しません。
- プラットフォームごとに異なる URL があります。一度に 1 つのノードをプッシュします。プラットフォーム固有のパッケージにはバッチ エンドポイントを使用しないでください。
- ノードに `update.public_key` が構成されている場合、パネルはチェックサムに自動的に署名します。手動で作成された gRPC コマンドは、署名が偽造できないため拒否されます。

### 3.6 進行状況を監視する

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

タスクの状態: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`。

- `done` は、再接続後に Agent が報告するバージョンによって確認されます。
- パネル側のタスクは 40 分後にタイムアウトし、最大 3 回の試行が可能です (初回 + 2 回の再試行)。
- UI の現在の Agent バージョンは、ハートビート後に更新されます。ノード リストをクエリすることもできます。

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. 方法 3: パネルローカルのバイナリ ディレクトリ (linux/amd64、linux/arm64 のみ)

イントラネット/オフライン環境に適しています。ディレクトリ:

```text
<panel data dir>/binaries/active/tervion-agent/
```

デフォルトのインストールでは、データ ディレクトリは `<install dir>/data` であるため、通常は次のようになります。

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

内容例：

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

ルール:

- ファイル名は `tervion-agent-{GOOS}-{GOARCH}` である必要があります (`GOARCH` は `go env GOARCH` の値です。`arm` は armv6/v7 を区別しません)。
- `VERSION` にはターゲット バージョンが含まれており、バイナリがレポートするバージョンと一致する必要があります。ディレクトリ内のすべてのプラットフォームに対して `VERSION` ファイルは 1 つだけです。
- ディレクトリはプッシュのたびに再スキャンされるため、バイナリの追加または置換後にパネルを再起動する必要はありません。
- パネルは SHA-256 を自動的に計算します。提供する必要はありません。
- UI に [パネルから更新] が表示されるかどうかは、パネル独自のプラットフォーム (linux/amd64) にローカル バイナリがあるかどうかによって異なります。他のアーキテクチャ上のノードの場合、ボタンが表示される場合がありますが、ダウンロードは失敗します。代わりにセクション 3 を使用してください。
- `source=panel` の場合、ターゲット バージョンは `VERSION` ファイルから取得されます。リクエスト内の `version` はそれをオーバーライドしません。

導入例 (ファイル維持モード `0755`):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

古いバージョンからアップグレードされたインストールでは、依然として `corefusion-agent` ディレクトリとファイル名が使用される場合があります。パネルのスキャナーはレガシー ディレクトリと互換性がありますが、`/api/v1/agent/download` は `tervion-agent` からのファイルのみを提供します。パネルローカルのアップグレードで 404 が返された場合は、バイナリを `tervion-agent` ディレクトリにコピーし、`VERSION` を更新します。

---

## 5. 方法 4: 手動交換 (任意のプラットフォーム、オフライン、パネルは利用不可)

手動交換ではパネルを押す必要がなくなります。単発の作業や Linux 以外のシステムに適しています。まず現在のバイナリをバックアップします。

### 5.1 Linux (systemd、新規インストール)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

古いインストールでは、`/opt/corefusion-agent`、`corefusion-agent.service`、および `corefusion-agent` バイナリが使用される場合があります。実際のパスについては、`systemctl cat corefusion-agent` を確認してください。

### 5.2 コンテナ

Agent は通常、コンテナー内に systemd を持ちません。

1. コンテナにマウントされている Agent バイナリ パスを見つけます。
2. コンテナを停止します。
3. バイナリを置き換えて、`.bak` を保持します。
4. コンテナを起動し、ログの `version=` を確認します。

### 5.3 macOS / FreeBSD

実際のプロセス マネージャー (launchd、rc.d、supervisor など) を使用して、プロセスを停止、置換、および開始します。 Agent はこれらのプラットフォーム上にビルドされていますが、ノード コア、ファイアウォール、レート制限、チェックなどのパネル機能は Linux ツールに依存しており、その実行は正式に検証されていません。

### 5.4 交換後の確認

Agent が再接続すると、パネルの現在の Agent バージョンが更新されます。手動交換では、パネル側の更新タスクは作成されません。これは予想されることです。

---

## 6. ロールバック

- パネルプッシュ更新: パネルは、置換する前に `<binary>.bak` を作成し、`.update-pending` マーカーを書き込みます。新しいバイナリがマーカーと一致しないバージョンで始まる場合、Agent は `.bak` からのロールバックを試みます。新しいバイナリがまったく起動できない場合は、セクション 5 の説明に従って、`.bak` を手動で復元します。
- 手動交換: 独自の `.bak.<timestamp>` を保管してください。サービスを停止し、復元して、再度開始します。
- パネル UI ロールバック ボタンは、Agent ではなく、パネル バイナリに適用されます。

---

## 7. トラブルシューティング

| 症状・エラー | 原因 | アクション |
|-----------------|-------|--------|
| `400 unsupported os/arch` | linux/amd64 または linux/arm64 ではないノードのパネルローカル ソースの使用 | カスタム URL (セクション 3) または手動交換 (セクション 5) を使用します。 |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | パネルローカルディレクトリにそのプラットフォーム用のファイルがありません | 正しい名前のバイナリを追加するか、カスタム URL を使用してください |
| `release vX has no asset tervion-agent-linux-arm` | 公式リリースにはそのプラットフォーム用のアセットがありません | 自分でビルドして `download_url` を使用します |
| `refuse agent update from untrusted host` | ダウンロード ホストがパネルホスト/GitHub ホワイトリストに含まれていません | パネル ホストまたは GitHub リリース URL を使用してください |
| `refuse agent update ... over http (https required)` | GitHub ホストは HTTPS を使用する必要があります | HTTPS URL を使用してください |
| `checksum unavailable, refusing update` | `checksum` が提供されておらず、`<url>.sha256` に到達できません | `checksum` を渡すか、一致する `.sha256` をホストします |
| `version mismatch: expected X, got Y` | リクエスト `version` はバイナリが報告するバージョンと異なります | `-ldflags -X ...Version=` と一致させるか、リクエストを修正してください |
| `server N already on version X` | ターゲット バージョンはノードの現在のバージョンと同じです | カスタムサフィックスを追加するか、アップグレードが本当に必要であることを確認してください |
| `update signature rejected` | ノードには `update.public_key` がありますが、コマンド署名が無効です | パネル API を押し込みます。コマンドを手作りしないでください |
| `server N is offline, cannot push update` | ノードはオンラインではありません | まず Agent 接続を復元します |
| `server N already has an update in progress` | このノードに対して別の更新が実行されています | 終了するまで待つかタイムアウトします（パネル側で40分） |
| Agent が再起動後に再接続しない | バイナリを開始できない、構成が間違っている、ポート/証明書の問題 | `journalctl -u tervion-agent`をチェックしてください。 `.bak`を復元して開始します |

---

## 8. クイックリファレンス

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
