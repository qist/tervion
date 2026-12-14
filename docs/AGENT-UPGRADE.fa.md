<!-- source: AGENT-UPGRADE.md | locale: fa | updated: 2026-12-14 -->
# راهنمای ارتقاء TERVION Agent

> زبان‌ها: [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · فارسی

> این راهنما برای اپراتورهایی است که Agent را از طریق پنل ارتقا می دهند. این راهنما بر روی پلتفرم هایی غیر از linux/amd64 و linux/arm64 و ساخت Agent توسط خودتان تمرکز دارد. نسخه های رسمی فقط باینری های linux/amd64 و linux/arm64 را ارسال می کنند. پلتفرم های دیگر باید توسط شما ساخته و توزیع شوند.

## کوتاه ترین مسیر (خودساخته، پلت فرم غیر رسمی)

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

برای محدودیت های دقیق (لیست مجاز میزبان، تأیید نسخه، بازگشت به عقب) به بخش 3 مراجعه کنید.

---

## 1. پلت فرم و روش های موجود را بررسی کنید

Agent `GOOS` / `GOARCH` را در ضربان قلب خود گزارش می دهد و پانل بسته ارتقاء را بر اساس این مقادیر انتخاب می کند. در گره، اجرا کنید:

```bash
uname -s -m
```

پانل پلتفرمی را که در واقع هنگام فشار دادن به‌روزرسانی استفاده می‌کند، ثبت می‌کند:

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| پلت فرم | فایل انتشار رسمی | باینری پانل-محلی | سفارشی URL | تعویض دستی |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| سایر linux GOARCH (arm، 386، riscv64، loong64، ppc64le، s390x، …) | ❌ | ❌ (دانلود نقطه پایانی محدود شده است) | ✅ | ✅ |
| darwin/amd64، darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd و یونیکس دیگر | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> چرا توزیع محلی پانل محدود است: نقطه پایانی پانل `/api/v1/agent/download` فقط `os=linux` را با `arch=amd64|arm64` می پذیرد و فقط فایل های ELF را ارائه می دهد. حتی اگر `tervion-agent-linux-arm` در فهرست قرار داده شود، نقطه پایانی `400 unsupported os/arch` را برمی گرداند. برای پلتفرم های دیگر از جریان سفارشی URL در بخش 3 یا تعویض دستی در بخش 5 استفاده کنید.
>
> Agent در حال حاضر نمی تواند برای Windows متقابل کامپایل شود (برخی از کدهای پلتفرم خاص تطبیق داده نشده اند)، بنابراین Windows به عنوان پشتیبانی نشده علامت گذاری شده است.

---

## 2. روش 1: ارتقاء از رابط کاربری پنل (رسمی linux/amd64، linux/arm64)

### 2.1 پیش نیازها

- گره در پنل آنلاین است.
- یا:
 - پانل دارای یک باینری محلی Agent برای پلت فرم گره است (به بخش 4 مراجعه کنید). یا
 - پانل می تواند به نسخه های GitHub برسد (یا یک کانال کاری را در زیر تنظیمات سیستم → شتاب GitHub پیکربندی کرده اید).

### 2.2 مراحل

1. Node Management و سپس جزئیات گره مورد نظر را باز کنید.
2. در کارت به روز رسانی Agent، نسخه فعلی Agent را بررسی کنید.
3. یک منبع را انتخاب کنید:
 - به روز رسانی از پانل: از باینری پانل محلی استفاده می کند (نسخه محلی پانل در کنار آن نشان داده شده است).
 - به روز رسانی از GitHub: یک نسخه را انتخاب کنید (پانل فایل `tervion-agent-{os}-{arch}` را برای پلت فرم گره حل می کند).
4. روی update کلیک کنید. Agent بسته را دانلود می‌کند، SHA-256 را تأیید می‌کند، از باینری فعلی به‌عنوان `<binary>.bak` پشتیبان‌گیری می‌کند و خود را دوباره راه‌اندازی می‌کند.
5. صبر کنید تا Agent دوباره وصل شود. هسته‌ها/پراکسی‌هایی که قبلاً روی گره اجرا می‌شوند بازیافت نمی‌شوند (واحد systemd از `KillMode=process` استفاده می‌کند).
6. نسخه فعلی Agent پس از تکمیل به‌روزرسانی به نسخه هدف تغییر می‌کند.

### 2.3 ارتقاء دسته ای

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: هر گره فایل رسمی را برای os/arch خود حل می کند.
- `source=panel`: از باینری های پانل محلی استفاده می کند.
- `download_url` را به نقطه پایانی دسته ای منتقل نکنید: یک URL برای هر گره استفاده می شود و فقط برای خوشه هایی که همه گره ها پلتفرم یکسانی دارند مناسب است.

---

## 3. روش 2: خودتان Agent را بسازید و آن را از پنل عبور دهید (برای پلتفرم های دیگر توصیه می شود)

`update-agent` API پانل `download_url` + `checksum` صریح را می پذیرد، بنابراین هر پلتفرمی که می توانید بسازید و میزبانی کنید می تواند از طریق پنل ارتقا یابد.

### 3.1 ساخت

مثال برای linux/arm (armv7):

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` با ساخت Agent در مخزن Makefile مطابقت دارد.
- برای linux/arm64 از `GOARCH=arm64` استفاده کنید. برای linux/386 از `GOARCH=386` و غیره استفاده کنید.
- macOS: `GOOS=darwin GOARCH=arm64` (Agent ساخته می‌شود، اما ویژگی‌های فقط Linux مانند فایروال، محدودیت نرخ و مدیریت هسته در دسترس نیستند؛ اجرای آن به طور رسمی تأیید نشده است).
- شما باید رشته نسخه را کنترل کنید: بدون `-X ...Version=`، باینری نسخه تعبیه شده در مخزن را گزارش می دهد (به `internal/constants/version` مراجعه کنید). برای جلوگیری از برخورد با نسخه فعلی گره، یک پسوند برای ساخت های سفارشی اضافه کنید.

### 3.2 نسخه باید با درخواست پنل مطابقت داشته باشد

این پنل از `version` در درخواست به عنوان نسخه هدف استفاده می کند، سپس موفقیت نسخه ای را که Agent جدید پس از اتصال مجدد گزارش می کند، تأیید می کند. بنابراین:

- درخواست `version` باید برابر با مقدار `version=` در گزارش راه‌اندازی باینری جدید باشد:

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- اگر نسخه هدف با نسخه فعلی گره برابر باشد، پانل فشار را رد می کند: `server N already on version ...`.
- برای ساخت های سفارشی، از `-ldflags "-X ...Version=v1.1.2+custom.1"` استفاده کنید و `v1.1.2+custom.1` را در درخواست ارسال کنید. این هم فشار را مجبور می کند و هم به پانل اجازه می دهد آن را تأیید کند.

### 3.3 میزبانی باینری (گره باید بتواند آن را از یک میزبان مجاز دانلود کند)

Agent فقط به‌روزرسانی‌ها را از:

- میزبان خود پانل: `panel.host`، `panel.public_host`، `panel.grpc_host` (به `/opt/tervion-agent/config.yaml` در گره مراجعه کنید).
- آدرس های Loopback (تست محلی).
- میزبان GitHub (ضرورت HTTPS): `github.com`، `api.github.com`، `objects.githubusercontent.com`، `raw.githubusercontent.com`، `codeload.github.com`، `release-assets.githubusercontent.com`.

هر میزبان شخص ثالث دیگری رد می شود:

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> از شتاب GitHub URL (مانند `https://gh-proxy.com/https://github.com/...`) مستقیماً به عنوان `download_url` استفاده نکنید: میزبان آن در لیست مجاز نیست. از `https://github.com/...` اصلی URL استفاده کنید. Agent آن را مطابق تنظیمات شتاب GitHub خود بازنویسی می کند.

دو گزینه معمول میزبانی:

A. انتشار GitHub (برای گره هایی که می توانند به GitHub برسند توصیه می شود)

یک نسخه در هر مخزن عمومی ایجاد کنید، فایل باینری و یک فایل `.sha256` منطبق را آپلود کنید و از دانلود فایل URL (نه صفحه انتشار URL) استفاده کنید:

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

ب. همان میزبان به عنوان پانل

فایل را از همان میزبان `panel.host` / `public_host` / `grpc_host` در پیکربندی Agent ارائه کنید. برای تست سریع:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

دانلود URL: `http://<panel-host>:18080/tervion-agent-linux-arm`.
نام میزبان باید دقیقاً با پیکربندی Agent مطابقت داشته باشد (یک IP و یک نام دامنه قابل تعویض نیستند). مطمئن شوید که فایروال گره به پورت اجازه می دهد.

### 3.4 جمع کنترلی را محاسبه کنید

Agent به روز رسانی بدون SHA-256 را رد می کند. آن را محاسبه کنید (در macOS از `shasum -a 256` استفاده کنید):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

عبور `checksum` در درخواست ساده ترین گزینه است. اگر حذف شود، Agent `<download_url>.sha256` را واکشی می‌کند (یک رشته 64 سحرخیز لخت یا یک خط به سبک `sha256sum` هر دو کار می‌کنند).

### 3.5 پانل را API صدا کنید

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

یادداشت ها:

- هنگامی که `download_url` تنظیم شده است، `version` مورد نیاز است. `source` فقط یک برچسب است و بر انتخاب فایل تأثیری ندارد.
- هر پلتفرم دارای یک URL متفاوت است. یک گره را در یک زمان فشار دهید. از نقطه پایانی دسته ای برای بسته های پلتفرم خاص استفاده نکنید.
- اگر گره دارای `update.public_key` پیکربندی شده باشد، پانل به طور خودکار جمع کنترل را امضا می کند. دستورات دست ساز gRPC رد می شوند زیرا امضا نمی تواند جعل شود.

### 3.6 پیشرفت را تماشا کنید

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

وضعیت وظیفه: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- `done` توسط نسخه ای که Agent پس از اتصال مجدد گزارش می دهد تأیید می شود.
- کارهای کنار پانل پس از 40 دقیقه به پایان می رسد و حداکثر 3 بار اجازه می دهد (ابتدا + 2 تلاش مجدد).
- نسخه فعلی Agent در رابط کاربری پس از ضربان قلب به روز می شود. همچنین می توانید لیست گره ها را پرس و جو کنید:

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. روش 3: دایرکتوری باینری پانل-محلی (فقط linux/amd64، linux/arm64)

مناسب برای محیط های اینترانت/آفلاین. دایرکتوری:

```text
<panel data dir>/binaries/active/tervion-agent/
```

با نصب پیش فرض، داده dir `<install dir>/data` است، بنابراین معمولاً این است:

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

مطالب نمونه:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

قوانین:

- نام فایل ها باید `tervion-agent-{GOOS}-{GOARCH}` باشد (`GOARCH` مقدار `go env GOARCH` است؛ `arm` armv6/v7 را متمایز نمی کند).
- `VERSION` حاوی نسخه هدف است و باید با نسخه گزارش باینری مطابقت داشته باشد. فقط یک فایل `VERSION` برای همه پلتفرم ها در دایرکتوری وجود دارد.
- دایرکتوری در هر فشار دوباره اسکن می شود، بنابراین پس از افزودن یا جایگزینی باینری ها نیازی به راه اندازی مجدد پانل نیست.
- پانل SHA-256 را به طور خودکار محاسبه می کند. شما نیازی به ارائه آن ندارید.
- اینکه آیا رابط کاربری به‌روزرسانی از پانل را نشان می‌دهد به این بستگی دارد که پلتفرم خود پانل (linux/amd64) دارای باینری محلی باشد یا خیر. برای گره‌های معماری‌های دیگر، دکمه ممکن است ظاهر شود اما دانلود با شکست مواجه خواهد شد. به جای آن از بخش 3 استفاده کنید.
- با `source=panel`، نسخه مورد نظر از فایل `VERSION` می آید. `version` در درخواست آن را لغو نمی کند.

مثال استقرار (حفظ حالت فایل `0755`):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

نصب‌های ارتقا یافته از نسخه‌های قدیمی‌تر ممکن است همچنان از فهرست راهنمای `corefusion-agent` و نام فایل‌ها استفاده کنند. اسکنر پنل با دایرکتوری قدیمی سازگار است، اما `/api/v1/agent/download` فقط فایل های `tervion-agent` را ارائه می دهد. اگر ارتقاء محلی پانل 404 را برمی گرداند، باینری را در فهرست `tervion-agent` کپی کنید و `VERSION` را به روز کنید.

---

## 5. روش 4: تعویض دستی (هر پلت فرم، آفلاین، پانل در دسترس نیست)

تعویض دستی فشار پانل را دور می زند. برای سیستم های یکبار کار یا غیر Linux مناسب است. ابتدا از باینری فعلی نسخه پشتیبان تهیه کنید.

### 5.1 Linux (systemd، نصب جدید)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

نصب‌های قدیمی‌تر ممکن است از `/opt/corefusion-agent`، `corefusion-agent.service` و باینری `corefusion-agent` استفاده کنند. `systemctl cat corefusion-agent` را برای مسیرهای واقعی بررسی کنید.

### 5.2 ظروف

Agent معمولاً systemd داخل ظرف ندارد:

1. مسیر باینری Agent نصب شده در ظرف را پیدا کنید.
2. ظرف را متوقف کنید.
3. باینری را جایگزین کنید و یک `.bak` نگه دارید.
4. ظرف را راه اندازی کنید و `version=` را در گزارش ها بررسی کنید.

### 5.3 macOS / FreeBSD

با استفاده از مدیر فرآیند واقعی (راه اندازی، rc.d، سرپرست، …) فرآیند را متوقف، جایگزین و شروع کنید. Agent بر روی این پلتفرم‌ها ساخته می‌شود، اما ویژگی‌های پنل مانند هسته‌های گره، فایروال، محدود کردن نرخ و بررسی‌ها به ابزارهای Linux بستگی دارد و اجرای آن به‌طور رسمی تایید نشده است.

### 5.4 پس از تعویض تایید کنید

پس از اتصال مجدد Agent، نسخه فعلی پنل Agent به روز می شود. تعویض دستی یک کار به روز رسانی در سمت پانل ایجاد نمی کند. این مورد انتظار است.

---

## 6. بازگشت به عقب

- به روز رسانی های تحت فشار پانل: پانل یک `<binary>.bak` ایجاد می کند و یک نشانگر `.update-pending` را قبل از جایگزینی می نویسد. اگر باینری جدید با نسخه‌ای شروع شود که با نشانگر مطابقت ندارد، Agent سعی می‌کند از `.bak` برگردد. اگر باینری جدید اصلاً نمی تواند شروع شود، `.bak` را به صورت دستی همانطور که در بخش 5 توضیح داده شده است بازیابی کنید.
- تعویض دستی: `.bak.<timestamp>` خود را نگه دارید. سرویس را متوقف کنید، آن را بازیابی کنید و دوباره شروع کنید.
- دکمه بازگشت رابط کاربری پنل برای باینری پانل اعمال می شود، نه Agent.

---

## 7. عیب یابی

| علامت / خطا | علت | اقدام |
|-----------------|-------|--------|
| `400 unsupported os/arch` | استفاده از منبع پانل محلی برای گره‌ای که linux/amd64 یا linux/arm64 نیست | استفاده از URL سفارشی (بخش 3) یا جایگزین دستی (بخش 5) |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | هیچ فایلی برای آن پلتفرم در دایرکتوری پانل محلی وجود ندارد | یک باینری با نام صحیح اضافه کنید یا از یک URL سفارشی استفاده کنید |
| `release vX has no asset tervion-agent-linux-arm` | نسخه رسمی هیچ فایل برای آن پلتفرم ندارد | خودتان آن را بسازید و از `download_url` استفاده کنید |
| `refuse agent update from untrusted host` | میزبان دانلود در فهرست مجاز پنل میزبان/GitHub نیست | از میزبان پانل یا GitHub Release URL استفاده کنید |
| `refuse agent update ... over http (https required)` | هاست های GitHub باید از HTTPS استفاده کنند | از HTTPS URL استفاده کنید |
| `checksum unavailable, refusing update` | `checksum` ارائه نشده است و `<url>.sha256` غیرقابل دسترسی است | `checksum` را پاس کنید، یا میزبان یک `.sha256` منطبق باشید |
| `version mismatch: expected X, got Y` | درخواست `version` با نسخه ای که باینری گزارش می دهد متفاوت است | آنها را با `-ldflags -X ...Version=` تراز کنید یا درخواست را برطرف کنید |
| `server N already on version X` | نسخه هدف برابر با نسخه فعلی گره است | یک پسوند سفارشی اضافه کنید یا تأیید کنید که ارتقا واقعاً مورد نیاز است |
| `update signature rejected` | گره دارای `update.public_key` است، اما امضای فرمان نامعتبر است | از طریق پانل API عبور دهید. دستورات دست ساز را انجام ندهید |
| `server N is offline, cannot push update` | گره آنلاین نیست | ابتدا اتصال Agent را بازیابی کنید |
| `server N already has an update in progress` | به روز رسانی دیگری برای این گره در حال اجرا است | صبر کنید تا تمام شود یا زمان تمام شود (40 دقیقه در سمت پانل) |
| Agent هرگز پس از راه اندازی مجدد دوباره وصل نمی شود | باینری نمی تواند شروع شود، پیکربندی بد، مشکل پورت/گواهی | `journalctl -u tervion-agent` را بررسی کنید. `.bak` را بازیابی کرده و شروع کنید |

---

## 8. مرجع سریع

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
