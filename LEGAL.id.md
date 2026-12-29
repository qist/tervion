<!-- source: LEGAL.md | locale: id | updated: 2026-12-29 -->
# Catatan Hukum dan Kepatuhan

> Terjemahan ini disediakan untuk kemudahan. Jika ada perbedaan, teks asli bahasa Mandarin yang berlaku.

> Bahasa: [简体中文](LEGAL.md) · [English](LEGAL.en.md) · [繁體中文](LEGAL.zh-TW.md) · [Русский](LEGAL.ru.md) · [日本語](LEGAL.ja.md) · [한국어](LEGAL.ko.md) · [Deutsch](LEGAL.de.md) · [Français](LEGAL.fr.md) · [Español](LEGAL.es.md) · [Português](LEGAL.pt.md) · [Türkçe](LEGAL.tr.md) · Bahasa Indonesia · [ไทย](LEGAL.th.md) · [Tiếng Việt](LEGAL.vi.md) · [العربية](LEGAL.ar.md) · [فارسی](LEGAL.fa.md)

> Dokumen ini menjelaskan lisensi TERVION, kebijakan penggunaan komersial, kewajiban pihak ketiga, dan poin kepatuhan yang harus diperhatikan pengguna di yurisdiksi mereka sendiri.
>
> **Dokumen ini bukan nasihat hukum.** Kepatuhan bergantung pada wilayah penerapan, pelanggan, dan model operasi Anda; berkonsultasilah dengan pengacara lokal yang berkualifikasi.
>
> *Terjemahan ini disediakan untuk kenyamanan. Jika berbeda dengan versi asli Tiongkok, versi Tiongkok yang berlaku.*

## 1. Lisensi proyek

TERVION dirilis di bawah **MIT + No Capture License (MITNC-1.1)** (source-available, bukan open source OSI); lihat [LICENSE](./LICENSE) untuk teks lengkap.

```
Copyright (c) 2026 qist
SPDX-License-Identifier: LicenseRef-MITNC-1.1
```

Lisensi ini memberikan hak bergaya MIT untuk menggunakan, menyalin, mengubah, menggabungkan, menerbitkan, mendistribusikan, mensublisensikan, dan menjual kepada semua orang kecuali Pihak yang Dikecualikan. Pihak yang Dikecualikan adalah entitas yang melatih atau memerintahkan pelatihan model AI serbaguna atau fondasi pada karya pihak ketiga yang tersedia untuk umum dan menerapkan "Pembatasan Penelitian Asimetris" (Asymmetric Research Restriction) atau "Gerbang VIP Asimetris" (Asymmetric VIP Gating) pada model tersebut (termasuk Grup Terkendali, personel yang bertindak atas namanya, dan perantara yang meng-host atau mendistribusikan model yang dibatasi sejauh cakupannya). Tidak ada hak cipta, paten, atau hak lain yang diberikan kepada Pihak yang Dikecualikan, dan semua hak penambangan teks dan data secara tegas dicadangkan; hak dilanjutkan secara otomatis untuk masa depan setelah 30 hari berturut-turut perbaikan yang dapat diverifikasi publik.
## 2. Penggunaan komersial dan hosting komersial: secara eksplisit diizinkan

**Setiap orang atau organisasi dapat menggunakan TERVION untuk tujuan komersial, termasuk:**

- hosting mandiri dan penyebaran internal;
- layanan proxy / node berbayar;
- SaaS, hosting, operasi terkelola dan integrasi sistem untuk pihak ketiga;
- modifikasi, kustomisasi dan distribusi (termasuk bersama perangkat keras atau sebagai bagian dari solusi).

**Kecuali Pihak yang Dikecualikan, tidak diperlukan izin tambahan atau biaya lisensi.**

Ketentuan MITNC-1.1 berlaku:

- Redistribusi dan karya turunan (termasuk kumpulan data, tolok ukur, dan bobot yang disetel ulang dari proyek) harus mempertahankan pemberitahuan hak cipta, teks lisensi lengkap (termasuk Bagian 1 dan 2), dan pengenal SPDX; lisensi tidak boleh diteruskan kepada Pihak yang Dikecualikan.
- Komponen pihak ketiga (lihat bagian 3) tetap tunduk pada lisensi masing-masing dan tidak terpengaruh oleh pengecualian.
- Tidak ada hak yang diberikan kepada Pihak yang Dikecualikan dan semua hak ekstraksi teks dan data dicadangkan.
## 3. Komponen pihak ketiga dan redistribusi

Komponen pihak ketiga utama dan lisensinya tercantum di [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.id.md).

Catatan khusus:

