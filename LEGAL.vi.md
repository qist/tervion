<!-- source: LEGAL.md | locale: vi | updated: 2026-12-29 -->
# Lưu ý về pháp lý và tuân thủ

> Bản dịch này chỉ nhằm mục đích tham khảo. Nếu có sai khác, bản gốc tiếng Trung sẽ được ưu tiên.

> Ngôn ngữ: [简体中文](LEGAL.md) · [English](LEGAL.en.md) · [繁體中文](LEGAL.zh-TW.md) · [Русский](LEGAL.ru.md) · [日本語](LEGAL.ja.md) · [한국어](LEGAL.ko.md) · [Deutsch](LEGAL.de.md) · [Français](LEGAL.fr.md) · [Español](LEGAL.es.md) · [Português](LEGAL.pt.md) · [Türkçe](LEGAL.tr.md) · [Bahasa Indonesia](LEGAL.id.md) · [ไทย](LEGAL.th.md) · Tiếng Việt · [العربية](LEGAL.ar.md) · [فارسی](LEGAL.fa.md)

> Tài liệu này giải thích giấy phép của TERVION, chính sách sử dụng thương mại, nghĩa vụ của bên thứ ba và các điểm tuân thủ mà người dùng nên xem trong khu vực pháp lý của riêng họ.
>
> **Tài liệu này không phải là tư vấn pháp lý.** Việc tuân thủ tùy thuộc vào khu vực triển khai, khách hàng và mô hình hoạt động của bạn; tham khảo ý kiến ​​​​của một luật sư địa phương có trình độ.
>
> *Bản dịch này được cung cấp để thuận tiện. Nếu nó khác với bản gốc tiếng Trung thì phiên bản tiếng Trung sẽ chiếm ưu thế.*

## 1. Giấy phép dự án

TERVION được phát hành theo **MIT + No Capture License (MITNC-1.1)** (source-available, không phải mã nguồn mở theo OSI); xem toàn văn tại [LICENSE](./LICENSE).

```
Copyright (c) 2026 qist
SPDX-License-Identifier: LicenseRef-MITNC-1.1
```

Giấy phép cấp quyền kiểu MIT để sử dụng, sao chép, sửa đổi, hợp nhất, xuất bản, phân phối, cấp phép lại và bán cho tất cả mọi người, trừ các Bên Bị Loại Trừ. Bên Bị Loại Trừ là thực thể huấn luyện hoặc đặt hàng huấn luyện mô hình AI đa dụng hoặc nền tảng trên các tác phẩm của bên thứ ba được công khai và áp đặt "Hạn chế nghiên cứu không đối xứng" (Asymmetric Research Restriction) hoặc "Giới hạn VIP không đối xứng" (Asymmetric VIP Gating) đối với mô hình đó (bao gồm nhóm được kiểm soát, nhân sự hành động thay mặt và các trung gian lưu trữ hoặc phân phối mô hình bị hạn chế trong phạm vi được bao phủ). Không cấp quyền bản quyền, bằng sáng chế hoặc quyền khác cho các Bên Bị Loại Trừ, và mọi quyền khai thác văn bản và dữ liệu được bảo lưu rõ ràng; quyền sẽ tự động phục hồi cho tương lai sau 30 ngày liên tục khắc phục có thể kiểm chứng công khai.
## 2. Sử dụng thương mại và lưu trữ thương mại: được phép rõ ràng

**Bất kỳ cá nhân hoặc tổ chức nào cũng có thể sử dụng TERVION cho mục đích thương mại, bao gồm:**

- tự lưu trữ và triển khai nội bộ;
- dịch vụ proxy / node trả phí;
- cung cấp SaaS, lưu trữ, vận hành được quản lý và tích hợp hệ thống cho bên thứ ba;
- sửa đổi, tùy biến và phân phối (kể cả cùng phần cứng hoặc như một phần của giải pháp).

**Ngoại trừ các Bên Bị Loại Trừ, không cần ủy quyền bổ sung hay phí giấy phép.**

Áp dụng các điều khoản của MITNC-1.1:

- Việc phân phối lại và tác phẩm phái sinh (bao gồm bộ dữ liệu, điểm chuẩn và trọng số tinh chỉnh bắt nguồn từ dự án) phải giữ thông báo bản quyền, toàn văn giấy phép (bao gồm Mục 1 và 2) và mã định danh SPDX; không được chuyển giao giấy phép cho các Bên Bị Loại Trừ.
- Thành phần bên thứ ba (xem mục 3) vẫn theo giấy phép riêng và không bị ảnh hưởng bởi điều khoản loại trừ.
- Không cấp quyền nào cho các Bên Bị Loại Trừ và mọi quyền khai thác văn bản và dữ liệu được dành riêng.
## 3. Các thành phần và phân phối lại của bên thứ ba

Các thành phần chính của bên thứ ba và giấy phép của chúng được liệt kê trong [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.vi.md).

Ghi chú đặc biệt:

