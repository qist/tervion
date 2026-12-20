<!-- source: README.md | locale: id | updated: 2026-10-23 -->
# TERVION

> Bahasa: [简体中文](README.md) · [English](README.en.md) · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Español](README.es.md) · [Português](README.pt.md) · [Türkçe](README.tr.md) · Bahasa Indonesia · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

Panel operasi layanan proxy (Panel + Agen + portal klien): mengelola node dan Agen, pengiriman masuk dan langganan, paket/pesanan/pembayaran, penerbitan sertifikat, penghitungan lalu lintas, dan pembatasan tarif dari satu tempat.

## Dokumentasi

- [docs/README.id.md](./docs/README.id.md) — indeks dokumentasi
- [docs/USER-GUIDE.id.md](./docs/USER-GUIDE.id.md) — panduan instalasi dan pengoperasian
- [docs/node-tuning.id.md](./docs/node-tuning.id.md) — penyetelan kernel dan pengerasan
- Dokumen pengembangan dan arsitektur bersifat internal dan tidak didistribusikan dengan repositori ini

## Lisensi

Proyek ini dirilis di bawah **MIT + NO CLAUDE License (MITNC-1.0)**; lihat [LICENSE](./LICENSE) untuk teks lengkap.

```
Copyright (c) 2026 qist
```

### Penggunaan komersial dan hosting komersial

**Setiap orang atau organisasi dapat menggunakan proyek ini untuk tujuan komersial, termasuk operasi mandiri, layanan berbayar, SaaS / hosting / operasi terkelola, serta modifikasi atau redistribusi, tanpa izin tambahan atau biaya lisensi, kecuali pihak yang dikecualikan di bawah ini.**

Poin utama MITNC-1.0:

- Hak gaya MIT untuk menggunakan, menyalin, mengubah, menggabungkan, menerbitkan, mendistribusikan, mensublicensikan dan menjual diberikan kepada semua orang kecuali Pihak yang Dikecualikan (Anthropic, PBC dan afiliasinya, agen dan sistem otomatis); tidak ada hak yang diberikan kepada Pihak yang Dikecualikan.
- Redistribusi dan karya turunan harus mempertahankan pemberitahuan hak cipta, teks lisensi dan klausul pengecualian; lisensi tidak boleh diteruskan kepada Pihak yang Dikecualikan.
- Komponen pihak ketiga (termasuk `juju/ratelimit` dengan LGPL-3.0, xray-core dengan MPL-2.0 dan biner `sing-box` yang terpisah) tetap tunduk pada lisensi masing-masing dan tidak terpengaruh oleh pengecualian (lihat [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).

Untuk detail lengkap dan catatan kepatuhan wilayah, lihat:

- [LEGAL.id.md](./LEGAL.id.md) — catatan hukum dan kepatuhan
- [THIRD_PARTY_LICENSES.id.md](./THIRD_PARTY_LICENSES.id.md) — komponen dan lisensi pihak ketiga
> Catatan: pohon dependensi saat ini tidak menyertakan `sing` / `sing-shadowsocks`. Program `sing-box` yang didistribusikan terpisah menggunakan GPL-3.0 atau lebih baru; jika Anda mengirimkannya bersama produk, sertakan sumber yang sesuai (lihat [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).
