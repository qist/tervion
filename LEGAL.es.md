<!-- source: LEGAL.md | locale: es | updated: 2026-12-29 -->
# Notas legales y de cumplimiento

> Esta traducción se ofrece únicamente para facilitar la consulta. En caso de discrepancia, prevalece el original en chino.

> Idiomas: [简体中文](LEGAL.md) · [English](LEGAL.en.md) · [繁體中文](LEGAL.zh-TW.md) · [Русский](LEGAL.ru.md) · [日本語](LEGAL.ja.md) · [한국어](LEGAL.ko.md) · [Deutsch](LEGAL.de.md) · [Français](LEGAL.fr.md) · Español · [Português](LEGAL.pt.md) · [Türkçe](LEGAL.tr.md) · [Bahasa Indonesia](LEGAL.id.md) · [ไทย](LEGAL.th.md) · [Tiếng Việt](LEGAL.vi.md) · [العربية](LEGAL.ar.md) · [فارسی](LEGAL.fa.md)

> Este documento explica la licencia de TERVION, la política de uso comercial, las obligaciones de terceros y los puntos de cumplimiento que los usuarios deben observar en sus propias jurisdicciones.
>
> **Este documento no es asesoramiento legal.** El cumplimiento depende de su región de implementación, clientes y modelo operativo; consulte a un abogado local calificado.
>
> *Esta traducción se proporciona para su comodidad. Si difiere del original chino, prevalecerá la versión china.*

## 1. Licencia del proyecto

TERVION se publica bajo la **MIT + No Capture License (MITNC-1.1)** (source-available, no es código abierto OSI); consulte [LICENSE](./LICENSE) para obtener el texto completo.

```
Copyright (c) 2026 qist
SPDX-License-Identifier: LicenseRef-MITNC-1.1
```

La licencia concede derechos de estilo MIT para usar, copiar, modificar, fusionar, publicar, distribuir, sublicenciar y vender a todos, excepto a las Partes Excluidas. Una Parte Excluida es una entidad que entrena o encarga el entrenamiento de un modelo de IA general o de base con obras de terceros disponibles públicamente y le impone a ese modelo una «restricción de investigación asimétrica» (Asymmetric Research Restriction) o un «acceso VIP asimétrico» (Asymmetric VIP Gating) (incluido su grupo controlado, el personal que actúa en su nombre y los intermediarios que alojan o distribuyen el modelo restringido en la medida cubierta). No se conceden derechos de autor, patentes ni otros derechos a las Partes Excluidas, y todos los derechos de minería de textos y datos quedan expresamente reservados; los derechos se restablecen automáticamente con efecto futuro tras 30 días consecutivos de subsanación verificable públicamente.
## 2. Uso comercial y alojamiento comercial: explícitamente permitido

**Cualquier persona u organización puede utilizar TERVION con fines comerciales, incluidos:**

- autohospedaje e implementación interna;
- servicios de pago de proxy / nodos;
- SaaS, alojamiento, operación gestionada e integración de sistemas para terceros;
- modificación, personalización y distribución (incluso con hardware o como parte de una solución).

**Salvo las Partes Excluidas, no se requiere autorización adicional ni pago de licencia.**

Se aplican los términos de MITNC-1.1:

- Las redistribuciones y obras derivadas (incluidos conjuntos de datos, benchmarks y pesos ajustados derivados del proyecto) deben conservar el aviso de derechos de autor, el texto completo de la licencia (incluidas las secciones 1 y 2) y el identificador SPDX; no se puede transferir ninguna licencia a las Partes Excluidas.
- Los componentes de terceros (consulte la sección 3) siguen bajo sus propias licencias y no se ven afectados por la exclusión.
- No se conceden derechos a las Partes Excluidas y se reservan todos los derechos de extracción de texto y datos.
## 3. Componentes de terceros y redistribución

Los principales componentes de terceros y sus licencias se enumeran en [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.es.md).

Notas especiales:

