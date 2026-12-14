<!-- source: AGENT-UPGRADE.md | locale: th | updated: 2026-12-14 -->
# คู่มือการอัพเกรด TERVION Agent

> ภาษา: [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · ไทย · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> คู่มือนี้จัดทำขึ้นสำหรับผู้ปฏิบัติงานที่อัพเกรด Agent ผ่านแผงควบคุม โดยมุ่งเน้นไปที่แพลตฟอร์มอื่นนอกเหนือจาก linux/amd64 และ linux/arm64 และในการสร้าง Agent ด้วยตัวคุณเอง รีลีสอย่างเป็นทางการมีเฉพาะไบนารี linux/amd64 และ linux/arm64 เท่านั้น คุณต้องสร้างและจัดจำหน่ายแพลตฟอร์มอื่น ๆ

## เส้นทางที่สั้นที่สุด (แพลตฟอร์มที่สร้างขึ้นเองและไม่เป็นทางการ)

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

ดูส่วนที่ 3 สำหรับข้อจำกัดโดยละเอียด (รายการที่อนุญาตของโฮสต์ การยืนยันเวอร์ชัน การย้อนกลับ)

---

## 1. ตรวจสอบแพลตฟอร์มและวิธีการที่มีอยู่

Agent รายงาน `GOOS` / `GOARCH` ในจังหวะการเต้นของหัวใจ และแผงควบคุมจะเลือกแพ็คเกจอัปเกรดตามค่าเหล่านั้น บนโหนด ให้รัน:

```bash
uname -s -m
```

แผงจะบันทึกแพลตฟอร์มที่ใช้จริงเมื่อทำการอัพเดต:

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| แพลตฟอร์ม | เนื้อหาที่เผยแพร่อย่างเป็นทางการ | ไบนารีภายในแผง | URL แบบกำหนดเอง | การเปลี่ยนด้วยตนเอง |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| อื่นๆ linux GOARCH (arm, 386, riscv64, loong64, ppc64le, s390x, …) | ❌ | ❌ (จำกัดการดาวน์โหลดปลายทาง) | ✅ | ✅ |
| darwin/amd64, darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd และ Unix อื่น ๆ | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> เหตุใดการกระจายภายในแผงจึงมีจำกัด: จุดสิ้นสุดของแผง `/api/v1/agent/download` ยอมรับเฉพาะ `os=linux` กับ `arch=amd64|arm64` และให้บริการเฉพาะไฟล์ ELF เท่านั้น แม้ว่า `tervion-agent-linux-arm` จะถูกวางในไดเร็กทอรี จุดปลายจะส่งคืน `400 unsupported os/arch` สำหรับแพลตฟอร์มอื่นๆ ให้ใช้โฟลว์ URL แบบกำหนดเองในส่วนที่ 3 หรือการเปลี่ยนด้วยตนเองในส่วนที่ 5
>
> ขณะนี้ Agent ไม่สามารถคอมไพล์ข้ามสำหรับ Windows ได้เช่นกัน (โค้ดเฉพาะแพลตฟอร์มบางตัวไม่ได้รับการดัดแปลง) ดังนั้น Windows จึงถูกทำเครื่องหมายว่าไม่รองรับ

---

## 2. วิธีที่ 1: อัปเกรดจากแผง UI (อย่างเป็นทางการ linux/amd64, linux/arm64)

### 2.1 ข้อกำหนดเบื้องต้น

- โหนดออนไลน์อยู่ในแผงควบคุม
- อย่างใดอย่างหนึ่ง:
 - แผงมีไบนารี Agent ในเครื่องสำหรับแพลตฟอร์มของโหนด (ดูหัวข้อที่ 4) หรือ
 - แผงควบคุมสามารถเข้าถึงรุ่น GitHub ได้ (หรือคุณได้กำหนดค่าช่องทางการทำงานภายใต้การตั้งค่าระบบ → การเร่งความเร็ว GitHub)

### 2.2 ขั้นตอน

1. เปิด Node Management จากนั้นดูรายละเอียดของโหนดเป้าหมาย
2. ในการ์ดอัพเดต Agent ให้ตรวจสอบเวอร์ชันปัจจุบันของ Agent
3. เลือกแหล่งที่มา:
 - อัปเดตจากพาเนล: ใช้ไบนารีภายในพาเนล (เวอร์ชันภายในของพาเนลจะแสดงอยู่ข้างๆ)
 - อัปเดตจาก GitHub: เลือกรุ่น (แผงควบคุมจะแก้ไขเนื้อหา `tervion-agent-{os}-{arch}` สำหรับแพลตฟอร์มของโหนด)
4. คลิกอัปเดต Agent ดาวน์โหลดแพ็คเกจ ตรวจสอบ SHA-256 สำรองข้อมูลไบนารีปัจจุบันเป็น `<binary>.bak` และรีสตาร์ทตัวเอง
5. รอให้ Agent เชื่อมต่อใหม่ แกน/พรอกซีที่ทำงานบนโหนดอยู่แล้วจะไม่ถูกรีไซเคิล (หน่วย systemd ใช้ `KillMode=process`)
6. เวอร์ชันปัจจุบันของ Agent จะเปลี่ยนเป็นเวอร์ชันเป้าหมายเมื่อการอัปเดตเสร็จสิ้น

### 2.3 การอัพเกรดเป็นชุด

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: แต่ละโหนดแก้ไขเนื้อหาอย่างเป็นทางการสำหรับระบบปฏิบัติการ/arch ของตัวเอง
- `source=panel`: ใช้ไบนารีภายในแผง
- อย่าส่งผ่าน `download_url` ไปยังจุดสิ้นสุดของแบตช์: URL หนึ่งตัวจะถูกใช้สำหรับทุกโหนด และเหมาะกับคลัสเตอร์ที่โหนดทั้งหมดใช้แพลตฟอร์มเดียวกันเท่านั้น

---

## 3. วิธีที่ 2: สร้าง Agent ด้วยตัวเองแล้วดันผ่านแผงควบคุม (แนะนำสำหรับแพลตฟอร์มอื่น)

`update-agent` API ของแผงควบคุมยอมรับ `download_url` + `checksum` อย่างชัดเจน ดังนั้นแพลตฟอร์มใดๆ ที่คุณสามารถสร้างและโฮสต์สามารถอัปเกรดผ่านแผงควบคุมได้

### 3.1 โครงสร้าง

ตัวอย่างสำหรับ linux/arm (armv7):

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` ตรงกับ Agent บิลด์ใน Makefile ของที่เก็บ
- สำหรับ linux/arm64 ให้ใช้ `GOARCH=arm64`; สำหรับ linux/386 ให้ใช้ `GOARCH=386` และอื่นๆ
- macOS: `GOOS=darwin GOARCH=arm64` (Agent บิวด์ แต่ฟีเจอร์เฉพาะของ Linux เช่น ไฟร์วอลล์ การจำกัดอัตรา และการจัดการคอร์ไม่พร้อมใช้งาน การรันไม่ได้รับการตรวจสอบอย่างเป็นทางการ)
- คุณต้องควบคุมสตริงเวอร์ชัน: หากไม่มี `-X ...Version=` ไบนารีจะรายงานเวอร์ชันที่ฝังอยู่ในที่เก็บ (ดู `internal/constants/version`) เพิ่มส่วนต่อท้ายสำหรับบิลด์ที่กำหนดเองเพื่อหลีกเลี่ยงการขัดแย้งกับเวอร์ชันปัจจุบันของโหนด

### 3.2 เวอร์ชันจะต้องตรงกับคำขอของคณะผู้พิจารณา

แผงควบคุมใช้ `version` ในคำขอเป็นเวอร์ชันเป้าหมาย จากนั้นยืนยันความสำเร็จตามเวอร์ชันที่ Agent ใหม่รายงานหลังจากเชื่อมต่อใหม่ ดังนั้น:

- คำขอ `version` ต้องเท่ากับค่า `version=` ในบันทึกการเริ่มต้นของไบนารีใหม่:

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- หากเวอร์ชันเป้าหมายเท่ากับเวอร์ชันปัจจุบันของโหนด แผงควบคุมจะปฏิเสธการพุช: `server N already on version ...`
- สำหรับบิลด์แบบกำหนดเอง ให้ใช้ `-ldflags "-X ...Version=v1.1.2+custom.1"` และส่ง `v1.1.2+custom.1` ในคำขอ การดำเนินการนี้จะบังคับทั้งการกดและปล่อยให้แผงควบคุมยืนยัน

### 3.3 โฮสต์ไบนารี่ (โหนดจะต้องสามารถดาวน์โหลดได้จากโฮสต์ที่ได้รับอนุญาต)

Agent ดาวน์โหลดเฉพาะการอัพเดตจาก:

- โฮสต์ของแผงควบคุม: `panel.host`, `panel.public_host`, `panel.grpc_host` (ดู `/opt/tervion-agent/config.yaml` บนโหนด)
- ที่อยู่แบบวนกลับ (การทดสอบในพื้นที่)
- โฮสต์ GitHub (ต้องใช้ HTTPS): `github.com`, `api.github.com`, `objects.githubusercontent.com`, `raw.githubusercontent.com`, `codeload.github.com`, `release-assets.githubusercontent.com`

โฮสต์บุคคลที่สามอื่นๆ ถูกปฏิเสธ:

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> อย่าใช้การเร่งความเร็ว GitHub URL (เช่น `https://gh-proxy.com/https://github.com/...`) โดยตรงกับ `download_url`: โฮสต์ไม่อยู่ในรายการที่อนุญาต ใช้ `https://github.com/...` URL ดั้งเดิม Agent เขียนใหม่ตามการตั้งค่าการเร่งความเร็ว GitHub ของตัวเอง

สองตัวเลือกการโฮสต์ทั่วไป:

A. GitHub Release (แนะนำสำหรับโหนดที่สามารถเข้าถึง GitHub)

สร้างรีลีสในพื้นที่เก็บข้อมูลสาธารณะ อัปโหลดไบนารีและไฟล์ `.sha256` ที่ตรงกัน และใช้การดาวน์โหลดเนื้อหา URL (ไม่ใช่หน้ารีลีส URL):

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

B. โฮสต์เดียวกันกับแผงควบคุม

ให้บริการไฟล์จากโฮสต์เดียวกันกับ `panel.host` / `public_host` / `grpc_host` ในการกำหนดค่า Agent สำหรับการทดสอบอย่างรวดเร็ว:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

ดาวน์โหลด URL: `http://<panel-host>:18080/tervion-agent-linux-arm`
ชื่อโฮสต์ต้องตรงกับการกำหนดค่า Agent ทุกประการ (IP และชื่อโดเมนไม่สามารถใช้แทนกันได้) ตรวจสอบให้แน่ใจว่าไฟร์วอลล์ของโหนดอนุญาตพอร์ต

### 3.4 คำนวณเช็คซัม

Agent ปฏิเสธการอัปเดตโดยไม่มี SHA-256 คำนวณ (บน macOS ใช้ `shasum -a 256`):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

การส่ง `checksum` ในคำขอถือเป็นตัวเลือกที่ง่ายที่สุด หากละเว้น Agent จะดึงข้อมูล `<download_url>.sha256` (สตริง 64-hex เปล่าหรือบรรทัดสไตล์ `sha256sum` ใช้งานได้ทั้งคู่)

### 3.5 เรียกแผง API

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

หมายเหตุ:

- เมื่อตั้งค่า `download_url` จำเป็นต้องใช้ `version` `source` เป็นเพียงป้ายกำกับและไม่ส่งผลต่อการเลือกเนื้อหา
- แต่ละแพลตฟอร์มจะมี URL ที่แตกต่างกัน กดทีละโหนด อย่าใช้จุดสิ้นสุดแบบแบตช์สำหรับแพ็คเกจเฉพาะแพลตฟอร์ม
- หากโหนดมีการกำหนดค่า `update.public_key` แผงควบคุมจะลงนามการตรวจสอบผลรวมโดยอัตโนมัติ คำสั่ง gRPC ที่ประดิษฐ์ขึ้นด้วยมือถูกปฏิเสธเนื่องจากไม่สามารถปลอมแปลงลายเซ็นได้

### 3.6 ดูความคืบหน้า

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

สถานะของงาน: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`

- `done` ได้รับการยืนยันโดยเวอร์ชันที่ Agent รายงานหลังจากเชื่อมต่อใหม่
- งานฝั่งแผงจะหมดเวลาหลังจาก 40 นาที และอนุญาตได้สูงสุด 3 ครั้ง (เริ่มต้น + ลองใหม่ 2 ครั้ง)
- เวอร์ชัน Agent ปัจจุบันใน UI จะอัปเดตหลังการเต้นของหัวใจ คุณยังสามารถสืบค้นรายการโหนดได้:

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. วิธีที่ 3: ไดเร็กทอรีไบนารีภายในแผง (linux/amd64, linux/arm64 เท่านั้น)

เหมาะสำหรับสภาพแวดล้อมอินทราเน็ต/ออฟไลน์ ไดเรกทอรี:

```text
<panel data dir>/binaries/active/tervion-agent/
```

ด้วยการติดตั้งเริ่มต้น data dir คือ `<install dir>/data` ดังนั้นโดยปกติจะเป็น:

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

เนื้อหาตัวอย่าง:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

กฎ:

- ชื่อไฟล์ต้องเป็น `tervion-agent-{GOOS}-{GOARCH}` (`GOARCH` เป็นค่าจาก `go env GOARCH`; `arm` ไม่ได้แยกความแตกต่าง armv6/v7)
- `VERSION` มีเวอร์ชันเป้าหมายและต้องตรงกับเวอร์ชันที่รายงานไบนารี มีไฟล์ `VERSION` เพียงไฟล์เดียวสำหรับทุกแพลตฟอร์มในไดเร็กทอรี
- ไดเร็กทอรีจะถูกสแกนใหม่ทุกครั้งที่กด ดังนั้นจึงไม่จำเป็นต้องรีสตาร์ทแผงหลังจากเพิ่มหรือแทนที่ไบนารี
- แผงควบคุมจะคำนวณ SHA-256 โดยอัตโนมัติ คุณไม่จำเป็นต้องจัดเตรียมมัน
- UI จะแสดงการอัปเดตจากพาเนลหรือไม่นั้นขึ้นอยู่กับว่าแพลตฟอร์มของพาเนล (linux/amd64) มีไบนารีในเครื่องหรือไม่ สำหรับโหนดบนสถาปัตยกรรมอื่น ปุ่มอาจปรากฏขึ้นแต่การดาวน์โหลดจะล้มเหลว ใช้ส่วนที่ 3 แทน
- ด้วย `source=panel` เวอร์ชันเป้าหมายจะมาจากไฟล์ `VERSION` `version` ในคำขอไม่ได้แทนที่มัน

ตัวอย่างการปรับใช้ (เก็บโหมดไฟล์ `0755`):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

การติดตั้งที่อัปเกรดจากเวอร์ชันเก่าอาจยังคงใช้ไดเรกทอรี `corefusion-agent` และชื่อไฟล์ เครื่องสแกนของแผงควบคุมเข้ากันได้กับไดเร็กทอรีดั้งเดิม แต่ `/api/v1/agent/download` ให้บริการเฉพาะไฟล์จาก `tervion-agent` เท่านั้น หากการอัพเกรดภายในแผงควบคุมส่งคืน 404 ให้คัดลอกไบนารีลงในไดเร็กทอรี `tervion-agent` และอัพเดต `VERSION`

---

## 5. วิธีที่ 4: การเปลี่ยนด้วยตนเอง (ทุกแพลตฟอร์ม ออฟไลน์ แผงควบคุมไม่พร้อมใช้งาน)

การเปลี่ยนแผงแบบบายพาสด้วยตนเอง เหมาะสำหรับงานแบบครั้งเดียวหรือระบบที่ไม่ใช่ Linux สำรองข้อมูลไบนารีปัจจุบันก่อน

### 5.1 Linux (systemd, ติดตั้งใหม่)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

การติดตั้งที่เก่ากว่าอาจใช้ไบนารี `/opt/corefusion-agent`, `corefusion-agent.service` และ `corefusion-agent` ตรวจสอบ `systemctl cat corefusion-agent` สำหรับเส้นทางจริง

### 5.2 ตู้คอนเทนเนอร์

โดยทั่วไป Agent จะไม่มี systemd อยู่ภายในคอนเทนเนอร์:

1. ค้นหาเส้นทางไบนารี Agent ที่ติดตั้งอยู่ในคอนเทนเนอร์
2. หยุดภาชนะ
3. แทนที่ไบนารีและเก็บ `.bak` ไว้
4. เริ่มต้นคอนเทนเนอร์และตรวจสอบ `version=` ในบันทึก

### 5.3 macOS / FreeBSD

หยุด แทนที่ และเริ่มกระบวนการโดยใช้ตัวจัดการกระบวนการจริง (launchd, rc.d, supervisor, …) Agent สร้างขึ้นบนแพลตฟอร์มเหล่านี้ แต่คุณสมบัติของแผงควบคุม เช่น โหนดคอร์ ไฟร์วอลล์ การจำกัดอัตรา และการตรวจสอบ ขึ้นอยู่กับเครื่องมือ Linux และการรันนั้นไม่ได้รับการตรวจสอบอย่างเป็นทางการ

### 5.4 ยืนยันหลังการเปลี่ยน

หลังจากที่ Agent เชื่อมต่อใหม่แล้ว เวอร์ชันปัจจุบันของแผงควบคุมจะอัปเดต Agent การเปลี่ยนด้วยตนเองไม่ได้สร้างงานอัพเดตที่ฝั่งแผง คาดว่าสิ่งนี้

---

## 6. ย้อนกลับ

- การอัปเดตที่ผลักดันโดยแผง: แผงควบคุมจะสร้าง `<binary>.bak` และเขียนเครื่องหมาย `.update-pending` ก่อนที่จะเปลี่ยน หากไบนารีใหม่เริ่มต้นด้วยเวอร์ชันที่ไม่ตรงกับเครื่องหมาย Agent จะพยายามย้อนกลับจาก `.bak` หากไบนารีใหม่ไม่สามารถเริ่มทำงานได้เลย ให้กู้คืน `.bak` ด้วยตนเองตามที่อธิบายไว้ในส่วน 5
- การเปลี่ยนด้วยตนเอง: เก็บ `.bak.<timestamp>` ของคุณเองไว้ หยุดบริการ กู้คืน และเริ่มต้นใหม่อีกครั้ง
- ปุ่มย้อนกลับ UI ของแผงใช้กับไบนารีของแผง ไม่ใช่ Agent

---

## 7. การแก้ไขปัญหา

| อาการ/ข้อผิดพลาด | สาเหตุ | การดำเนินการ |
|-----------------|-------|--------|
| `400 unsupported os/arch` | การใช้แหล่งที่มาภายในแผงควบคุมสำหรับโหนดที่ไม่ใช่ linux/amd64 หรือ linux/arm64 | ใช้ URL แบบกำหนดเอง (ส่วนที่ 3) หรือการเปลี่ยนด้วยตนเอง (ส่วนที่ 5) |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | ไม่มีไฟล์สำหรับแพลตฟอร์มนั้นในไดเรกทอรีภายในแผง | เพิ่มไบนารีที่มีชื่ออย่างถูกต้อง หรือใช้ URL ที่กำหนดเอง |
| `release vX has no asset tervion-agent-linux-arm` | รีลีสอย่างเป็นทางการไม่มีแอสเซ็ตสำหรับแพลตฟอร์มนั้น | สร้างมันขึ้นมาเองและใช้ `download_url` |
| `refuse agent update from untrusted host` | โฮสต์การดาวน์โหลดไม่อยู่ในรายการที่อนุญาตของแผง-โฮสต์/GitHub | ใช้โฮสต์แผงควบคุมหรือ GitHub Release URL |
| `refuse agent update ... over http (https required)` | โฮสต์ GitHub ต้องใช้ HTTPS | ใช้ HTTPS URL |
| `checksum unavailable, refusing update` | ไม่มี `checksum` ที่ให้มา และไม่สามารถเข้าถึง `<url>.sha256` ได้ | ผ่าน `checksum` หรือโฮสต์ `.sha256` ที่ตรงกัน |
| `version mismatch: expected X, got Y` | คำขอ `version` แตกต่างจากเวอร์ชันที่รายงานไบนารี | จัดตำแหน่งให้ตรงกับ `-ldflags -X ...Version=` หรือแก้ไขคำขอ |
| `server N already on version X` | เวอร์ชันเป้าหมายเท่ากับเวอร์ชันปัจจุบันของโหนด | เพิ่มส่วนต่อท้ายที่กำหนดเอง หรือยืนยันว่าจำเป็นต้องอัปเกรดจริงๆ |
| `update signature rejected` | โหนดมี `update.public_key` แต่ลายเซ็นคำสั่งไม่ถูกต้อง | ดันผ่านแผง API; อย่าสร้างคำสั่งด้วยมือ |
| `server N is offline, cannot push update` | โหนดไม่ออนไลน์ | คืนค่าการเชื่อมต่อ Agent ก่อน |
| `server N already has an update in progress` | กำลังรันการอัปเดตอื่นสำหรับโหนดนี้ | รอจนเสร็จหรือหมดเวลา (40 นาทีที่ฝั่งแผง) |
| Agent ไม่เคยเชื่อมต่อใหม่หลังจากรีสตาร์ท | ไบนารี่ไม่สามารถเริ่มต้นได้ การกำหนดค่าไม่ถูกต้อง ปัญหาพอร์ต/ใบรับรอง | ตรวจสอบ `journalctl -u tervion-agent`; กู้คืน `.bak` และเริ่มต้น |

---

## 8. อ้างอิงด่วน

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
