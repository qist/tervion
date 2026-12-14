<!-- source: AGENT-UPGRADE.md | locale: vi | updated: 2026-12-14 -->
# Hướng dẫn nâng cấp TERVION Agent

> Ngôn ngữ: [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · Tiếng Việt · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> Hướng dẫn này dành cho người vận hành nâng cấp Agent thông qua bảng điều khiển. Nó tập trung vào các nền tảng khác ngoài linux/amd64 và linux/arm64, cũng như việc tự xây dựng Agent. Các bản phát hành chính thức chỉ bao gồm các tệp nhị phân linux/amd64 và linux/arm64; các nền tảng khác phải do bạn xây dựng và phân phối.

## Đường dẫn ngắn nhất (nền tảng tự xây dựng, không chính thức)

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

Xem phần 3 để biết các ràng buộc chi tiết (danh sách cho phép máy chủ, xác nhận phiên bản, khôi phục).

---

## 1. Kiểm tra nền tảng và các phương pháp có sẵn

Agent báo cáo `GOOS` / `GOARCH` theo nhịp tim của nó và bảng điều khiển chọn gói nâng cấp dựa trên các giá trị đó. Trên nút, chạy:

```bash
uname -s -m
```

Bảng điều khiển ghi lại nền tảng mà nó thực sự sử dụng khi đẩy một bản cập nhật:

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| Nền tảng | Tệp phát hành chính thức | Tệp nhị phân cục bộ của bảng điều khiển | URL tùy chỉnh | Thay thế thủ công |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| linux GOARCH khác (arm, 386, riscv64, loong64, ppc64le, s390x, …) | ❌ | ❌ (điểm cuối tải xuống bị hạn chế) | ✅ | ✅ |
| darwin/amd64, darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd và Unix khác | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> Tại sao phân phối bảng cục bộ bị hạn chế: điểm cuối bảng `/api/v1/agent/download` chỉ chấp nhận `os=linux` với `arch=amd64|arm64` và chỉ phục vụ các tệp ELF. Ngay cả khi `tervion-agent-linux-arm` được đặt trong thư mục, điểm cuối sẽ trả về `400 unsupported os/arch`. Đối với các nền tảng khác, hãy sử dụng quy trình URL tùy chỉnh trong phần 3 hoặc thay thế thủ công trong phần 5.
>
> Agent hiện không thể được biên dịch chéo cho Windows (một số mã dành riêng cho nền tảng không được điều chỉnh), vì vậy Windows được đánh dấu là không được hỗ trợ.

---

## 2. Phương pháp 1: nâng cấp từ giao diện người dùng bảng điều khiển (linux/amd64, linux/arm64 chính thức)

### 2.1 Điều kiện tiên quyết

- Nút đang trực tuyến trong bảng điều khiển.
- Hoặc:
 - bảng điều khiển có mã nhị phân Agent cục bộ cho nền tảng của nút (xem phần 4); hoặc
 - bảng điều khiển có thể đạt đến Bản phát hành GitHub (hoặc bạn đã định cấu hình kênh hoạt động trong Cài đặt hệ thống → Tăng tốc GitHub).

### 2.2 Các bước

1. Mở Quản lý nút và sau đó mở thông tin chi tiết của nút mục tiêu.
2. Trong thẻ Cập nhật Agent, hãy kiểm tra phiên bản Agent hiện tại.
3. Chọn một nguồn:
 - Cập nhật từ bảng điều khiển: sử dụng tệp nhị phân bảng cục bộ (phiên bản cục bộ của bảng điều khiển được hiển thị bên cạnh).
 - Cập nhật từ GitHub: chọn một bản phát hành (bảng điều khiển phân giải nội dung `tervion-agent-{os}-{arch}` cho nền tảng của nút).
4. Bấm vào cập nhật. Agent tải xuống gói, xác minh SHA-256, sao lưu tệp nhị phân hiện tại dưới dạng `<binary>.bak` và tự khởi động lại.
5. Đợi Agent kết nối lại. Các lõi/proxie đã chạy trên nút sẽ không được tái chế (đơn vị systemd sử dụng `KillMode=process`).
6. Phiên bản Agent hiện tại thay đổi thành phiên bản đích khi quá trình cập nhật hoàn tất.

### 2.3 Nâng cấp hàng loạt

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: mỗi nút phân giải nội dung chính thức cho hệ điều hành/vòm riêng của nó.
- `source=panel`: sử dụng các tệp nhị phân cục bộ.
- Không chuyển `download_url` đến điểm cuối lô: một URL được sử dụng cho mọi nút và chỉ phù hợp với các cụm trong đó tất cả các nút chia sẻ cùng một nền tảng.

---

## 3. Phương pháp 2: tự xây dựng Agent và đẩy nó qua bảng điều khiển (được khuyến nghị cho các nền tảng khác)

`update-agent` API của bảng điều khiển chấp nhận `download_url` + `checksum` rõ ràng, vì vậy mọi nền tảng bạn có thể xây dựng và lưu trữ đều có thể được nâng cấp thông qua bảng điều khiển.

### 3.1 Xây dựng

Ví dụ cho linux/arm (armv7):

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` khớp với bản dựng Agent trong kho lưu trữ Makefile.
- Đối với linux/arm64, hãy sử dụng `GOARCH=arm64`; đối với linux/386, hãy sử dụng `GOARCH=386`, v.v.
- macOS: `GOOS=darwin GOARCH=arm64` (bản dựng Agent, nhưng các tính năng chỉ dành cho Linux như tường lửa, giới hạn tốc độ và quản lý lõi không khả dụng; việc chạy nó không được xác thực chính thức).
- Bạn phải kiểm soát chuỗi phiên bản: không có `-X ...Version=`, tệp nhị phân sẽ báo cáo phiên bản được nhúng trong kho lưu trữ (xem `internal/constants/version`). Thêm hậu tố cho các bản dựng tùy chỉnh để tránh xung đột với phiên bản hiện tại của nút.

### 3.2 Phiên bản phải phù hợp với yêu cầu của bảng điều khiển

Bảng điều khiển sử dụng `version` trong yêu cầu làm phiên bản đích, sau đó xác nhận thành công bằng phiên bản mà Agent mới báo cáo sau khi kết nối lại. Vì vậy:

- Yêu cầu `version` phải bằng giá trị `version=` trong nhật ký khởi động của nhị phân mới:

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- Nếu phiên bản đích bằng phiên bản hiện tại của nút, bảng điều khiển sẽ từ chối đẩy: `server N already on version ...`.
- Đối với các bản dựng tùy chỉnh, hãy sử dụng `-ldflags "-X ...Version=v1.1.2+custom.1"` và gửi `v1.1.2+custom.1` trong yêu cầu. Điều này vừa buộc lực đẩy vừa cho phép bảng điều khiển xác nhận nó.

### 3.3 Lưu trữ tệp nhị phân (nút phải có khả năng tải xuống từ máy chủ được phép)

Agent chỉ tải xuống các bản cập nhật từ:

- Máy chủ riêng của bảng điều khiển: `panel.host`, `panel.public_host`, `panel.grpc_host` (xem `/opt/tervion-agent/config.yaml` trên nút).
- Địa chỉ vòng lặp (thử nghiệm cục bộ).
- Máy chủ GitHub (yêu cầu HTTPS): `github.com`, `api.github.com`, `objects.githubusercontent.com`, `raw.githubusercontent.com`, `codeload.github.com`, `release-assets.githubusercontent.com`.

Bất kỳ máy chủ bên thứ ba nào khác đều bị từ chối:

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> Không sử dụng trực tiếp bộ tăng tốc GitHub URL (chẳng hạn như `https://gh-proxy.com/https://github.com/...`) làm `download_url`: máy chủ của nó không có trong danh sách cho phép. Sử dụng `https://github.com/...` URL ban đầu; Agent viết lại nó theo cài đặt tăng tốc GitHub của riêng nó.

Hai tùy chọn lưu trữ phổ biến:

A. Bản phát hành GitHub (được khuyến nghị cho các nút có thể đạt tới GitHub)

Tạo bản phát hành trong bất kỳ kho lưu trữ công cộng nào, tải lên tệp nhị phân và tệp `.sha256` phù hợp, đồng thời sử dụng tải xuống nội dung URL (không phải trang phát hành URL):

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

B. Cùng một máy chủ với bảng điều khiển

Phục vụ tệp từ cùng một máy chủ với `panel.host` / `public_host` / `grpc_host` trong cấu hình Agent. Để kiểm tra nhanh:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

Tải xuống URL: `http://<panel-host>:18080/tervion-agent-linux-arm`.
Tên máy chủ phải khớp chính xác với cấu hình Agent (IP và tên miền không thể thay thế cho nhau). Đảm bảo tường lửa của nút cho phép cổng.

### 3.4 Tính tổng kiểm tra

Agent từ chối cập nhật không có SHA-256. Tính toán nó (trên macOS sử dụng `shasum -a 256`):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

Chuyển `checksum` trong yêu cầu là tùy chọn đơn giản nhất. Nếu bị bỏ qua, Agent sẽ tìm nạp `<download_url>.sha256` (cả chuỗi 64-hex trần hoặc dòng kiểu `sha256sum` đều hoạt động).

### 3.5 Gọi bảng API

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

Ghi chú:

- Khi `download_url` được đặt, cần có `version`; `source` chỉ là nhãn và không ảnh hưởng đến việc lựa chọn nội dung.
- Mỗi nền tảng đều có URL khác nhau. Đẩy từng nút một; không sử dụng điểm cuối hàng loạt cho các gói dành riêng cho nền tảng.
- Nếu nút đã được định cấu hình `update.public_key`, bảng sẽ tự động ký vào tổng kiểm tra. Các lệnh gRPC thủ công bị từ chối vì chữ ký không thể giả mạo.

### 3.6 Theo dõi tiến độ

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

Trạng thái nhiệm vụ: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- `done` được xác nhận theo phiên bản mà Agent báo cáo sau khi kết nối lại.
- Các tác vụ phía bảng điều khiển sẽ hết thời gian sau 40 phút và cho phép tối đa 3 lần thử (lần thử đầu tiên + 2 lần thử lại).
- Phiên bản Agent hiện tại trong giao diện người dùng cập nhật theo nhịp tim; bạn cũng có thể truy vấn danh sách nút:

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. Phương pháp 3: thư mục nhị phân cục bộ (chỉ linux/amd64, linux/arm64)

Thích hợp cho môi trường mạng nội bộ/ngoại tuyến. Thư mục:

```text
<panel data dir>/binaries/active/tervion-agent/
```

Với cài đặt mặc định, thư mục dữ liệu là `<install dir>/data`, vì vậy đây thường là:

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

Nội dung ví dụ:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

Quy tắc:

- Tên tệp phải là `tervion-agent-{GOOS}-{GOARCH}` (`GOARCH` là giá trị từ `go env GOARCH`; `arm` không phân biệt armv6/v7).
- `VERSION` chứa phiên bản đích và phải khớp với phiên bản trong báo cáo nhị phân. Chỉ có một tệp `VERSION` cho tất cả các nền tảng trong thư mục.
- Thư mục được quét lại sau mỗi lần đẩy, do đó không cần khởi động lại bảng điều khiển sau khi thêm hoặc thay thế các tệp nhị phân.
- Bảng điều khiển tự động tính toán SHA-256; bạn không cần phải cung cấp nó.
- Việc giao diện người dùng có hiển thị Cập nhật từ bảng điều khiển hay không tùy thuộc vào việc nền tảng riêng của bảng điều khiển (linux/amd64) có tệp nhị phân cục bộ hay không. Đối với các nút trên các kiến trúc khác, nút có thể xuất hiện nhưng quá trình tải xuống sẽ không thành công; sử dụng phần 3 thay thế.
- Với `source=panel`, phiên bản đích đến từ tệp `VERSION`; `version` trong yêu cầu không ghi đè lên nó.

Ví dụ triển khai (giữ chế độ tệp `0755`):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

Các bản cài đặt được nâng cấp từ các phiên bản cũ hơn vẫn có thể sử dụng tên tệp và thư mục `corefusion-agent`. Máy quét của bảng điều khiển tương thích với thư mục cũ, nhưng `/api/v1/agent/download` chỉ phục vụ các tệp từ `tervion-agent`. Nếu bản nâng cấp bảng cục bộ trả về 404, hãy sao chép tệp nhị phân vào thư mục `tervion-agent` và cập nhật `VERSION`.

---

## 5. Phương pháp 4: thay thế thủ công (mọi nền tảng, ngoại tuyến, không có bảng điều khiển)

Thay thế thủ công bỏ qua việc đẩy bảng điều khiển. Nó phù hợp cho các hệ thống làm việc một lần hoặc không phải Linux. Sao lưu nhị phân hiện tại trước.

### 5.1 Linux (systemd, cài đặt mới)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

Các bản cài đặt cũ hơn có thể sử dụng `/opt/corefusion-agent`, `corefusion-agent.service` và tệp nhị phân `corefusion-agent`; kiểm tra `systemctl cat corefusion-agent` để biết đường dẫn thực tế.

### 5.2 Thùng chứa

Agent thường không có systemd bên trong thùng chứa:

1. Xác định vị trí đường dẫn nhị phân Agent được gắn vào vùng chứa.
2. Dừng thùng chứa.
3. Thay thế mã nhị phân và giữ `.bak`.
4. Khởi động vùng chứa và kiểm tra `version=` trong nhật ký.

### 5.3 macOS / FreeBSD

Dừng, thay thế và bắt đầu quá trình bằng trình quản lý quy trình thực tế (launchd, rc.d, người giám sát, ...). Agent được xây dựng trên các nền tảng này, nhưng các tính năng của bảng điều khiển như lõi nút, tường lửa, giới hạn tốc độ và kiểm tra phụ thuộc vào các công cụ Linux và việc chạy nó không được xác thực chính thức.

### 5.4 Xác nhận sau khi thay thế

Sau khi Agent kết nối lại, phiên bản Agent hiện tại của bảng điều khiển sẽ cập nhật. Việc thay thế thủ công không tạo ra tác vụ cập nhật phía bảng điều khiển; điều này được mong đợi.

---

## 6. Khôi phục

- Cập nhật do bảng điều khiển đẩy: bảng điều khiển tạo `<binary>.bak` và ghi điểm đánh dấu `.update-pending` trước khi thay thế. Nếu tệp nhị phân mới bắt đầu bằng phiên bản không khớp với điểm đánh dấu, Agent sẽ cố gắng quay lại từ `.bak`; nếu tệp nhị phân mới hoàn toàn không thể khởi động, hãy khôi phục `.bak` theo cách thủ công như được mô tả trong phần 5.
- Thay thế thủ công: giữ `.bak.<timestamp>` của riêng bạn; dừng dịch vụ, khôi phục nó và bắt đầu lại.
- Nút Quay lại giao diện người dùng của bảng điều khiển áp dụng cho tệp nhị phân của bảng điều khiển, không phải Agent.

---

## 7. Khắc phục sự cố

| Triệu chứng/lỗi | nguyên nhân | hành động |
|-----------------|-------|--------|
| `400 unsupported os/arch` | Sử dụng nguồn bảng cục bộ cho nút không phải là linux/amd64 hoặc linux/arm64 | Sử dụng URL tùy chỉnh (phần 3) hoặc thay thế thủ công (phần 5) |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | Không có tệp nào cho nền tảng đó trong thư mục panel-local | Thêm tệp nhị phân được đặt tên chính xác hoặc sử dụng URL tùy chỉnh |
| `release vX has no asset tervion-agent-linux-arm` | Bản phát hành chính thức không có tệp cho nền tảng đó | Tự mình xây dựng và sử dụng `download_url` |
| `refuse agent update from untrusted host` | Máy chủ tải xuống không có trong danh sách cho phép panel-host/GitHub | Sử dụng máy chủ bảng điều khiển hoặc GitHub Release URL |
| `refuse agent update ... over http (https required)` | Máy chủ GitHub phải sử dụng HTTPS | Sử dụng HTTPS URL |
| `checksum unavailable, refusing update` | Không có `checksum` nào được cung cấp và `<url>.sha256` không thể truy cập được | Vượt qua `checksum` hoặc lưu trữ `.sha256` phù hợp |
| `version mismatch: expected X, got Y` | Yêu cầu `version` khác với phiên bản báo cáo nhị phân | Căn chỉnh chúng với `-ldflags -X ...Version=` hoặc sửa yêu cầu |
| `server N already on version X` | Phiên bản đích bằng phiên bản hiện tại của nút | Thêm hậu tố tùy chỉnh hoặc xác nhận việc nâng cấp là thực sự cần thiết |
| `update signature rejected` | Nút có `update.public_key`, nhưng chữ ký lệnh không hợp lệ | Đẩy qua bảng API; không tạo ra các lệnh thủ công |
| `server N is offline, cannot push update` | Nút không trực tuyến | Khôi phục kết nối Agent trước |
| `server N already has an update in progress` | Một bản cập nhật khác đang chạy cho nút này | Đợi nó kết thúc hoặc hết thời gian (40 phút ở phía bảng điều khiển) |
| Agent không bao giờ kết nối lại sau khi khởi động lại | Tệp nhị phân không thể khởi động, cấu hình sai, vấn đề về cổng/chứng chỉ | Kiểm tra `journalctl -u tervion-agent`; khôi phục `.bak` và bắt đầu |

---

## 8. Tham khảo nhanh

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
