<!-- source: LEGAL.md | locale: tr | updated: 2026-12-29 -->
# Yasal ve Uyumluluk Notları

> Bu çeviri yalnızca kolaylık sağlamak içindir. Tutarsızlık olması durumunda Çince asıl metin geçerlidir.

> Diller: [简体中文](LEGAL.md) · [English](LEGAL.en.md) · [繁體中文](LEGAL.zh-TW.md) · [Русский](LEGAL.ru.md) · [日本語](LEGAL.ja.md) · [한국어](LEGAL.ko.md) · [Deutsch](LEGAL.de.md) · [Français](LEGAL.fr.md) · [Español](LEGAL.es.md) · [Português](LEGAL.pt.md) · Türkçe · [Bahasa Indonesia](LEGAL.id.md) · [ไทย](LEGAL.th.md) · [Tiếng Việt](LEGAL.vi.md) · [العربية](LEGAL.ar.md) · [فارسی](LEGAL.fa.md)

> Bu belge TERVION'nin lisansını, ticari kullanım politikasını, üçüncü taraf yükümlülüklerini ve kullanıcıların kendi yetki alanlarında dikkat etmesi gereken uyumluluk noktalarını açıklamaktadır.
>
> **Bu belge yasal tavsiye niteliğinde değildir.** Uyumluluk dağıtım bölgenize, müşterilerinize ve işletim modelinize bağlıdır; Nitelikli bir yerel avukata danışın.
>
> *Bu çeviri kolaylık sağlamak amacıyla sağlanmıştır. Çince orijinalinden farklı olması durumunda Çince versiyonu geçerli olacaktır.*

## 1. Proje lisansı

TERVION, **MIT + No Capture License (MITNC-1.1)** (source-available, OSI açık kaynak değil) altında yayımlanmıştır; tam metin için [LICENSE](./LICENSE) dosyasına bakın.

```
Copyright (c) 2026 qist
SPDX-License-Identifier: LicenseRef-MITNC-1.1
```

Lisans, MIT tarzı kullanma, kopyalama, değiştirme, birleştirme, yayımlama, dağıtma, alt lisanslama ve satma haklarını Hariç Tutulan Taraflar dışındaki herkese verir. Hariç Tutulan Taraf, kamuya açık üçüncü taraf eserler üzerinde genel amaçlı veya temel bir yapay zekâ modeli eğiten ya da eğitimini sipariş eden ve bu modele "Asimetrik Araştırma Kısıtlaması" (Asymmetric Research Restriction) veya "Asimetrik VIP Geçitleme" (Asymmetric VIP Gating) uygulayan kuruluştur (kontrol grubu, onun adına hareket eden personel ve kapsam dahilinde kısıtlı modeli barındıran veya dağıtan aracılar dahil). Hariç Tutulan Taraflara telif hakkı, patent veya başka bir hak verilmez ve metin ile veri madenciliği hakları açıkça saklı tutulur; 30 gün üst üste kamu tarafından doğrulanabilir düzeltme sonrasında haklar ileriye dönük olarak otomatik şekilde yeniden başlar.
## 2. Ticari kullanım ve ticari barındırma: açıkça izin verildi

**Herhangi bir kişi veya kuruluş TERVION'u aşağıdaki ticari amaçlarla kullanabilir:**

- kendi barındırma ve dahili dağıtım;
- ücretli proxy / node hizmetleri;
- üçüncü taraflara SaaS, barındırma, yönetilen operasyon ve sistem entegrasyonu sağlama;
- değiştirme, özelleştirme ve dağıtma (donanımla birlikte veya bir çözümün parçası olarak dahil).

**Hariç Tutulan Taraflar dışında ek yetki veya lisans ücreti gerekmez.**

MITNC-1.1 koşulları uygulanır:

- Yeniden dağıtımlar ve türev eserler (projeden türetilen veri kümeleri, kıyaslamalar ve ince ayarlanmış ağırlıklar dahil), telif hakkı bildirimini, tam lisans metnini (Bölüm 1 ve 2 dahil) ve SPDX tanımlayıcısını korumalıdır; hiçbir lisans Hariç Tutulan Taraflara aktarılamaz.
- Üçüncü taraf bileşenler (bölüm 3) kendi lisanslarına tabi kalmaya devam eder ve hariç tutmadan etkilenmez.
- Hariç Tutulan Taraflara hiçbir hak verilmez ve metin ile veri madenciliği hakları saklı tutulur.
## 3. Üçüncü taraf bileşenler ve yeniden dağıtım

Ana üçüncü taraf bileşenleri ve lisansları [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.tr.md)'de listelenmiştir.

Özel notlar:

