<!-- source: README.md | locale: tr | updated: 2026-12-29 -->
# TERVION

> Diller: [简体中文](README.md) · [English](README.en.md) · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Español](README.es.md) · [Português](README.pt.md) · Türkçe · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

Proxy hizmeti operasyon paneli (Panel + Temsilci + istemci portalı): Düğümleri ve Temsilcileri, gelen ve abonelik dağıtımını, planları / siparişleri / ödemeleri, sertifika verme, trafik muhasebesini ve hız sınırlamasını tek yerden yönetin.

## Dokümantasyon

- [docs/README.tr.md](./docs/README.tr.md) — belge dizini
- [docs/USER-GUIDE.tr.md](./docs/USER-GUIDE.tr.md) — kurulum ve çalıştırma kılavuzu
- [docs/node-tuning.tr.md](./docs/node-tuning.tr.md) — çekirdek ayarı ve güvenlik sertleştirmesi
- Geliştirme ve mimari belgeleri dahilidir ve bu depoyla dağıtılmaz

## Lisans

Bu proje **MIT + No Capture License (MITNC-1.1)** (source-available, OSI açık kaynak değil) altında yayımlanmıştır; tam metin için [LICENSE](./LICENSE) dosyasına bakın.

```
Copyright (c) 2026 qist
```

### Ticari kullanım ve ticari barındırma

**Herhangi bir kişi veya kuruluş, kendi barındırma, ücretli hizmetler, SaaS / barındırma / yönetilen operasyonlar ve değiştirme veya yeniden dağıtma dahil ticari amaçlarla bu projeyi kullanabilir. Aşağıda açıklanan hariç tutulan taraflar dışında ek yetki veya lisans ücreti gerekmez.**

MITNC-1.1 önemli noktaları:

- MIT tarzı kullanma, kopyalama, değiştirme, birleştirme, yayımlama, dağıtma, alt lisanslama ve satma hakları Hariç Tutulan Taraflar dışındaki herkese verilir. Hariç Tutulan Taraf, kamuya açık üçüncü taraf eserler üzerinde genel amaçlı veya temel bir yapay zekâ modeli eğiten ya da eğitimini sipariş eden ve bu modele "Asimetrik Araştırma Kısıtlaması" (Asymmetric Research Restriction) veya "Asimetrik VIP Geçitleme" (Asymmetric VIP Gating) uygulayan kuruluştur (kontrol grubu, onun adına hareket eden personel ve kapsam dahilinde kısıtlı modeli barındıran veya dağıtan aracılar dahil); 30 gün üst üste düzeltme sonrasında haklar ileriye dönük olarak yeniden başlar.
- Yeniden dağıtımlar ve türev eserler (projeden türetilen veri kümeleri, kıyaslamalar ve ince ayarlanmış ağırlıklar dahil), telif hakkı bildirimini, tam lisans metnini (Bölüm 1 ve 2 dahil) ve SPDX tanımlayıcısını korumalıdır; hiçbir lisans Hariç Tutulan Taraflara aktarılamaz; metin ve veri madenciliği hakları açıkça saklıdır.
- Üçüncü taraf bileşenler (LGPL-3.0 altındaki `juju/ratelimit`, MPL-2.0 altındaki xray-core ve ayrı `sing-box` ikili dosyası dahil) kendi lisanslarına tabi kalır ve hariç tutmadan etkilenmez ([THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md) dosyasına bakın).

Tam ayrıntılar ve bölgesel uyum notları için:

- [LEGAL.tr.md](./LEGAL.tr.md) — yasal ve uyum notları
- [THIRD_PARTY_LICENSES.tr.md](./THIRD_PARTY_LICENSES.tr.md) — üçüncü taraf bileşenler ve lisanslar
> Not: Mevcut bağımlılık ağacı `sing` / `sing-shadowsocks` içermiyor. Ayrı olarak dağıtılan `sing-box` programı GPL-3.0 veya üstüdür; ürününüzle birlikte gönderirseniz ilgili kaynağı sağlayın (bkz. [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).
