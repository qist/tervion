# TERVION

> 语言： 简体中文 · [English](README.en.md) · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Español](README.es.md) · [Português](README.pt.md) · [Türkçe](README.tr.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

代理服务运营管理面板（Panel + Agent + 客户端门户）：集中管理节点与 Agent、入站与订阅下发、套餐/订单/支付、证书签发、流量统计与限流。

## 界面预览

> 截图取自测试环境，IP、域名、邮箱、节点名等均已脱敏。

| 仪表盘 | 节点管理 |
|:---:|:---:|
| [![仪表盘](./docs/screenshots/dashboard.png)](./docs/screenshots/dashboard.png) | [![节点管理](./docs/screenshots/node-servers.png)](./docs/screenshots/node-servers.png) |

| 分流资源（直连域名） | 分流资源（WAF 全局规则） |
|:---:|:---:|
| [![直连域名](./docs/screenshots/services-domains.png)](./docs/screenshots/services-domains.png) | [![WAF 全局规则](./docs/screenshots/services-waf.png)](./docs/screenshots/services-waf.png) |

| 订阅中心 | 套餐模板 |
|:---:|:---:|
| [![订阅中心](./docs/screenshots/subscriptions.png)](./docs/screenshots/subscriptions.png) | [![套餐模板](./docs/screenshots/plans.png)](./docs/screenshots/plans.png) |

| 审计日志 | 运行控制台 |
|:---:|:---:|
| [![审计日志](./docs/screenshots/audit.png)](./docs/screenshots/audit.png) | [![运行控制台](./docs/screenshots/runtime.png)](./docs/screenshots/runtime.png) |

## 文档

- [docs/README.md](./docs/README.md) — 文档索引（[English](./docs/README.en.md) / [繁體中文](./docs/README.zh-TW.md)）
- [docs/USER-GUIDE.md](./docs/USER-GUIDE.md) — 安装部署与操作手册（[English](./docs/USER-GUIDE.en.md)）
- [docs/node-tuning.md](./docs/node-tuning.md) — 内核调优与安全加固
- [docs/I18N.md](./docs/I18N.md) — 文档多语言规范
- 文档提供 16 种语言（简体中文 / English / 繁體中文 等），入口见 `docs/README.md`
- 开发与架构文档为内部资料，不随本仓库分发

## 许可证

本项目以 **MIT + No Capture License (MITNC-1.1)**（source-available，非 OSI 开源）发布，全文见 [LICENSE](./LICENSE)。

```
Copyright (c) 2026 qist
```

### 商业使用与商业托管

**允许任何个人或组织将本项目用于商业目的，包括自建运营、收费服务、SaaS / 托管 / 代运维，以及二次开发与分发；除下述排除对象外，无需另行授权或支付许可费。**

MITNC-1.1 要点：

- 除 Excluded Party 外，授予 MIT 式使用、复制、修改、合并、发布、分发、再许可和销售权利；Excluded Party 指在公开可获取的第三方作品上训练或委托训练通用/基础 AI 模型，并对其模型实施「不对称研究限制」或「不对称 VIP 门控」的实体（含其控制集团、代表其行事的人员，以及为相关模型提供托管或分发服务的中介）；停止相关行为连续 30 天后可恢复未来权利。
- 再分发或衍生作品（含由本项目衍生的数据集、基准与微调权重）须保留版权声明、完整许可文本（含第 1、2 节）与 SPDX 标识；不得向 Excluded Party 传递许可；文本与数据挖掘权利明确保留。
- 第三方组件（含 LGPL-3.0 的 `juju/ratelimit`、MPL-2.0 的 xray-core 等，以及独立 `sing-box` 二进制）适用各自许可证，不受排除条款影响，见 [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)。

完整说明、地区合规提示见：

- [LEGAL.md](./LEGAL.md) — 法律与合规说明
- [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md) — 第三方组件与许可证
> 注意：当前依赖树中不含 `sing` / `sing-shadowsocks`。随产品分发的独立 `sing-box` 程序采用 GPL-3.0-or-later；若一并分发，需提供对应源码，见 [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)。
