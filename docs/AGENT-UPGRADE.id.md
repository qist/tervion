<!-- source: AGENT-UPGRADE.md | locale: id | updated: 2026-12-14 -->
# Panduan Peningkatan TERVION Agent

> Bahasa: [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · Bahasa Indonesia · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> Panduan ini ditujukan untuk operator yang mengupgrade Agent melalui panel. Ini berfokus pada platform selain linux/amd64 dan linux/arm64, dan pada pembuatan Agent sendiri. Rilis resmi hanya mengirimkan biner linux/amd64 dan linux/arm64; platform lain harus dibangun dan didistribusikan oleh Anda.

## Jalur terpendek (platform non-resmi yang dibuat sendiri)

```bash
# 1) Build (choose a version; it must match the version in the request below)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# 2) Host on the panel host or a GitHub Release, then compute the checksum
sha256sum tervion-agent-linux-arm

# 3) Push through the panel API (see 3.5 for how to get TOKEN)
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'
```

Lihat bagian 3 untuk mengetahui batasan detailnya (daftar host yang diizinkan, konfirmasi versi, rollback).

---

## 1. Periksa platform dan metode yang tersedia

Agent melaporkan `GOOS` / `GOARCH` dalam detak jantungnya, dan panel memilih paket peningkatan berdasarkan nilai tersebut. Di node, jalankan:

```bash
uname -s -m
```

Panel mencatat platform yang sebenarnya digunakannya saat mendorong pembaruan:

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| Peron | Aset rilis resmi | Biner panel-lokal | URL khusus | Penggantian manual |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| linux GOARCH lainnya (arm, 386, riscv64, loong64, ppc64le, s390x, …) | ❌ | ❌ (titik akhir pengunduhan dibatasi) | ✅ | ✅ |
| darwin/amd64, darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd dan Unix lainnya | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> Mengapa distribusi panel-lokal terbatas: titik akhir panel `/api/v1/agent/download` hanya menerima `os=linux` dengan `arch=amd64|arm64`, dan hanya menyajikan file ELF. Meskipun `tervion-agent-linux-arm` ditempatkan di direktori, titik akhir akan mengembalikan `400 unsupported os/arch`. Untuk platform lain gunakan alur URL khusus di bagian 3, atau penggantian manual di bagian 5.
>
> Agent saat ini juga tidak dapat dikompilasi silang untuk Windows (beberapa kode khusus platform tidak diadaptasi), sehingga Windows ditandai tidak didukung.

---

## 2. Metode 1: tingkatkan dari UI panel (resmi linux/amd64, linux/arm64)

### 2.1 Prasyarat

- Node sedang online di panel.
- Baik:
 - panel memiliki biner Agent lokal untuk platform node (lihat bagian 4); atau
 - panel dapat mencapai Rilis GitHub (atau Anda telah mengonfigurasi saluran yang berfungsi di Pengaturan Sistem → Akselerasi GitHub).

### 2.2 Langkah

1. Buka Manajemen Node dan kemudian detail node target.
2. Di kartu Pembaruan Agent, periksa versi Agent saat ini.
3. Pilih sumber:
 - Pembaruan dari panel: menggunakan biner panel-lokal (versi lokal Panel ditampilkan di sebelahnya).
 - Pembaruan dari GitHub: pilih rilis (panel menyelesaikan aset `tervion-agent-{os}-{arch}` untuk platform node).
4. Klik perbarui. Agent mengunduh paket, memverifikasi SHA-256, mencadangkan biner saat ini sebagai `<binary>.bak`, dan memulai ulang sendiri.
5. Tunggu hingga Agent terhubung kembali. Inti/proksi yang sudah berjalan pada node tidak didaur ulang (unit systemd menggunakan `KillMode=process`).
6. Versi Agent saat ini berubah ke versi target ketika pembaruan selesai.

### 2.3 Peningkatan batch

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: setiap node menyelesaikan aset resmi untuk os/archnya sendiri.
- `source=panel`: menggunakan biner panel-lokal.
- Jangan teruskan `download_url` ke titik akhir batch: satu URL digunakan untuk setiap node dan hanya cocok untuk cluster yang semua nodenya berbagi platform yang sama.

---

## 3. Metode 2: buat sendiri Agent dan dorong melalui panel (disarankan untuk platform lain)

`update-agent` API panel menerima `download_url` + `checksum` eksplisit, sehingga platform apa pun yang dapat Anda bangun dan host dapat ditingkatkan melalui panel.

### 3.1 Membangun

Contoh untuk linux/arm (armv7):

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` cocok dengan build Agent di repositori Makefile.
- Untuk linux/arm64 gunakan `GOARCH=arm64`; untuk linux/386 gunakan `GOARCH=386`, dan seterusnya.
- macOS: `GOOS=darwin GOARCH=arm64` (Agent dibuat, namun fitur khusus Linux seperti firewall, pembatasan laju, dan manajemen inti tidak tersedia; menjalankannya tidak divalidasi secara resmi).
- Anda harus mengontrol string versi: tanpa `-X ...Version=`, biner melaporkan versi yang tertanam dalam repositori (lihat `internal/constants/version`). Tambahkan akhiran untuk build kustom agar tidak bertabrakan dengan versi node saat ini.

### 3.2 Versi harus sesuai dengan permintaan panel

Panel menggunakan `version` dalam permintaan sebagai versi target, lalu mengonfirmasi keberhasilan berdasarkan versi yang dilaporkan Agent baru setelah tersambung kembali. Oleh karena itu:

- Permintaan `version` harus sama dengan nilai `version=` di log startup biner baru:

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- Jika versi target sama dengan versi node saat ini, panel menolak push: `server N already on version ...`.
- Untuk build kustom, gunakan `-ldflags "-X ...Version=v1.1.2+custom.1"` dan kirimkan `v1.1.2+custom.1` dalam permintaan. Ini memaksa dorongan dan memungkinkan panel mengonfirmasinya.

### 3.3 Host biner (node harus dapat mendownloadnya, dari host yang diizinkan)

Agent hanya mengunduh pembaruan dari:

- Host panel itu sendiri: `panel.host`, `panel.public_host`, `panel.grpc_host` (lihat `/opt/tervion-agent/config.yaml` pada node).
- Alamat loopback (pengujian lokal).
- Host GitHub (diperlukan HTTPS): `github.com`, `api.github.com`, `objects.githubusercontent.com`, `raw.githubusercontent.com`, `codeload.github.com`, `release-assets.githubusercontent.com`.

Host pihak ketiga lainnya ditolak:

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> Jangan gunakan akselerasi GitHub URL (seperti `https://gh-proxy.com/https://github.com/...`) secara langsung sebagai `download_url`: hostnya tidak ada dalam daftar yang diizinkan. Gunakan `https://github.com/...` URL asli; Agent menulis ulang sesuai dengan pengaturan akselerasi GitHub miliknya sendiri.

Dua opsi hosting umum:

A. Rilis GitHub (direkomendasikan untuk node yang dapat mencapai GitHub)

Buat rilis di repositori publik mana pun, unggah biner dan file `.sha256` yang cocok, dan gunakan unduhan aset URL (bukan halaman rilis URL):

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

B. Host yang sama dengan panel

Sajikan file dari host yang sama dengan `panel.host` / `public_host` / `grpc_host` di konfigurasi Agent. Untuk tes cepat:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

Unduh URL: `http://<panel-host>:18080/tervion-agent-linux-arm`.
Nama host harus sama persis dengan konfigurasi Agent (IP dan nama domain tidak dapat dipertukarkan). Pastikan firewall node mengizinkan port tersebut.

### 3.4 Hitung checksumnya

Agent menolak pembaruan tanpa SHA-256. Hitung (pada macOS gunakan `shasum -a 256`):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

Meneruskan `checksum` dalam permintaan adalah opsi paling sederhana. Jika dihilangkan, Agent mengambil `<download_url>.sha256` (string kosong 64-hex atau garis gaya `sha256sum` keduanya berfungsi).

### 3.5 Panggil panel API

```bash
TOKEN=$(curl -sS -X POST 'https://<panel-host>/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"<password>"}' | jq -r '.data.access_token')

curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "version": "v1.1.2+custom.1",
    "download_url": "https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm",
    "checksum": "<64-hex sha256>",
    "source": "custom"
  }'
```

Catatan:

- Ketika `download_url` diatur, `version` diperlukan; `source` hanyalah label dan tidak mempengaruhi pemilihan aset.
- Setiap platform memiliki URL yang berbeda. Dorong satu node pada satu waktu; jangan gunakan titik akhir batch untuk paket khusus platform.
- Jika node memiliki konfigurasi `update.public_key`, panel menandatangani checksum secara otomatis. Perintah gRPC buatan tangan ditolak karena tanda tangan tidak dapat dipalsukan.

### 3.6 Perhatikan kemajuannya

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

Status tugas: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- `done` dikonfirmasi oleh versi yang dilaporkan Agent setelah tersambung kembali.
- Waktu tugas sisi panel habis setelah 40 menit dan memungkinkan hingga 3 percobaan (percobaan awal + 2 percobaan ulang).
- Versi Agent saat ini di UI diperbarui setelah detak jantung; Anda juga dapat menanyakan daftar simpul:

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. Metode 3: direktori biner panel-lokal (khusus linux/amd64, linux/arm64)

Cocok untuk lingkungan intranet/offline. Direktori:

```text
<panel data dir>/binaries/active/tervion-agent/
```

Dengan instalasi default, direktori datanya adalah `<install dir>/data`, jadi biasanya:

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

Contoh isi:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

Aturan:

- Nama file harus `tervion-agent-{GOOS}-{GOARCH}` (`GOARCH` adalah nilai dari `go env GOARCH`; `arm` tidak membedakan armv6/v7).
- `VERSION` berisi versi target dan harus cocok dengan versi laporan biner. Hanya ada satu file `VERSION` untuk semua platform di direktori.
- Direktori dipindai ulang setiap kali push, jadi tidak diperlukan restart panel setelah menambahkan atau mengganti binari.
- Panel menghitung SHA-256 secara otomatis; Anda tidak perlu menyediakannya.
- Apakah UI menampilkan Pembaruan dari panel bergantung pada apakah platform panel itu sendiri (linux/amd64) memiliki biner lokal. Untuk node pada arsitektur lain, tombolnya mungkin muncul tetapi pengunduhan akan gagal; gunakan bagian 3 sebagai gantinya.
- Dengan `source=panel`, versi target berasal dari file `VERSION`; `version` dalam permintaan tidak menimpanya.

Contoh penerapan (pertahankan mode file `0755`):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

Instalasi yang ditingkatkan dari versi lama mungkin masih menggunakan direktori dan nama file `corefusion-agent`. Pemindai panel kompatibel dengan direktori lama, tetapi `/api/v1/agent/download` hanya melayani file dari `tervion-agent`. Jika pemutakhiran panel-lokal menghasilkan 404, salin biner ke direktori `tervion-agent` dan perbarui `VERSION`.

---

## 5. Metode 4: penggantian manual (platform apa pun, offline, panel tidak tersedia)

Penggantian manual melewati dorongan panel. Sangat cocok untuk pekerjaan satu kali atau sistem non-Linux. Cadangkan biner saat ini terlebih dahulu.

### 5.1 Linux (systemd, pemasangan baru)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

Penginstalan lama mungkin menggunakan biner `/opt/corefusion-agent`, `corefusion-agent.service`, dan `corefusion-agent`; periksa `systemctl cat corefusion-agent` untuk jalur sebenarnya.

### 5.2 Kontainer

Agent biasanya tidak memiliki systemd di dalam wadah:

1. Temukan jalur biner Agent yang dipasang ke dalam kontainer.
2. Hentikan wadahnya.
3. Ganti biner dan pertahankan `.bak`.
4. Mulai wadah dan periksa `version=` di log.

### 5.3 macOS / FreeBSD

Hentikan, ganti, dan mulai proses menggunakan manajer proses sebenarnya (launchd, rc.d, supervisor,…). Agent dibangun di atas platform ini, tetapi fitur panel seperti inti node, firewall, pembatasan kecepatan, dan pemeriksaan bergantung pada alat Linux, dan menjalankannya tidak divalidasi secara resmi.

### 5.4 Konfirmasikan setelah penggantian

Setelah Agent tersambung kembali, versi panel Agent saat ini diperbarui. Penggantian manual tidak membuat tugas pembaruan sisi panel; ini diharapkan.

---

## 6. Kembalikan

- Pembaruan yang didorong oleh panel: panel membuat `<binary>.bak` dan menulis penanda `.update-pending` sebelum mengganti. Jika biner baru dimulai dengan versi yang tidak cocok dengan penanda, Agent mencoba melakukan roll back dari `.bak`; jika biner baru tidak dapat dimulai sama sekali, pulihkan `.bak` secara manual seperti dijelaskan di bagian 5.
- Penggantian manual: simpan `.bak.<timestamp>` Anda sendiri; hentikan layanan, pulihkan, dan mulai lagi.
- Tombol Rollback UI panel berlaku untuk biner panel, bukan Agent.

---

## 7. Pemecahan masalah

| Gejala/kesalahan | Sebab | Tindakan |
|-----------------|-------|--------|
| `400 unsupported os/arch` | Menggunakan sumber panel-lokal untuk node yang bukan linux/amd64 atau linux/arm64 | Gunakan URL khusus (bagian 3) atau penggantian manual (bagian 5) |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | Tidak ada file untuk platform itu di direktori panel-lokal | Tambahkan biner dengan nama yang benar, atau gunakan URL khusus |
| `release vX has no asset tervion-agent-linux-arm` | Rilis resmi tidak memiliki aset untuk platform tersebut | Bangun sendiri dan gunakan `download_url` |
| `refuse agent update from untrusted host` | Host unduhan tidak ada dalam daftar panel-host/GitHub yang diizinkan | Gunakan host panel atau GitHub Rilis URL |
| `refuse agent update ... over http (https required)` | Host GitHub harus menggunakan HTTPS | Gunakan HTTPS URL |
| `checksum unavailable, refusing update` | Tidak ada `checksum` yang disediakan dan `<url>.sha256` tidak dapat dijangkau | Lewati `checksum`, atau host `.sha256` yang cocok |
| `version mismatch: expected X, got Y` | Permintaan `version` berbeda dari versi laporan biner | Sejajarkan dengan `-ldflags -X ...Version=` atau perbaiki permintaannya |
| `server N already on version X` | Versi target sama dengan versi node saat ini | Tambahkan akhiran khusus, atau konfirmasikan bahwa peningkatan benar-benar diperlukan |
| `update signature rejected` | Node memiliki `update.public_key`, tetapi tanda tangan perintah tidak valid | Dorong panel API; jangan membuat perintah dengan tangan |
| `server N is offline, cannot push update` | Node tidak online | Pulihkan koneksi Agent terlebih dahulu |
| `server N already has an update in progress` | Pembaruan lain sedang berjalan untuk node ini | Tunggu hingga selesai atau waktu habis (40 menit di sisi panel) |
| Agent tidak pernah terhubung kembali setelah restart | Biner tidak dapat dimulai, konfigurasi buruk, masalah port/sertifikat | Periksa `journalctl -u tervion-agent`; pulihkan `.bak` dan mulai |

---

## 8. Referensi cepat

```bash
# Node platform
uname -s -m

# Build linux/armv7 (adjust the version as needed)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# Checksum
sha256sum tervion-agent-linux-arm

# Panel push
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'

# Watch tasks
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN"

# Verify on the node
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```