- Pohon dependensi saat ini tidak menautkan `github.com/sagernet/sing` maupun `sing-shadowsocks`. Satu-satunya dependensi sumber dengan copyleft kuat adalah `github.com/juju/ratelimit` (LGPL-3.0 dengan pengecualian tautan statis); saat mendistribusikan biner, pertahankan pemberitahuan lisensinya dan sediakan jalur akses ke sumber.
- Saat runtime, panel dapat mengunduh atau menjalankan program mandiri seperti Xray-core, sing-box, dan Caddy. Ini **tidak didistribusikan dalam repositori ini**, tetapi jika Anda mengirimkannya bersama kiriman Anda, Anda harus mematuhi lisensinya (terutama GPL-3.0 sing-box: berikan sumber yang sesuai). Hysteria2 dan TUIC adalah protokol yang dibawa oleh sing-box, bukan biner mandiri.
- Data GeoIP/GeoSite yang dibundel (GeoLite2, `geoip.dat`, `geosite.dat`) tunduk pada lisensi datanya sendiri; verifikasi persyaratan sebelum penggunaan komersial.

## 4. Kepatuhan regional dan tanggung jawab pengguna

TERVION adalah **perangkat lunak tujuan umum**: tidak menyediakan proxy atau layanan jaringan apa pun, tidak mengirimkan node, bandwidth, atau kredensial, dan tidak memungut biaya. Operasi adalah tanggung jawab penyebar.

Penyebar/operator harus menentukan apakah bisnis mereka memerlukan izin, pengajuan, atau penilaian keamanan di yurisdiksi mereka, termasuk namun tidak terbatas pada:

- **Tiongkok Daratan**: izin usaha telekomunikasi bernilai tambah (ICP/IDC/ISP, dll.), pengajuan ICP, MLPS, penilaian keamanan transfer data lintas batas, dan kewajiban berdasarkan Undang-undang Keamanan Siber, Undang-undang Keamanan Data, dan Undang-undang Perlindungan Informasi Pribadi. Jangan gunakan perangkat lunak ini untuk tujuan yang melanggar hukum setempat.
- **EU/UK**: GDPR / GDPR Inggris, ePrivasi, kewajiban pemroses/pengontrol Digital Services Act (DSA), kepatuhan logging dan cookie.
- **Amerika Serikat**: undang-undang privasi negara bagian, kontrol ekspor enkripsi (EAR) dan penyaringan sanksi.
- **Wilayah lain**: telekomunikasi lokal, komunikasi terenkripsi, pengelolaan konten, lokalisasi data, dan aturan perlindungan konsumen.

Pengguna setuju untuk tidak menggunakan perangkat lunak ini untuk:

- Kegiatan yang melanggar hukum yang berlaku atau aturan pengendalian/sanksi ekspor;
- Melanggar kekayaan intelektual, privasi, atau hak sah lainnya;
- Mendistribusikan konten ilegal, serangan jaringan, penipuan, atau aktivitas kriminal lainnya.

**Setiap tanggung jawab hukum yang timbul dari penggunaan atau penyalahgunaan perangkat lunak ini berada di tangan pengguna.**

## 5. Perlindungan data dan privasi

Panel dapat menyimpan akun, detail kontak, pesanan, panggilan balik pembayaran, langganan, statistik lalu lintas, dan log masuk/operasi. Sebagai pemroses/pengontrol, operator harus:

- Memberikan kebijakan privasi kepada pengguna dan mendapatkan persetujuan yang diperlukan;
- Mengikuti minimalisasi data dan menetapkan periode penyimpanan yang wajar untuk log dan statistik (proyek menyediakan kebijakan pembersihan log yang harus dikonfigurasi oleh operator);
- Mendukung permintaan untuk mengakses, memperbaiki dan menghapus informasi pribadi;
- Menerapkan kontrol akses dan enkripsi ke database, cadangan, kunci pribadi sertifikat, dan kredensial pembayaran;
- Selesaikan penilaian transfer data lintas batas saat diterapkan lintas batas.

## 6. Penafian

Perangkat lunak ini disediakan “apa adanya” di bawah MITNC-1.1, tanpa jaminan tersurat maupun tersirat, termasuk kelayakan untuk diperdagangkan, kesesuaian untuk tujuan tertentu dan non-pelanggaran. Pemegang hak cipta tidak bertanggung jawab atas kerugian langsung, tidak langsung, insidental, atau konsekuensial yang timbul dari penggunaan perangkat lunak ini.
## 7. Kontak

- Proyek: <https://github.com/qist/tervion>
- Pertanyaan perizinan komersial/kepatuhan: gunakan Masalah proyek atau rincian kontak yang dipublikasikan di halaman repositori.
