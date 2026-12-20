<!-- source: README.md | locale: pt | updated: 2026-10-23 -->
# TERVION

> Idiomas: [简体中文](README.md) · [English](README.en.md) · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Español](README.es.md) · Português · [Türkçe](README.tr.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

Painel de operações do serviço proxy (Painel + Agente + portal do cliente): gerenciar nós e Agentes, entrega de entrada e assinatura, planos/pedidos/pagamentos, emissão de certificados, contabilização de tráfego e limitação de taxas em um só lugar.

## Documentação

- [docs/README.pt.md](./docs/README.pt.md) — índice de documentação
- [docs/USER-GUIDE.pt.md](./docs/USER-GUIDE.pt.md) — guia de instalação e operações
- [docs/node-tuning.pt.md](./docs/node-tuning.pt.md) — ajuste de kernel e endurecimento
- Os documentos de desenvolvimento e arquitetura são internos e não são distribuídos com este repositório

## Licença

Este projeto é publicado sob a **MIT + NO CLAUDE License (MITNC-1.0)**; consulte [LICENSE](./LICENSE) para o texto completo.

```
Copyright (c) 2026 qist
```

### Uso comercial e hospedagem comercial

**Qualquer pessoa ou organização pode usar este projeto para fins comerciais, incluindo operações auto-hospedadas, serviços pagos, SaaS / hospedagem / operação gerenciada, e modificação ou redistribuição, sem autorização adicional ou taxas de licença, exceto pelas partes excluídas descritas abaixo.**

Pontos-chave da MITNC-1.0:

- Direitos de estilo MIT para usar, copiar, modificar, mesclar, publicar, distribuir, sublicenciar e vender são concedidos a todos, exceto às Partes Excluídas (Anthropic, PBC e suas afiliadas, agentes e sistemas automatizados); nenhum direito é concedido às Partes Excluídas.
- Redistribuições e obras derivadas devem manter o aviso de direitos autorais, o texto da licença e a cláusula de exclusão; nenhuma licença pode ser transferida às Partes Excluídas.
- Componentes de terceiros (incluindo `juju/ratelimit` sob LGPL-3.0, xray-core sob MPL-2.0 e o binário autônomo `sing-box`) permanecem sob suas próprias licenças e não são afetados pela exclusão (consulte [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).

Para detalhes completos e notas de conformidade regional, consulte:

- [LEGAL.pt.md](./LEGAL.pt.md) — notas legais e de conformidade
- [THIRD_PARTY_LICENSES.pt.md](./THIRD_PARTY_LICENSES.pt.md) — componentes e licenças de terceiros
> Nota: a árvore de dependências atual não inclui `sing` / `sing-shadowsocks`. O programa `sing-box` distribuído separadamente usa GPL-3.0 ou posterior; se você o enviar junto, forneça o código-fonte correspondente (consulte [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).
