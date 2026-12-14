<!-- source: AGENT-UPGRADE.md | locale: tr | updated: 2026-12-14 -->
# TERVION Agent Yükseltme Kılavuzu

> Diller: [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · Türkçe · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> Bu kılavuz Agent'ı panel aracılığıyla yükselten operatörler içindir. linux/amd64 ve linux/arm64 dışındaki platformlara ve Agent'ı kendiniz oluşturmaya odaklanır. Resmi sürümler yalnızca linux/amd64 ve linux/arm64 ikili dosyalarını gönderir; diğer platformların sizin tarafınızdan oluşturulup dağıtılması gerekir.

## En kısa yol (kendi kendine oluşturulmuş, resmi olmayan platform)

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

Ayrıntılı kısıtlamalar (ana makine izin verilenler listesi, sürüm onayı, geri alma) için 3. bölüme bakın.

---

## 1. Platformu ve mevcut yöntemleri kontrol edin

Agent, kalp atışında `GOOS` / `GOARCH`'yi bildirir ve panel, yükseltme paketini bu değerlere göre seçer. Düğümde şunu çalıştırın:

```bash
uname -s -m
```

Panel, bir güncellemeyi gönderirken gerçekte kullandığı platformu günlüğe kaydeder:

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| Platform | Resmi sürüm dosyası | Panel-yerel ikili | Özel URL | Manuel değiştirme |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| Diğer linux GOARCH (arm, 386, riscv64, loong64, ppc64le, s390x, …) | ❌ | ❌ (indirme uç noktası kısıtlı) | ✅ | ✅ |
| darwin/amd64, darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd ve diğer Unix | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> Yerel panel dağıtımı neden sınırlıdır: `/api/v1/agent/download` panel uç noktası yalnızca `arch=amd64|arm64` ile `os=linux`'yi kabul eder ve yalnızca ELF dosyalarını sunar. `tervion-agent-linux-arm` dizine yerleştirilse bile uç nokta `400 unsupported os/arch` değerini döndürür. Diğer platformlar için bölüm 3'teki özel URL akışını veya bölüm 5'teki manuel değiştirmeyi kullanın.
>
> Agent şu anda Windows için de çapraz derlenemiyor (bazı platforma özgü kodlar uyarlanmadı), bu nedenle Windows desteklenmiyor olarak işaretlendi.

---

## 2. Yöntem 1: panel kullanıcı arayüzünden yükseltme (resmi linux/amd64, linux/arm64)

### 2.1 Önkoşullar

- Düğüm panelde çevrimiçidir.
- Ya:
 - panelde, düğüm platformu için yerel bir Agent ikili dosyası bulunur (bkz. bölüm 4); veya
 - panel GitHub Sürümlerine ulaşabilir (veya Sistem Ayarları → GitHub Hızlandırma altında çalışan bir kanal yapılandırmışsınızdır).

### 2.2 Adımlar

1. Düğüm Yönetimi'ni ve ardından hedef düğümün ayrıntılarını açın.
2. Agent Güncelleme kartında Mevcut Agent sürümünü kontrol edin.
3. Bir kaynak seçin:
 - Panelden güncelleme: panel-yerel ikili dosyasını kullanır (Panel yerel sürümü onun yanında gösterilir).
 - GitHub'den güncelleme: bir sürüm seçin (panel, düğüm platformu için `tervion-agent-{os}-{arch}` varlığını çözer).
4. Güncelle'yi tıklayın. Agent paketi indirir, SHA-256'yı doğrular, mevcut ikili dosyayı `<binary>.bak` olarak yedekler ve kendisini yeniden başlatır.
5. Agent'ın yeniden bağlanmasını bekleyin. Düğümde zaten çalışan çekirdekler/proxy'ler geri dönüştürülmez (systemd ünitesi `KillMode=process` kullanır).
6. Güncel Agent sürümü, güncelleme tamamlandığında hedef sürüme dönüşür.

### 2.3 Toplu yükseltme

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: her düğüm kendi işletim sistemi/arşivleri için resmi varlığı çözer.
- `source=panel`: panel yerel ikili dosyalarını kullanır.
- `download_url`'yi toplu uç noktasına iletmeyin: her düğüm için bir URL kullanılır ve yalnızca tüm düğümlerin aynı platformu paylaştığı kümelere uyar.

---

## 3. Yöntem 2: Agent'ı kendiniz oluşturun ve panelin içinden geçirin (diğer platformlar için önerilir)

Panelin `update-agent` API'si açık bir `download_url` + `checksum`'yi kabul eder, böylece oluşturabileceğiniz ve barındırabileceğiniz herhangi bir platform panel aracılığıyla yükseltilebilir.

### 3.1 Yapı

linux/arm (armv7) örneği:

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent`, Makefile deposundaki Agent yapısıyla eşleşir.
- linux/arm64 için `GOARCH=arm64`'yi kullanın; linux/386 için `GOARCH=386` vb. kullanın.
- macOS: `GOOS=darwin GOARCH=arm64` (Agent oluşturulur, ancak güvenlik duvarı, hız sınırlama ve çekirdek yönetimi gibi yalnızca Linux'ye özgü özellikler mevcut değildir; çalıştırılması resmi olarak doğrulanmaz).
- Sürüm dizesini kontrol etmelisiniz: `-X ...Version=` olmadan ikili kod, depoya gömülü sürümü bildirir (bkz. `internal/constants/version`). Düğümün geçerli sürümüyle çakışmayı önlemek için özel yapılara bir son ek ekleyin.

### 3.2 Versiyon panel talebiyle eşleşmelidir

Panel, istekte hedef sürüm olarak `version`'yi kullanır, ardından yeniden bağlandıktan sonra yeni Agent'ın rapor ettiği sürüme göre başarıyı onaylar. Bu nedenle:

- `version` isteği, yeni ikili programın başlangıç günlüğündeki `version=` değerine eşit olmalıdır:

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- Hedef sürüm, düğümün mevcut sürümüne eşitse panel, şu gönderimi reddeder: `server N already on version ...`.
- Özel yapılar için `-ldflags "-X ...Version=v1.1.2+custom.1"` kullanın ve istekte `v1.1.2+custom.1`'yi gönderin. Bu hem itmeyi zorlar hem de panelin bunu onaylamasını sağlar.

### 3.3 İkili dosyayı barındırın (düğümün izin verilen bir ana bilgisayardan onu indirebilmesi gerekir)

Agent güncellemeleri yalnızca aşağıdakilerden indirir:

- Panelin kendi ana bilgisayarları: `panel.host`, `panel.public_host`, `panel.grpc_host` (düğümdeki `/opt/tervion-agent/config.yaml`'ye bakın).
- Geri döngü adresleri (yerel test).
- GitHub ana bilgisayarları (HTTPS gereklidir): `github.com`, `api.github.com`, `objects.githubusercontent.com`, `raw.githubusercontent.com`, `codeload.github.com`, `release-assets.githubusercontent.com`.

Başka herhangi bir üçüncü taraf barındırıcı reddedilir:

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> GitHub hızlandırma URL'yi (`https://gh-proxy.com/https://github.com/...` gibi) doğrudan `download_url` olarak kullanmayın: ana makinesi izin verilenler listesinde değil. Orijinal `https://github.com/...` URL'yi kullanın; Agent bunu kendi GitHub hızlanma ayarlarına göre yeniden yazar.

İki yaygın barındırma seçeneği:

A. GitHub Sürümü (GitHub'ye ulaşabilen düğümler için önerilir)

Herhangi bir genel depoda bir sürüm oluşturun, ikili dosyayı ve eşleşen `.sha256` dosyasını yükleyin ve asset indirme URL'yi kullanın (URL sürüm sayfasını değil):

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

B. Panelle aynı sunucu

Dosyayı Agent yapılandırmasında `panel.host` / `public_host` / `grpc_host` ile aynı ana bilgisayardan servis edin. Hızlı bir test için:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

URL'yi indirin: `http://<panel-host>:18080/tervion-agent-linux-arm`.
Ana bilgisayar adı, Agent yapılandırmasıyla tam olarak eşleşmelidir (IP ve alan adı birbirinin yerine kullanılamaz). Düğümün güvenlik duvarının bağlantı noktasına izin verdiğinden emin olun.

### 3.4 Sağlama toplamını hesaplayın

Agent, SHA-256 olmadan güncellemeleri reddediyor. Hesaplayın (macOS'de `shasum -a 256` kullanın):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

İstekte `checksum`'yi iletmek en basit seçenektir. Atlanırsa, Agent, `<download_url>.sha256`'yi getirir (çıplak 64 altıgenlik bir dize veya `sha256sum` tarzı bir çizginin her ikisi de çalışır).

### 3.5 API panelini çağırın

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

Notlar:

- `download_url` ayarlandığında `version` gereklidir; `source` yalnızca bir etikettir ve asset seçimini etkilemez.
- Her platformun farklı bir URL'si vardır. Her seferinde bir düğümü itin; toplu iş uç noktasını platforma özgü paketler için kullanmayın.
- Düğümde `update.public_key` yapılandırılmışsa panel, sağlama toplamını otomatik olarak imzalar. İmzanın sahtesi yapılamadığından el yapımı gRPC komutları reddedilir.

### 3.6 İlerlemeyi izleyin

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

Görev durumları: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- `done`, yeniden bağlandıktan sonra Agent'ın rapor ettiği sürümle doğrulanır.
- Panel tarafındaki görevler 40 dakika sonra zaman aşımına uğrar ve en fazla 3 denemeye izin verir (ilk + 2 yeniden deneme).
- Kullanıcı arayüzündeki Mevcut Agent sürümü, kalp atışından sonra güncellenir; ayrıca düğüm listesini de sorgulayabilirsiniz:

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. Yöntem 3: panel-yerel ikili dizin (yalnızca linux/amd64, linux/arm64)

İntranet/çevrimdışı ortamlar için uygundur. Dizin:

```text
<panel data dir>/binaries/active/tervion-agent/
```

Varsayılan kurulumda veri dizini `<install dir>/data`'dir, yani bu genellikle:

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

Örnek içerikler:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

Kurallar:

- Dosya adları `tervion-agent-{GOOS}-{GOARCH}` olmalıdır (`GOARCH`, `go env GOARCH`'den alınan değerdir; `arm`, armv6/v7'yi ayırt etmez).
- `VERSION` hedef sürümü içerir ve ikili dosyaların raporunun sürümüyle eşleşmelidir. Dizinde tüm platformlar için yalnızca bir `VERSION` dosyası bulunmaktadır.
- Dizin her basışta yeniden taranır, dolayısıyla ikili dosyaları ekledikten veya değiştirdikten sonra panelin yeniden başlatılması gerekmez.
- Panel, SHA-256'yı otomatik olarak hesaplar; sağlamanıza gerek yok.
- Kullanıcı arayüzünün Panelden güncelleme gösterip göstermemesi, panelin kendi platformunun (linux/amd64) yerel bir ikili programa sahip olup olmamasına bağlıdır. Diğer mimarilerdeki düğümler için düğme görünebilir ancak indirme işlemi başarısız olur; bunun yerine bölüm 3'ü kullanın.
- `source=panel` ile hedef sürüm `VERSION` dosyasından gelir; İstekteki `version` bunu geçersiz kılmaz.

Dağıtım örneği (`0755` dosya modunu koruyun):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

Eski sürümlerden yükseltilen kurulumlarda yine de `corefusion-agent` dizini ve dosya adları kullanılabilir. Panelin tarayıcısı eski dizinle uyumludur ancak `/api/v1/agent/download` yalnızca `tervion-agent`'deki dosyaları sunar. Yerel panel yükseltmesi 404 döndürürse, ikili dosyayı `tervion-agent` dizinine kopyalayın ve `VERSION`'yi güncelleyin.

---

## 5. Yöntem 4: manuel değiştirme (herhangi bir platform, çevrimdışı, panel mevcut değil)

Manuel değiştirme panel itmeyi atlar. Tek seferlik çalışma veya Linux olmayan sistemler için uygundur. Önce mevcut ikili dosyayı yedekleyin.

### 5.1 Linux (systemd, yeni kurulum)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

Daha eski kurulumlarda `/opt/corefusion-agent`, `corefusion-agent.service` ve `corefusion-agent` ikili dosyası kullanılabilir; gerçek yollar için `systemctl cat corefusion-agent`'yi kontrol edin.

### 5.2 Konteynerler

Agent'ın konteynerinde genellikle systemd yoktur:

1. Kabın içine monte edilmiş Agent ikili yolunu bulun.
2. Konteyneri durdurun.
3. İkili dosyayı değiştirin ve bir `.bak` saklayın.
4. Kapsayıcıyı başlatın ve günlüklerde `version=`'yi kontrol edin.

### 5.3 macOS / FreeBSD

Gerçek süreç yöneticisini (launchd, rc.d, süpervizör,…) kullanarak süreci durdurun, değiştirin ve başlatın. Agent bu platformlar üzerine kuruludur ancak düğüm çekirdekleri, güvenlik duvarı, hız sınırlama ve kontroller gibi panel özellikleri Linux araçlarına bağlıdır ve bunların çalıştırılması resmi olarak doğrulanmamıştır.

### 5.4 Değiştirmeden sonra onaylayın

Agent yeniden bağlandıktan sonra panelin Geçerli Agent sürümü güncellenir. El ile değiştirme, panel tarafında bir güncelleme görevi oluşturmaz; bu bekleniyor.

---

## 6. Geri alma

- Panelden gönderilen güncellemeler: panel bir `<binary>.bak` oluşturur ve değiştirmeden önce bir `.update-pending` işaretçisi yazar. Yeni ikili dosya işaretleyiciyle eşleşmeyen bir sürümle başlarsa Agent, `.bak`'den geri dönmeye çalışır; yeni ikili dosya hiç başlatılamıyorsa `.bak`'yi bölüm 5'te açıklandığı gibi manuel olarak geri yükleyin.
- Manuel değiştirme: Kendi `.bak.<timestamp>`'nizi saklayın; hizmeti durdurun, geri yükleyin ve yeniden başlatın.
- Panel kullanıcı arayüzü geri alma düğmesi Agent için değil, panel ikili dosyası için geçerlidir.

---

## 7. Sorun giderme

| Belirti / hata | Sebep | Eylem |
|-----------------|-------|--------|
| `400 unsupported os/arch` | linux/amd64 veya linux/arm64 olmayan bir düğüm için yerel panel kaynağının kullanılması | Özel bir URL (bölüm 3) veya manuel değiştirme (bölüm 5) kullanın |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | Panel-yerel dizininde bu platform için dosya yok | Doğru adlandırılmış bir ikili dosya ekleyin veya özel bir URL kullanın |
| `release vX has no asset tervion-agent-linux-arm` | Resmi sürümün bu platform için hiçbir dosyası yok | Kendiniz oluşturun ve `download_url` kullanın |
| `refuse agent update from untrusted host` | İndirme ana bilgisayarı panel ana makinesi/GitHub izin verilenler listesinde değil | Panel ana bilgisayarını veya GitHub Sürümü URL'yi kullanın |
| `refuse agent update ... over http (https required)` | GitHub ana bilgisayarları HTTPS kullanmalıdır | HTTPS URL kullanın |
| `checksum unavailable, refusing update` | `checksum` sağlanmadı ve `<url>.sha256`'ye ulaşılamıyor | `checksum`'yi geçin veya eşleşen bir `.sha256`'yi barındırın |
| `version mismatch: expected X, got Y` | `version` isteği ikili raporların sürümünden farklı | Bunları `-ldflags -X ...Version=` ile hizalayın veya isteği düzeltin |
| `server N already on version X` | Hedef sürüm, düğümün geçerli sürümüne eşittir | Özel bir sonek ekleyin veya yükseltmenin gerçekten gerekli olduğunu onaylayın |
| `update signature rejected` | Düğümde `update.public_key` var ancak komut imzası geçersiz | API panelini itin; komutları elle yapmayın |
| `server N is offline, cannot push update` | Düğüm çevrimiçi değil | Önce Agent bağlantısını geri yükleyin |
| `server N already has an update in progress` | Bu düğüm için başka bir güncelleme çalışıyor | Bitmesini veya zaman aşımını bekleyin (panel tarafında 40 dakika) |
| Agent yeniden başlatmanın ardından asla yeniden bağlanmıyor | İkili dosya başlatılamıyor, hatalı yapılandırma, bağlantı noktası/sertifika sorunu | `journalctl -u tervion-agent`'yi kontrol edin; `.bak`'yi geri yükleyin ve başlatın |

---

## 8. Hızlı başvuru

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
