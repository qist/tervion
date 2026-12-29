<!-- source: LEGAL.md | locale: pt | updated: 2026-12-29 -->
# Notas Legais e de Conformidade

> Esta tradução é fornecida apenas para conveniência. Em caso de divergência, prevalece o original em chinês.

> Idiomas: [简体中文](LEGAL.md) · [English](LEGAL.en.md) · [繁體中文](LEGAL.zh-TW.md) · [Русский](LEGAL.ru.md) · [日本語](LEGAL.ja.md) · [한국어](LEGAL.ko.md) · [Deutsch](LEGAL.de.md) · [Français](LEGAL.fr.md) · [Español](LEGAL.es.md) · Português · [Türkçe](LEGAL.tr.md) · [Bahasa Indonesia](LEGAL.id.md) · [ไทย](LEGAL.th.md) · [Tiếng Việt](LEGAL.vi.md) · [العربية](LEGAL.ar.md) · [فارسی](LEGAL.fa.md)

> Este documento explica a licença do TERVION, a política de uso comercial, as obrigações de terceiros e os pontos de conformidade que os usuários devem observar em suas próprias jurisdições.
>
> **Este documento não constitui aconselhamento jurídico.** A conformidade depende da região de implantação, dos clientes e do modelo operacional; consulte um advogado local qualificado.
>
> *Esta tradução é fornecida por conveniência. Se for diferente do original chinês, a versão chinesa prevalecerá.*

## 1. Licença do projeto

TERVION é publicado sob a **MIT + No Capture License (MITNC-1.1)** (source-available, não é código aberto OSI); consulte [LICENSE](./LICENSE) para o texto completo.

```
Copyright (c) 2026 qist
SPDX-License-Identifier: LicenseRef-MITNC-1.1
```

A licença concede direitos de estilo MIT para usar, copiar, modificar, mesclar, publicar, distribuir, sublicenciar e vender a todos, exceto às Partes Excluídas. Uma Parte Excluída é uma entidade que treina ou contrata o treinamento de um modelo de IA de uso geral ou de base com obras de terceiros disponíveis publicamente e impõe a esse modelo uma «Restrição Assimétrica à Pesquisa» (Asymmetric Research Restriction) ou um «Acesso VIP Assimétrico» (Asymmetric VIP Gating) (incluindo seu grupo controlado, o pessoal que atua em seu nome e os intermediários que hospedam ou distribuem o modelo restrito na medida abrangida). Nenhum direito autoral, de patente ou outro é concedido às Partes Excluídas, e todos os direitos de mineração de texto e dados ficam expressamente reservados; os direitos são restabelecidos automaticamente em caráter prospectivo após 30 dias consecutivos de correção publicamente verificável.
## 2. Uso comercial e hospedagem comercial: explicitamente permitido

**Qualquer pessoa ou organização pode usar TERVION para fins comerciais, incluindo:**

- auto-hospedagem e implantação interna;
- serviços pagos de proxy / nodes;
- SaaS, hospedagem, operação gerenciada e integração de sistemas para terceiros;
- modificação, personalização e distribuição (inclusive com hardware ou como parte de uma solução).

**Exceto pelas Partes Excluídas, nenhuma autorização adicional ou taxa de licença é necessária.**

Os termos da MITNC-1.1 se aplicam:

- Redistribuições e obras derivadas (incluindo conjuntos de dados, benchmarks e pesos ajustados derivados do projeto) devem manter o aviso de direitos autorais, o texto completo da licença (incluindo as Seções 1 e 2) e o identificador SPDX; nenhuma licença pode ser transferida às Partes Excluídas.
- Componentes de terceiros (consulte a seção 3) permanecem sob suas próprias licenças e não são afetados pela exclusão.
- Nenhum direito é concedido às Partes Excluídas e todos os direitos de extração de texto e dados ficam reservados.
## 3. Componentes de terceiros e redistribuição

Os principais componentes de terceiros e suas licenças estão listados em [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.pt.md).