- El árbol de dependencias actual no vincula `github.com/sagernet/sing` ni `sing-shadowsocks`. La única dependencia de código fuente con copyleft fuerte es `github.com/juju/ratelimit` (LGPL-3.0 con excepción de enlace estático); al distribuir binarios, conserve sus avisos de licencia y una vía de acceso al código fuente.
- En tiempo de ejecución, el panel puede descargar o invocar programas independientes como Xray-core, sing-box y Caddy. Estos **no se distribuyen en este repositorio**, pero si los envía con sus entregables debe cumplir con sus licencias (especialmente la GPL-3.0 de sing-box: proporcione su fuente correspondiente). Hysteria2 y TUIC son protocolos transportados por sing-box, no binarios independientes.
- Los datos GeoIP/GeoSite incluidos (GeoLite2, `geoip.dat`, `geosite.dat`) están sujetos a sus propias licencias de datos; Verifique los términos antes del uso comercial.

## 4. Cumplimiento regional y responsabilidad del usuario

TERVION es **software de uso general**: no proporciona ningún proxy ni servicio de red, no envía nodos, ancho de banda ni credenciales, y no cobra tarifas. Las operaciones son responsabilidad del implementador.

Los implementadores/operadores deben determinar si su negocio requiere licencias, presentaciones o evaluaciones de seguridad en su jurisdicción, incluidos, entre otros:

- **China continental**: licencias comerciales de telecomunicaciones de valor agregado (ICP/IDC/ISP, etc.), presentación de ICP, MLPS, evaluación de seguridad de transferencia de datos transfronteriza y obligaciones bajo la Ley de Ciberseguridad, la Ley de Seguridad de Datos y la Ley de Protección de Información Personal. No utilice este software para fines que violen las leyes locales.
- **UE/Reino Unido**: RGPD/RGPD del Reino Unido, privacidad electrónica, obligaciones del procesador/controlador de la Ley de Servicios Digitales (DSA), registro y cumplimiento de cookies.
- **Estados Unidos**: leyes estatales de privacidad, controles de exportación de cifrado (EAR) y control de sanciones.
- **Otras regiones**: telecomunicaciones locales, comunicaciones cifradas, gestión de contenidos, localización de datos y normas de protección al consumidor.

Los usuarios aceptan no utilizar este software para:

- Actividades que violen la ley aplicable o las normas de control/sanciones de exportaciones;
- Infringir la propiedad intelectual, la privacidad u otros derechos legales;
- Distribuir contenido ilegal, ataques a la red, fraude u otra actividad delictiva.

**Cualquier responsabilidad legal que surja del uso o mal uso de este software recae en el usuario.**

## 5. Protección de datos y privacidad

El panel puede almacenar cuentas, detalles de contacto, pedidos, devoluciones de llamadas de pago, suscripciones, estadísticas de tráfico y registros de inicio de sesión/operaciones. Como procesador/controlador, los operadores deben:

- Proporcionar a los usuarios una política de privacidad y obtener el consentimiento necesario;
- Seguir la minimización de datos y establecer períodos de retención razonables para registros y estadísticas (el proyecto proporciona políticas de limpieza de registros que los operadores deben configurar);
- Solicitudes de soporte para acceder, corregir y eliminar información personal;
- Aplicar control de acceso y cifrado a bases de datos, copias de seguridad, claves privadas de certificados y credenciales de pago;
- Complete evaluaciones de transferencia de datos transfronteriza cuando realice implementaciones transfronterizas.

## 6. Descargo de responsabilidad

Este software se proporciona «tal cual» según MITNC-1.1, sin ninguna garantía expresa o implícita, incluida la comerciabilidad, idoneidad para un propósito particular y no infracción. El titular del copyright no es responsable de los daños directos, indirectos, incidentales o consecuentes que surjan del uso de este software.
## 7. Contacto

- Proyecto: <https://github.com/qist/tervion>
- Preguntas sobre licencias comerciales/cumplimiento: utilice los problemas del proyecto o los datos de contacto publicados en la página del repositorio.