- Mevcut bağımlılık ağacı `github.com/sagernet/sing` veya `sing-shadowsocks`'yu bağlamıyor. Güçlü copyleft içeren tek kaynak bağımlılık `github.com/juju/ratelimit`'tir (statik bağlama istisnasıyla LGPL-3.0); ikili dosyaları dağıtırken lisans bildirimlerini ve kaynak erişim yolunu koruyun.
- Çalışma zamanında panel, Xray-core, sing-box ve Caddy gibi bağımsız programları indirebilir veya çağırabilir. Bunlar **bu depoda dağıtılmaz**, ancak bunları teslimatlarınızla birlikte gönderirseniz lisanslarına uymanız gerekir (özellikle sing-box'nin GPL-3.0'ı: ilgili kaynağı sağlayın). Hysteria2 ve TUIC, bağımsız ikili dosyalar değil, sing-box tarafından taşınan protokollerdir.
- Paketlenmiş GeoIP/GeoSite verileri (GeoLite2, `geoip.dat`, `geosite.dat`) kendi veri lisanslarına tabidir; Ticari kullanımdan önce şartları doğrulayın.

## 4. Bölgesel uyumluluk ve kullanıcı sorumluluğu

TERVION **genel amaçlı bir yazılımdır**: Herhangi bir proxy veya ağ hizmeti sağlamaz, düğüm, bant genişliği veya kimlik bilgisi göndermez ve hiçbir ücret toplamaz. Operasyonlar konuşlandırıcının sorumluluğundadır.

Dağıtıcılar/operatörler, aşağıdakiler dahil ancak bunlarla sınırlı olmamak üzere, işletmelerinin kendi yetki alanlarında lisans, dosyalama veya güvenlik değerlendirmesi gerektirip gerektirmediğini belirlemelidir:

- **Çin Anakarası**: katma değerli telekomünikasyon işletme lisansları (ICP/IDC/ISP, vb.), ICP dosyalama, MLPS, sınır ötesi veri aktarımı güvenliği değerlendirmesi ve Siber Güvenlik Yasası, Veri Güvenliği Yasası ve Kişisel Bilgilerin Korunması Yasası kapsamındaki yükümlülükler. Bu yazılımı yerel yasaları ihlal eden amaçlarla kullanmayın.
- **AB/İngiltere**: GDPR / Birleşik Krallık GDPR, eGizlilik, Dijital Hizmetler Yasası (DSA) işlemci/denetleyici yükümlülükleri, günlük kaydı ve çerez uyumluluğu.
- **Amerika Birleşik Devletleri**: eyalet gizlilik yasaları, şifreleme ihracat kontrolleri (EAR) ve yaptırım taraması.
- **Diğer bölgeler**: yerel telekom, şifreli iletişim, içerik yönetimi, veri yerelleştirmesi ve tüketiciyi koruma kuralları.

Kullanıcılar bu yazılımı aşağıdaki amaçlarla kullanmamayı kabul ederler:

- Yürürlükteki kanunları veya ihracat kontrol/yaptırım kurallarını ihlal eden faaliyetler;
- Fikri mülkiyeti, gizliliği veya diğer yasal hakları ihlal etmek;
- Yasadışı içerik dağıtmak, ağ saldırıları, dolandırıcılık veya diğer suç faaliyetleri.

**Bu yazılımın kullanımından veya yanlış kullanımından doğacak her türlü hukuki sorumluluk kullanıcıya aittir.**

## 5. Veri koruma ve gizlilik

Panel, hesapları, iletişim ayrıntılarını, siparişleri, ödeme geri aramalarını, abonelikleri, trafik istatistiklerini ve oturum açma/işlem günlüklerini saklayabilir. İşlemci/kontrolör olarak operatörlerin şunları yapması gerekir:

- Kullanıcılara bir gizlilik politikası sağlamak ve gerekli onayları almak;
- Veri minimizasyonunu takip edin ve günlükler ve istatistikler için makul saklama süreleri belirleyin (proje, operatörlerin yapılandırması gereken günlük temizleme politikaları sağlar);
- Kişisel bilgilere erişim, düzeltme ve silme taleplerini desteklemek;
- Veritabanlarına, yedeklemelere, sertifika özel anahtarlarına ve ödeme kimlik bilgilerine erişim kontrolü ve şifreleme uygulayın;
- Sınır ötesi dağıtım sırasında sınır ötesi veri aktarımı değerlendirmelerini tamamlayın.

## 6. Sorumluluk reddi

Bu yazılım MITNC-1.1 kapsamında “olduğu gibi” sağlanır; ticari uygunluk, belirli bir amaca uygunluk ve ihlal etmeme dahil açık veya zımni hiçbir garanti yoktur. Telif hakkı sahibi, bu yazılımın kullanımından doğan doğrudan, dolaylı, rastgele veya sonuçsal zararlardan sorumlu değildir.
## 7. İletişim

- Proje: <https://github.com/qist/tervion>
- Ticari lisanslama/uyumluluk soruları: Proje Sorunlarını veya veri havuzu sayfasında yayınlanan iletişim bilgilerini kullanın.