Notas especiais:

- A árvore de dependências atual não vincula `github.com/sagernet/sing` nem `sing-shadowsocks`. A única dependência de código-fonte com copyleft forte é `github.com/juju/ratelimit` (LGPL-3.0 com exceção de vinculação estática); ao distribuir binários, mantenha os avisos de licença e um caminho de acesso ao código-fonte.
- Em tempo de execução, o painel pode baixar ou invocar programas independentes, como Xray-core, sing-box e Caddy. Eles **não são distribuídos neste repositório**, mas se você enviá-los com seus produtos, você deve cumprir suas licenças (especialmente a GPL-3.0 do sing-box: forneça sua fonte correspondente). Hysteria2 e TUIC são protocolos transportados por sing-box, não binários independentes.
- Os dados GeoIP/GeoSite agrupados (GeoLite2, `geoip.dat`, `geosite.dat`) estão sujeitos às suas próprias licenças de dados; verifique os termos antes do uso comercial.

## 4. Conformidade regional e responsabilidade do usuário

TERVION é um **software de uso geral**: ele não fornece nenhum proxy ou serviço de rede, não fornece nós, largura de banda ou credenciais e não cobra taxas. As operações são de responsabilidade do implantador.

Os implantadores/operadores devem determinar se seus negócios exigem licenças, registros ou avaliações de segurança em sua jurisdição, incluindo, entre outros:

- **China continental**: licenças comerciais de telecomunicações de valor agregado (ICP/IDC/ISP, etc.), arquivamento de ICP, MLPS, avaliação de segurança de transferência transfronteiriça de dados e obrigações sob a Lei de Segurança Cibernética, Lei de Segurança de Dados e Lei de Proteção de Informações Pessoais. Não use este software para fins que violem as leis locais.
- **UE/Reino Unido**: GDPR / GDPR do Reino Unido, privacidade eletrônica, obrigações do processador/controlador da Lei de Serviços Digitais (DSA), registro e conformidade com cookies.
- **Estados Unidos**: leis estaduais de privacidade, controles de exportação de criptografia (EAR) e triagem de sanções.
- **Outras regiões**: telecomunicações locais, comunicações criptografadas, gerenciamento de conteúdo, localização de dados e regras de proteção ao consumidor.

Os usuários concordam em não usar este software para:

- Atividades que violem a lei aplicável ou regras de controle/sanções de exportação;
- Infringir propriedade intelectual, privacidade ou outros direitos legais;
- Distribuir conteúdo ilegal, ataques à rede, fraude ou outras atividades criminosas.

**Qualquer responsabilidade legal decorrente do uso ou uso indevido deste software é do usuário.**

## 5. Proteção de dados e privacidade

O painel pode armazenar contas, detalhes de contato, pedidos, retornos de pagamento, assinaturas, estatísticas de tráfego e registros de login/operação. Como processador/controlador, os operadores devem:

- Fornecer aos usuários uma política de privacidade e obter o consentimento necessário;
- Seguir a minimização de dados e definir períodos de retenção razoáveis ​​para logs e estatísticas (o projeto fornece políticas de limpeza de logs que os operadores devem configurar);
- Suporte a solicitações de acesso, correção e exclusão de informações pessoais;
- Aplicar controle de acesso e criptografia a bancos de dados, backups, chaves privadas de certificados e credenciais de pagamento;
- Conclua avaliações de transferência de dados transfronteiriças ao implantar além-fronteiras.

## 6. Isenção de responsabilidade

Este software é fornecido “como está” sob a MITNC-1.1, sem qualquer garantia expressa ou implícita, incluindo comercialidade, adequação a uma finalidade específica e não infração. O titular dos direitos autorais não é responsável por danos diretos, indiretos, incidentais ou consequentes decorrentes do uso deste software.
## 7. Contato

- Projeto: <https://github.com/qist/tervion>
- Dúvidas sobre licenciamento comercial/conformidade: use os problemas do projeto ou os dados de contato publicados na página do repositório.
