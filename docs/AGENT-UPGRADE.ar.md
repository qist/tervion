<!-- source: AGENT-UPGRADE.md | locale: ar | updated: 2026-12-14 -->
# دليل ترقية TERVION Agent

> اللغات: [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · العربية · [فارسی](AGENT-UPGRADE.fa.md)

> هذا الدليل مخصص للمشغلين الذين يقومون بترقية Agent من خلال اللوحة. وهو يركز على منصات أخرى غير linux/amd64 وlinux/arm64، وعلى بناء Agent بنفسك. تقوم الإصدارات الرسمية فقط بشحن ثنائيات linux/amd64 وlinux/arm64؛ يجب أن تقوم أنت بإنشاء منصات أخرى وتوزيعها.

## أقصر مسار (منصة ذاتية البناء وغير رسمية)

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

راجع القسم 3 للاطلاع على القيود التفصيلية (القائمة المسموح بها للمضيف، وتأكيد الإصدار، والتراجع).

---

## 1. التحقق من المنصة والطرق المتاحة

تقوم Agent بالإبلاغ عن `GOOS` / `GOARCH` في نبضاتها، وتختار اللوحة حزمة الترقية بناءً على تلك القيم. على العقدة، قم بتشغيل:

```bash
uname -s -m
```

تسجل اللوحة النظام الأساسي الذي تستخدمه فعليًا عند دفع التحديث:

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| منصة | ملفات الإصدار الرسمية | لوحة ثنائية محلية | مخصص URL | الاستبدال اليدوي |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| أخرى linux GOARCH (arm، 386، riscv64، loong64، ppc64le، s390x، ...) | ❌ | ❌ (تنزيل نقطة النهاية مقيد) | ✅ | ✅ |
| darwin/amd64، darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd وغيرها من يونيكس | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> لماذا يكون التوزيع المحلي للوحة محدودًا: نقطة نهاية اللوحة `/api/v1/agent/download` تقبل فقط `os=linux` مع `arch=amd64|arm64`، ولا تخدم سوى ملفات ELF. حتى إذا تم وضع `tervion-agent-linux-arm` في الدليل، فستُرجع نقطة النهاية `400 unsupported os/arch`. بالنسبة للأنظمة الأساسية الأخرى، استخدم تدفق URL المخصص في القسم 3، أو الاستبدال اليدوي في القسم 5.
>
> لا يمكن حاليًا تجميع Agent بشكل مشترك لـ Windows أيضًا (لم يتم تكييف بعض التعليمات البرمجية الخاصة بالنظام الأساسي)، لذلك تم وضع علامة على Windows على أنها غير مدعومة.

---

## 2. الطريقة الأولى: الترقية من واجهة مستخدم اللوحة (linux/amd64، linux/arm64 الرسمية)

### 2.1 المتطلبات الأساسية

- العقدة متصلة بالإنترنت في اللوحة.
- إما:
 - تحتوي اللوحة على ثنائي Agent محلي لمنصة العقدة (انظر القسم 4)؛ أو
 - يمكن أن تصل اللوحة إلى إصدارات GitHub (أو قمت بتكوين قناة عمل ضمن إعدادات النظام → GitHub Acceleration).

### 2.2 الخطوات

1. افتح إدارة العقد ثم تفاصيل العقدة المستهدفة.
2. في بطاقة التحديث Agent، تحقق من إصدار Agent الحالي.
3. اختر مصدرًا:
 - التحديث من اللوحة: يستخدم الثنائي المحلي للوحة (يظهر الإصدار المحلي للوحة بجواره).
 - التحديث من GitHub: اختر إصدارًا (تقوم اللوحة بحل أصل `tervion-agent-{os}-{arch}` للنظام الأساسي للعقدة).
4. انقر فوق التحديث. يقوم Agent بتنزيل الحزمة، والتحقق من SHA-256، وعمل نسخة احتياطية للملف الثنائي الحالي باسم `<binary>.bak`، وإعادة تشغيل نفسه.
5. انتظر حتى يتم إعادة توصيل Agent. لا يتم إعادة تدوير النوى/الوكلاء الذين يعملون بالفعل على العقدة (تستخدم وحدة systemd `KillMode=process`).
6. يتغير الإصدار الحالي Agent إلى الإصدار المستهدف عند اكتمال التحديث.

### 2.3 ترقية الدفعة

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: تقوم كل عقدة بحل الأصل الرسمي لنظام التشغيل/القوس الخاص بها.
- `source=panel`: يستخدم الثنائيات المحلية للوحة.
- لا تقم بتمرير `download_url` إلى نقطة نهاية الدُفعة: يتم استخدام URL واحد لكل عقدة ويناسب فقط المجموعات حيث تشترك جميع العقد في نفس النظام الأساسي.

---

## 3. الطريقة الثانية: قم ببناء Agent بنفسك وادفعه عبر اللوحة (موصى به للأنظمة الأساسية الأخرى)

تقبل `update-agent` API الخاصة باللوحة `download_url` + `checksum`، لذلك يمكن ترقية أي نظام أساسي يمكنك إنشاؤه واستضافته من خلال اللوحة.

### 3.1 البناء

مثال لـ linux/arm (armv7):

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- يتطابق `-tags agent` مع بنية Agent الموجودة في Makefile الخاص بالمستودع.
- بالنسبة إلى linux/arm64، استخدم `GOARCH=arm64`؛ بالنسبة إلى linux/386، استخدم `GOARCH=386`، وما إلى ذلك.
- macOS: `GOOS=darwin GOARCH=arm64` (تم إنشاء Agent، لكن ميزات Linux فقط مثل جدار الحماية وتحديد المعدل والإدارة الأساسية غير متوفرة؛ ولم يتم التحقق من صحة تشغيله رسميًا).
- يجب عليك التحكم في سلسلة الإصدار: بدون `-X ...Version=`، يقوم الثنائي بالإبلاغ عن الإصدار المضمن في المستودع (راجع `internal/constants/version`). أضف لاحقة للبنيات المخصصة لتجنب الاصطدام بالإصدار الحالي للعقدة.

### 3.2 يجب أن يتطابق الإصدار مع طلب اللوحة

تستخدم اللوحة `version` في الطلب كإصدار مستهدف، ثم تؤكد النجاح من خلال الإصدار الذي يبلغ عنه Agent الجديد بعد إعادة الاتصال. لذلك:

- يجب أن يساوي الطلب `version` قيمة `version=` في سجل بدء تشغيل الملف الثنائي الجديد:

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- إذا كان الإصدار المستهدف يساوي الإصدار الحالي للعقدة، فسترفض اللوحة الدفع: `server N already on version ...`.
- بالنسبة للإصدارات المخصصة، استخدم `-ldflags "-X ...Version=v1.1.2+custom.1"` وأرسل `v1.1.2+custom.1` في الطلب. يؤدي هذا إلى فرض الدفع والسماح للوحة بتأكيده.

### 3.3 استضافة الملف الثنائي (يجب أن تكون العقدة قادرة على تنزيله من مضيف مسموح به)

يقوم Agent بتنزيل التحديثات فقط من:

- مضيفو اللوحة: `panel.host`، `panel.public_host`، `panel.grpc_host` (انظر `/opt/tervion-agent/config.yaml` على العقدة).
- عناوين الاسترجاع (الاختبار المحلي).
- مضيفات GitHub (مطلوب HTTPS): `github.com`، `api.github.com`، `objects.githubusercontent.com`، `raw.githubusercontent.com`، `codeload.github.com`، `release-assets.githubusercontent.com`.

يتم رفض أي مضيف آخر لجهة خارجية:

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> لا تستخدم تسريع GitHub URL (مثل `https://gh-proxy.com/https://github.com/...`) مباشرة مثل `download_url`: مضيفه غير موجود في القائمة المسموح بها. استخدم `https://github.com/...` URL الأصلي؛ يعيد Agent كتابته وفقًا لإعدادات تسريع GitHub الخاصة به.

خياران شائعان للاستضافة:

A. إصدار GitHub (موصى به للعقد التي يمكن أن تصل إلى GitHub)

أنشئ إصدارًا في أي مستودع عام، وقم بتحميل الملف الثنائي وملف `.sha256` المطابق، واستخدم تنزيل الأصل URL (وليس صفحة الإصدار URL):

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

ب. نفس مضيف اللوحة

قم بخدمة الملف من نفس المضيف مثل `panel.host` / `public_host` / `grpc_host` في تكوين Agent. لاختبار سريع:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

تنزيل URL: `http://<panel-host>:18080/tervion-agent-linux-arm`.
يجب أن يتطابق اسم المضيف تمامًا مع تكوين Agent (عنوان IP واسم المجال غير قابلين للتبديل). تأكد من أن جدار الحماية الخاص بالعقدة يسمح بالمنفذ.

### 3.4 حساب المجموع الاختباري

يرفض Agent التحديثات بدون SHA-256. احسبها (على macOS استخدم `shasum -a 256`):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

يعد تمرير `checksum` في الطلب هو الخيار الأبسط. إذا تم حذفه، فإن Agent يجلب `<download_url>.sha256` (يعمل كلاهما بسلسلة سداسية 64 سداسية أو سطر بنمط `sha256sum`).

### 3.5 اتصل باللوحة API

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

ملاحظات:

- عند ضبط `download_url`، يكون `version` مطلوبًا؛ `source` هي مجرد تسمية ولا تؤثر على اختيار الملفات.
- كل منصة لديها URL مختلفة. ادفع عقدة واحدة في كل مرة؛ لا تستخدم نقطة النهاية الدفعية للحزم الخاصة بالنظام الأساسي.
- إذا تم تكوين `update.public_key` للعقدة، فستقوم اللوحة بتوقيع المجموع الاختباري تلقائيًا. يتم رفض أوامر gRPC المصنوعة يدويًا لأنه لا يمكن تزوير التوقيع.

### 3.6 مشاهدة التقدم

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

حالات المهمة: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- تم تأكيد `done` بواسطة الإصدار الذي أبلغ عنه Agent بعد إعادة الاتصال.
- تنتهي مهلة المهام على جانب اللوحة بعد 40 دقيقة وتسمح بما يصل إلى 3 محاولات (المحاولات الأولية + محاولتان).
- يتم تحديث الإصدار الحالي Agent في واجهة المستخدم بعد نبضات القلب؛ يمكنك أيضًا الاستعلام عن قائمة العقدة:

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. الطريقة الثالثة: الدليل الثنائي المحلي للوحة (linux/amd64، linux/arm64 فقط)

مناسبة لبيئات الإنترانت/غير المتصلة بالإنترنت. الدليل:

```text
<panel data dir>/binaries/active/tervion-agent/
```

مع التثبيت الافتراضي، يكون دليل البيانات هو `<install dir>/data`، لذلك يكون عادةً:

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

محتويات المثال:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

القواعد:

- يجب أن تكون أسماء الملفات `tervion-agent-{GOOS}-{GOARCH}` (`GOARCH` هي القيمة من `go env GOARCH`؛ `arm` لا تميز بينarmv6/v7).
- يحتوي `VERSION` على الإصدار المستهدف ويجب أن يطابق الإصدار الموجود في تقرير الثنائيات. يوجد ملف `VERSION` واحد فقط لجميع الأنظمة الأساسية في الدليل.
- تتم إعادة فحص الدليل في كل مرة يتم فيها الضغط عليه، لذلك لا يلزم إعادة تشغيل اللوحة بعد إضافة الثنائيات أو استبدالها.
- تقوم اللوحة بحساب SHA-256 تلقائيًا؛ لا تحتاج إلى تقديمه.
- يعتمد ما إذا كانت واجهة المستخدم تعرض التحديث من اللوحة على ما إذا كان النظام الأساسي الخاص باللوحة (linux/amd64) يحتوي على ثنائي محلي. بالنسبة للعقد الموجودة في البنى الأخرى، قد يظهر الزر ولكن سيفشل التنزيل؛ استخدم القسم 3 بدلاً من ذلك.
- مع `source=panel`، يأتي الإصدار المستهدف من ملف `VERSION`؛ ولا يتجاوزه `version` الموجود في الطلب.

مثال النشر (الاحتفاظ بوضع الملف `0755`):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

قد تستمر عمليات التثبيت التي تمت ترقيتها من الإصدارات الأقدم في استخدام دليل `corefusion-agent` وأسماء الملفات. يتوافق الماسح الضوئي الخاص باللوحة مع الدليل القديم، لكن `/api/v1/agent/download` يخدم فقط الملفات من `tervion-agent`. إذا قامت ترقية اللوحة المحلية بإرجاع 404، فانسخ الملف الثنائي إلى دليل `tervion-agent` وقم بتحديث `VERSION`.

---

## 5. الطريقة الرابعة: الاستبدال اليدوي (أي نظام أساسي، غير متصل بالإنترنت، اللوحة غير متوفرة)

الاستبدال اليدوي يتجاوز دفع اللوحة. إنها مناسبة للعمل لمرة واحدة أو للأنظمة غير Linux. قم بعمل نسخة احتياطية من الملف الثنائي الحالي أولاً.

### 5.1 Linux (systemd، تثبيت جديد)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

قد تستخدم عمليات التثبيت الأقدم `/opt/corefusion-agent`، و`corefusion-agent.service`، والثنائي `corefusion-agent`؛ تحقق من `systemctl cat corefusion-agent` لمعرفة المسارات الفعلية.

### 5.2 الحاويات

عادةً لا تحتوي Agent على systemd داخل الحاوية:

1. حدد موقع المسار الثنائي Agent المثبت في الحاوية.
2. أوقف الحاوية.
3. استبدل الثنائي واحتفظ بـ `.bak`.
4. ابدأ الحاوية وتحقق من `version=` في السجلات.

### 5.3 macOS / FreeBSD

قم بإيقاف العملية واستبدالها وبدءها باستخدام مدير العملية الفعلي (launchd، rc.d، المشرف، ...). يعتمد Agent على هذه الأنظمة الأساسية، لكن ميزات اللوحة مثل مراكز العقد وجدار الحماية وتحديد المعدل والفحوصات تعتمد على أدوات Linux، ولم يتم التحقق من صحة تشغيلها رسميًا.

### 5.4 التأكيد بعد الاستبدال

بعد إعادة توصيل Agent، يتم تحديث إصدار Agent الحالي للوحة. لا يؤدي الاستبدال اليدوي إلى إنشاء مهمة تحديث على جانب اللوحة؛ هذا هو المتوقع.

---

## 6. التراجع

- التحديثات التي يتم دفعها بواسطة اللوحة: تقوم اللوحة بإنشاء `<binary>.bak` وتكتب علامة `.update-pending` قبل الاستبدال. إذا بدأ الثنائي الجديد بإصدار لا يتطابق مع العلامة، فإن Agent يحاول التراجع عن `.bak`؛ إذا لم يتمكن الثنائي الجديد من البدء على الإطلاق، قم باستعادة `.bak` يدويًا كما هو موضح في القسم 5.
- الاستبدال اليدوي: احتفظ بـ `.bak.<timestamp>` الخاص بك؛ قم بإيقاف الخدمة واستعادتها والبدء من جديد.
- ينطبق زر التراجع عن واجهة مستخدم اللوحة على اللوحة الثنائية، وليس على Agent.

---

## 7. استكشاف الأخطاء وإصلاحها

| الأعراض / الخطأ | السبب | العمل |
|-----------------|-------|--------|
| `400 unsupported os/arch` | استخدام مصدر اللوحة المحلي لعقدة ليست linux/amd64 أو linux/arm64 | استخدم URL مخصصًا (القسم 3) أو الاستبدال اليدوي (القسم 5) |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | لا يوجد ملف لهذا النظام الأساسي في الدليل المحلي للوحة | قم بإضافة ثنائي مسمى بشكل صحيح، أو استخدم URL مخصص |
| `release vX has no asset tervion-agent-linux-arm` | الإصدار الرسمي ليس له ملفات لتلك المنصة | قم ببنائه بنفسك واستخدم `download_url` |
| `refuse agent update from untrusted host` | مضيف التنزيل غير موجود في القائمة المسموح بها لمضيف اللوحة/GitHub | استخدم مضيف اللوحة أو إصدار GitHub URL |
| `refuse agent update ... over http (https required)` | يجب على مضيفي GitHub استخدام HTTPS | استخدم HTTPS URL |
| `checksum unavailable, refusing update` | لم يتم توفير `checksum` ولا يمكن الوصول إلى `<url>.sha256` | قم بتمرير `checksum`، أو قم باستضافة `.sha256` المطابق |
| `version mismatch: expected X, got Y` | يختلف طلب `version` عن إصدار التقارير الثنائية | قم بمحاذاتها مع `-ldflags -X ...Version=` أو قم بإصلاح الطلب |
| `server N already on version X` | الإصدار المستهدف يساوي الإصدار الحالي للعقدة | قم بإضافة لاحقة مخصصة، أو تأكد من أن الترقية مطلوبة بالفعل |
| `update signature rejected` | تحتوي العقدة على `update.public_key`، لكن توقيع الأمر غير صالح | ادفع عبر اللوحة API؛ لا تصنع الأوامر يدويًا |
| `server N is offline, cannot push update` | العقدة ليست على الانترنت | قم باستعادة اتصال Agent أولاً |
| `server N already has an update in progress` | يتم تشغيل تحديث آخر لهذه العقدة | انتظر حتى تنتهي أو تنتهي مهلة (40 دقيقة على جانب اللوحة) |
| لا يتم إعادة الاتصال Agent أبدًا بعد إعادة التشغيل | لا يمكن بدء تشغيل الملف الثنائي، تكوين سيء، مشكلة في المنفذ/الشهادة | تحقق من `journalctl -u tervion-agent`؛ قم باستعادة `.bak` وابدأ |

---

## 8. مرجع سريع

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
