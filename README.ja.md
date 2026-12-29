<!-- source: README.md | locale: ja | updated: 2026-12-29 -->
# TERVION

> 言語： [简体中文](README.md) · [English](README.en.md) · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · 日本語 · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Español](README.es.md) · [Português](README.pt.md) · [Türkçe](README.tr.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

プロキシ サービス操作パネル (パネル + エージェント + クライアント ポータル): ノードとエージェント、インバウンドとサブスクリプションの配信、プラン/注文/支払い、証明書の発行、トラフィック アカウンティング、およびレート制限を 1 か所から管理します。

## ドキュメント

- [docs/README.ja.md](./docs/README.ja.md) — ドキュメントのインデックス
- [docs/USER-GUIDE.ja.md](./docs/USER-GUIDE.ja.md) — インストールおよび操作ガイド
- [docs/node-tuning.ja.md](./docs/node-tuning.ja.md) — カーネルチューニングとセキュリティ強化
- 開発およびアーキテクチャのドキュメントは内部にあり、このリポジトリでは配布されません

## ライセンス

このプロジェクトは **MIT + No Capture License (MITNC-1.1)**（source-available、OSI オープンソースではありません）で公開されています。全文は [LICENSE](./LICENSE) を参照してください。

```
Copyright (c) 2026 qist
```

### 商用利用および商用ホスティング

**個人または組織は、セルフホスティング、有料サービス、SaaS / ホスティング / マネージド運用、改変および再配布を含む商用目的で本プロジェクトを利用できます。下記の除外対象を除き、追加の許諾やライセンス料は不要です。**

MITNC-1.1 の要点：

- Excluded Parties を除くすべての人に、使用、複製、改変、結合、公開、配布、再ライセンス、販売の MIT 型権利を付与します。Excluded Parties とは、公開された第三者の著作物を用いて汎用または基盤 AI モデルを学習または学習を委託し、そのモデルに対して「非対称研究制限（Asymmetric Research Restriction）」または「非対称 VIP ゲーティング（Asymmetric VIP Gating）」を課す主体（その支配グループ、そのために行動する人員、および対象範囲内で制限モデルをホストまたは配布する仲介者を含む）を指します。是正を 30 日間連続して行うと、将来に向けて権利が回復します。
- 再配布物および派生作品（本プロジェクトから派生したデータセット、ベンチマーク、微調整済み重みを含む）には、著作権表示、完全なライセンス本文（第 1 節および第 2 節を含む）、SPDX 識別子を保持する必要があります。Excluded Parties へのライセンス移転は禁止されます。テキストおよびデータマイニングの権利は明示的に留保されます。
- サードパーティ製コンポーネント（LGPL-3.0 の `juju/ratelimit`、MPL-2.0 の xray-core、独立した `sing-box` バイナリなど）は各自のライセンスに従い、除外条項の影響を受けません（[THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md) を参照）。

詳細および地域ごとのコンプライアンス情報は以下を参照してください：

- [LEGAL.ja.md](./LEGAL.ja.md) — 法的およびコンプライアンスに関する注意
- [THIRD_PARTY_LICENSES.ja.md](./THIRD_PARTY_LICENSES.ja.md) — サードパーティ製コンポーネントとライセンス
> 注：現在の依存ツリーには `sing` / `sing-shadowsocks` は含まれません。別途配布される `sing-box` は GPL-3.0 以降です。同梱する場合は対応するソースを提供してください（[THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md) を参照）。