- Cây phụ thuộc hiện tại không liên kết `github.com/sagernet/sing` hay `sing-shadowsocks`. Phụ thuộc nguồn duy nhất có copyleft mạnh là `github.com/juju/ratelimit` (LGPL-3.0 với ngoại lệ liên kết tĩnh); khi phân phối tệp nhị phân, hãy giữ thông báo giấy phép và cung cấp đường dẫn truy cập nguồn.
- Khi chạy, bảng điều khiển có thể tải xuống hoặc gọi các chương trình độc lập như Xray-core, sing-box và Caddy. Chúng **không được phân phối trong kho lưu trữ này**, nhưng nếu bạn gửi chúng cùng với sản phẩm phân phối của mình, bạn phải tuân thủ giấy phép của chúng (đặc biệt là GPL-3.0 của sing-box: cung cấp nguồn tương ứng). Hysteria2 và TUIC là các giao thức được sing-box thực hiện, không phải các giao thức nhị phân độc lập.
- Dữ liệu GeoIP/GeoSite đi kèm (GeoLite2, `geoip.dat`, `geosite.dat`) phải tuân theo giấy phép dữ liệu riêng; xác minh các điều khoản trước khi sử dụng thương mại.

## 4. Tuân thủ khu vực và trách nhiệm của người dùng

TERVION là **phần mềm đa năng**: nó không cung cấp bất kỳ proxy hoặc dịch vụ mạng nào, không cung cấp nút, băng thông hoặc thông tin xác thực và không thu phí. Hoạt động là trách nhiệm của người triển khai.

Người triển khai/điều hành phải xác định xem hoạt động kinh doanh của họ có yêu cầu giấy phép, hồ sơ hoặc đánh giá bảo mật trong phạm vi quyền hạn của họ hay không, bao gồm nhưng không giới hạn ở:

- **Trung Quốc đại lục**: giấy phép kinh doanh viễn thông giá trị gia tăng (ICP/IDC/ISP, v.v.), nộp ICP, MLPS, đánh giá bảo mật truyền dữ liệu xuyên biên giới và các nghĩa vụ theo Luật An ninh mạng, Luật bảo mật dữ liệu và Luật bảo vệ thông tin cá nhân. Không sử dụng phần mềm này cho các mục đích vi phạm luật pháp địa phương.
- **EU/Anh**: GDPR / GDPR của Vương quốc Anh, quyền riêng tư điện tử, nghĩa vụ của bộ xử lý/bộ kiểm soát theo Đạo luật dịch vụ kỹ thuật số (DSA), tuân thủ ghi nhật ký và cookie.
- **Hoa Kỳ**: luật về quyền riêng tư của tiểu bang, kiểm soát xuất khẩu mã hóa (EAR) và sàng lọc các biện pháp trừng phạt.
- **Các khu vực khác**: viễn thông địa phương, thông tin liên lạc được mã hóa, quản lý nội dung, bản địa hóa dữ liệu và các quy tắc bảo vệ người tiêu dùng.

Người dùng đồng ý không sử dụng phần mềm này cho:

- Các hoạt động vi phạm luật hiện hành hoặc các quy tắc kiểm soát/trừng phạt xuất khẩu;
- Xâm phạm quyền sở hữu trí tuệ, quyền riêng tư hoặc các quyền hợp pháp khác;
- Phân phối nội dung bất hợp pháp, tấn công mạng, lừa đảo hoặc hoạt động tội phạm khác.

**Mọi trách nhiệm pháp lý phát sinh từ việc sử dụng hoặc sử dụng sai mục đích phần mềm này thuộc về người dùng.**

## 5. Bảo vệ dữ liệu và quyền riêng tư

Bảng điều khiển có thể lưu trữ tài khoản, chi tiết liên hệ, đơn đặt hàng, gọi lại thanh toán, đăng ký, thống kê lưu lượng truy cập và nhật ký đăng nhập/hoạt động. Với tư cách là bộ xử lý/bộ điều khiển, người vận hành phải:

- Cung cấp cho người dùng chính sách quyền riêng tư và nhận được sự đồng ý cần thiết;
- Tuân theo việc giảm thiểu dữ liệu và đặt khoảng thời gian lưu giữ hợp lý cho nhật ký và số liệu thống kê (dự án cung cấp các chính sách dọn sạch nhật ký mà người vận hành phải định cấu hình);
- Hỗ trợ các yêu cầu truy cập, chỉnh sửa và xóa thông tin cá nhân;
- Áp dụng kiểm soát quyền truy cập và mã hóa vào cơ sở dữ liệu, bản sao lưu, khóa riêng của chứng chỉ và thông tin xác thực thanh toán;
- Hoàn thành đánh giá truyền dữ liệu xuyên biên giới khi triển khai xuyên biên giới.

## 6. Tuyên bố miễn trừ trách nhiệm

Phần mềm này được cung cấp “nguyên trạng” theo MITNC-1.1, không có bảo đảm rõ ràng hoặc ngầm định nào, bao gồm khả năng thương mại, sự phù hợp cho mục đích cụ thể và không vi phạm. Người giữ bản quyền không chịu trách nhiệm về các thiệt hại trực tiếp, gián tiếp, ngẫu nhiên hoặc hệ quả phát sinh từ việc sử dụng phần mềm này.
## 7. Liên hệ

- Dự án: <https://github.com/qist/tervion>
- Các câu hỏi về tuân thủ/cấp phép thương mại: sử dụng Vấn đề của dự án hoặc chi tiết liên hệ được công bố trên trang kho lưu trữ.
