<!-- source: README.md | locale: ko | updated: 2026-10-23 -->
# TERVION

> 언어: [简体中文](README.md) · [English](README.en.md) · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · 한국어 · [Deutsch](README.de.md) · [Français](README.fr.md) · [Español](README.es.md) · [Português](README.pt.md) · [Türkçe](README.tr.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

프록시 서비스 운영 패널(패널 + 에이전트 + 클라이언트 포털): 노드 및 에이전트, 인바운드 및 구독 전달, 계획/주문/결제, 인증서 발급, 트래픽 계산 및 속도 제한을 한 곳에서 관리합니다.

## 문서

- [docs/README.ko.md](./docs/README.ko.md) — 문서 색인
- [docs/USER-GUIDE.ko.md](./docs/USER-GUIDE.ko.md) — 설치 및 운영 가이드
- [docs/node-tuning.ko.md](./docs/node-tuning.ko.md) — 커널 튜닝과 보안 강화
- 개발 및 아키텍처 문서는 내부 문서이며 이 저장소와 함께 배포되지 않습니다.

## 라이센스

이 프로젝트는 **MIT + NO CLAUDE License (MITNC-1.0)** 로 배포됩니다. 전체 텍스트는 [LICENSE](./LICENSE) 를 참조하세요.

```
Copyright (c) 2026 qist
```

### 상업적 사용 및 상업적 호스팅

**개인 또는 조직은 자체 호스팅, 유료 서비스, SaaS / 호스팅 / 관리형 운영, 수정 및 재배포를 포함한 상업적 목적으로 이 프로젝트를 사용할 수 있습니다. 아래의 제외 대상을 제외하고는 추가 승인이나 라이선스 비용이 필요하지 않습니다.**

MITNC-1.0 핵심 내용:

- Excluded Parties(Anthropic, PBC 및 그 계열사, 대리인, 자동화 시스템)를 제외한 모든 대상에게 사용, 복제, 수정, 병합, 게시, 배포, 재라이선스 및 판매에 대한 MIT 스타일 권리를 부여합니다. 제외 대상에게는 어떠한 권리도 부여하지 않습니다.
- 재배포 및 파생 작품은 저작권 고지, 라이선스 텍스트 및 제외 조항을 유지해야 합니다. 제외 대상에게 라이선스를 전달할 수 없습니다.
- 서드파티 구성 요소(LGPL-3.0의 `juju/ratelimit`, MPL-2.0의 xray-core, 독립 실행형 `sing-box` 바이너리 등)는 자체 라이선스를 따르며 제외 조항의 영향을 받지 않습니다([THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md) 참조).

전체 내용 및 지역별 규정 준수 정보는 다음을 참조하세요:

- [LEGAL.ko.md](./LEGAL.ko.md) — 법률 및 규정 준수 참고 사항
- [THIRD_PARTY_LICENSES.ko.md](./THIRD_PARTY_LICENSES.ko.md) — 서드파티 구성 요소 및 라이선스
> 참고: 현재 의존성 트리에는 `sing` / `sing-shadowsocks`가 포함되어 있지 않습니다. 별도로 배포되는 `sing-box` 프로그램은 GPL-3.0 이상입니다. 함께 제공하는 경우 해당 소스를 제공해야 합니다([THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md) 참조).
