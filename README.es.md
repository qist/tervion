<!-- source: README.md | locale: es | updated: 2026-10-23 -->
# TERVION

> Idiomas: [简体中文](README.md) · [English](README.en.md) · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · Español · [Português](README.pt.md) · [Türkçe](README.tr.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

Panel de operaciones del servicio proxy (Panel + Agente + portal de clientes): administre nodos y Agentes, entrega entrante y de suscripciones, planes/pedidos/pagos, emisión de certificados, contabilidad de tráfico y limitación de tarifas desde un solo lugar.

## Documentación

- [docs/README.es.md](./docs/README.es.md) — índice de documentación
- [docs/USER-GUIDE.es.md](./docs/USER-GUIDE.es.md) — guía de instalación y funcionamiento
- [docs/node-tuning.es.md](./docs/node-tuning.es.md) — ajuste del kernel y endurecimiento
- Los documentos de desarrollo y arquitectura son internos y no se distribuyen con este repositorio.

## Licencia

Este proyecto se publica bajo la **MIT + NO CLAUDE License (MITNC-1.0)**; consulte [LICENSE](./LICENSE) para obtener el texto completo.

```
Copyright (c) 2026 qist
```

### Uso comercial y alojamiento comercial

**Cualquier persona u organización puede utilizar este proyecto con fines comerciales, incluidas operaciones autohospedadas, servicios de pago, SaaS / alojamiento / operación gestionada, y modificación o redistribución, sin autorización adicional ni tarifas de licencia, salvo las partes excluidas descritas a continuación.**

Puntos clave de MITNC-1.0:

- Se conceden derechos de estilo MIT para usar, copiar, modificar, fusionar, publicar, distribuir, sublicenciar y vender a todos salvo las Partes Excluidas (Anthropic, PBC y sus afiliados, agentes y sistemas automatizados); no se conceden derechos a las Partes Excluidas.
- Las redistribuciones y obras derivadas deben conservar el aviso de copyright, el texto de la licencia y la cláusula de exclusión; no se puede transferir la licencia a las Partes Excluidas.
- Los componentes de terceros (incluidos `juju/ratelimit` bajo LGPL-3.0, xray-core bajo MPL-2.0 y el binario independiente `sing-box`) siguen bajo sus propias licencias y no se ven afectados por la exclusión (consulte [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).

Para obtener detalles completos y notas de cumplimiento regional, consulte:

- [LEGAL.es.md](./LEGAL.es.md) — notas legales y de cumplimiento
- [THIRD_PARTY_LICENSES.es.md](./THIRD_PARTY_LICENSES.es.md) — componentes y licencias de terceros
> Nota: el árbol de dependencias actual no incluye `sing` / `sing-shadowsocks`. El programa `sing-box` que se distribuye por separado usa GPL-3.0 o posterior; si lo incluye en su entrega, proporcione el código fuente correspondiente (consulte [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).
