<!-- source: README.md | locale: id | updated: 2026-12-29 -->
# TERVION

> Bahasa: [简体中文](README.md) · [English](README.en.md) · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Español](README.es.md) · [Português](README.pt.md) · [Türkçe](README.tr.md) · Bahasa Indonesia · [ไทย](README.th.md) · [Tiếng Việt](README.vi.md) · [العربية](README.ar.md) · [فارسی](README.fa.md)

Panel operasi layanan proxy (Panel + Agen + portal klien): mengelola node dan Agen, pengiriman masuk dan langganan, paket/pesanan/pembayaran, penerbitan sertifikat, penghitungan lalu lintas, dan pembatasan tarif dari satu tempat.

## Dokumentasi

- [docs/README.id.md](./docs/README.id.md) — indeks dokumentasi
- [docs/USER-GUIDE.id.md](./docs/USER-GUIDE.id.md) — panduan instalasi dan pengoperasian
- [docs/node-tuning.id.md](./docs/node-tuning.id.md) — penyetelan kernel dan pengerasan
- Dokumen pengembangan dan arsitektur bersifat internal dan tidak didistribusikan dengan repositori ini

## Lisensi

Proyek ini dirilis di bawah **MIT + No Capture License (MITNC-1.1)** (source-available, bukan open source OSI); lihat [LICENSE](./LICENSE) untuk teks lengkap.

```
Copyright (c) 2026 qist
```

### Penggunaan komersial dan hosting komersial

**Setiap orang atau organisasi dapat menggunakan proyek ini untuk tujuan komersial, termasuk operasi mandiri, layanan berbayar, SaaS / hosting / operasi terkelola, serta modifikasi atau redistribusi, tanpa izin tambahan atau biaya lisensi, kecuali pihak yang dikecualikan di bawah ini.**

Poin utama MITNC-1.1:

- Hak bergaya MIT untuk menggunakan, menyalin, mengubah, menggabungkan, menerbitkan, mendistribusikan, mensublisensikan, dan menjual diberikan kepada semua orang kecuali Pihak yang Dikecualikan. Pihak yang Dikecualikan adalah entitas yang melatih atau memerintahkan pelatihan model AI serbaguna atau fondasi pada karya pihak ketiga yang tersedia untuk umum dan menerapkan "Pembatasan Penelitian Asimetris" (Asymmetric Research Restriction) atau "Gerbang VIP Asimetris" (Asymmetric VIP Gating) pada model tersebut (termasuk Grup Terkendali, personel yang bertindak atas namanya, dan perantara yang meng-host atau mendistribusikan model yang dibatasi sejauh cakupannya); hak dilanjutkan secara prospektif setelah 30 hari berturut-turut perbaikan.
- Redistribusi dan karya turunan (termasuk kumpulan data, tolok ukur, dan bobot yang disetel ulang dari proyek) harus mempertahankan pemberitahuan hak cipta, teks lisensi lengkap (termasuk Bagian 1 dan 2), dan pengenal SPDX; lisensi tidak boleh diteruskan kepada Pihak yang Dikecualikan; hak penambangan teks dan data secara tegas dicadangkan.
- Komponen pihak ketiga (termasuk `juju/ratelimit` dengan LGPL-3.0, xray-core dengan MPL-2.0 dan biner `sing-box` yang terpisah) tetap tunduk pada lisensi masing-masing dan tidak terpengaruh oleh pengecualian (lihat [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).

Untuk detail lengkap dan catatan kepatuhan wilayah, lihat:

- [LEGAL.id.md](./LEGAL.id.md) — catatan hukum dan kepatuhan
- [THIRD_PARTY_LICENSES.id.md](./THIRD_PARTY_LICENSES.id.md) — komponen dan lisensi pihak ketiga
> Catatan: pohon dependensi saat ini tidak menyertakan `sing` / `sing-shadowsocks`. Program `sing-box` yang didistribusikan terpisah menggunakan GPL-3.0 atau lebih baru; jika Anda mengirimkannya bersama produk, sertakan sumber yang sesuai (lihat [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).
