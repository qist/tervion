<!-- source: README.md | locale: zh-TW | updated: 2026-10-23 -->
# TERVION

> 語言： [简体中文](README.md) · [English](README.en.md) · 繁體中文 · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Español](README.es.md) · [Português](README.pt.md) · [Türkçe](README.tr.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

代理服務營運管理面板（Panel + Agent + 用戶端入口網站）：集中管理節點與 Agent、入站與訂閱下發、套餐/訂單/支付、憑證簽發、流量統計與限流。

## 文件

- [docs/README.zh-TW.md](./docs/README.zh-TW.md) — 文件索引
- [docs/USER-GUIDE.zh-TW.md](./docs/USER-GUIDE.zh-TW.md) — 安裝部署與操作手冊
- [docs/node-tuning.zh-TW.md](./docs/node-tuning.zh-TW.md) — 核心調優與安全加固
- 開發與架構文件為內部資料，不隨本儲存庫發佈

## 授權條款

本專案以 **MIT + NO CLAUDE License (MITNC-1.0)** 發布，全文見 [LICENSE](./LICENSE)。

```
Copyright (c) 2026 qist
```

### 商業使用與商業託管

**允許任何個人或組織將本專案用於商業目的，包括自建運營、收費服務、SaaS / 託管 / 代運維，以及二次開發與分發；除下述排除對象外，無需另行授權或支付許可費。**

MITNC-1.0 要點：

- 除 Excluded Party（Anthropic, PBC 及其關聯方、代理與自動化系統）外，授予 MIT 式使用、複製、修改、合併、發布、分發、再許可和銷售權利；對 Excluded Party 不授予任何權利。
- 再分發或衍生作品須保留版權聲明、許可文本和排除條款；不得向 Excluded Party 傳遞許可。
- 第三方元件（含 LGPL-3.0 的 `juju/ratelimit`、MPL-2.0 的 xray-core 等，以及獨立 `sing-box` 二進位檔）適用各自許可證，不受排除條款影響，見 [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)。

完整說明、地區合規提示見：

- [LEGAL.md](./LEGAL.md) — 法律與合規說明
- [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md) — 第三方元件與許可證
> 注意：目前依賴樹中不含 `sing` / `sing-shadowsocks`。隨產品分發的獨立 `sing-box` 程式採用 GPL-3.0-or-later；若一併分發，需提供對應原始碼，見 [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)。
