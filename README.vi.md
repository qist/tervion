<!-- source: README.md | locale: vi | updated: 2026-12-29 -->
# TERVION

> Ngôn ngữ: [简体中文](README.md) · [English](README.en.md) · [繁體中文](README.zh-TW.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Español](README.es.md) · [Português](README.pt.md) · [Türkçe](README.tr.md) · [Bahasa Indonesia](README.id.md) · [ไทย](README.th.md) · Tiếng Việt · [العربية](README.ar.md) · [فارسی](README.fa.md)

Bảng điều khiển hoạt động dịch vụ proxy (Bảng điều khiển + Đại lý + cổng khách hàng): quản lý các nút và Đại lý, phân phối đến và đăng ký, gói/đơn đặt hàng/thanh toán, cấp chứng chỉ, tính toán lưu lượng truy cập và giới hạn tốc độ từ một nơi.

## Tài liệu

- [docs/README.vi.md](./docs/README.vi.md) — chỉ mục tài liệu
- [docs/USER-GUIDE.vi.md](./docs/USER-GUIDE.vi.md) — hướng dẫn cài đặt và vận hành
- [docs/node-tuning.vi.md](./docs/node-tuning.vi.md) — tinh chỉnh kernel và tăng cường bảo mật
- Các tài liệu kiến trúc và phát triển là tài liệu nội bộ và không được phân phối cùng với kho lưu trữ này

## Giấy phép

Dự án này được phát hành theo **MIT + No Capture License (MITNC-1.1)** (source-available, không phải mã nguồn mở theo OSI); xem toàn văn tại [LICENSE](./LICENSE).

```
Copyright (c) 2026 qist
```

### Sử dụng thương mại và lưu trữ thương mại

**Bất kỳ cá nhân hoặc tổ chức nào cũng có thể sử dụng dự án cho mục đích thương mại, bao gồm tự lưu trữ, dịch vụ trả phí, SaaS / lưu trữ / vận hành được quản lý, và sửa đổi hoặc phân phối lại, không cần ủy quyền bổ sung hay phí giấy phép, ngoại trừ các bên bị loại trừ mô tả bên dưới.**

Điểm chính của MITNC-1.1:

- Quyền kiểu MIT để sử dụng, sao chép, sửa đổi, hợp nhất, xuất bản, phân phối, cấp phép lại và bán được cấp cho tất cả mọi người, trừ các Bên Bị Loại Trừ. Bên Bị Loại Trừ là thực thể huấn luyện hoặc đặt hàng huấn luyện mô hình AI đa dụng hoặc nền tảng trên các tác phẩm của bên thứ ba được công khai và áp đặt "Hạn chế nghiên cứu không đối xứng" (Asymmetric Research Restriction) hoặc "Giới hạn VIP không đối xứng" (Asymmetric VIP Gating) đối với mô hình đó (bao gồm nhóm được kiểm soát, nhân sự hành động thay mặt và các trung gian lưu trữ hoặc phân phối mô hình bị hạn chế trong phạm vi được bao phủ); quyền sẽ phục hồi cho tương lai sau 30 ngày liên tục khắc phục.
- Việc phân phối lại và tác phẩm phái sinh (bao gồm bộ dữ liệu, điểm chuẩn và trọng số tinh chỉnh bắt nguồn từ dự án) phải giữ thông báo bản quyền, toàn văn giấy phép (bao gồm Mục 1 và 2) và mã định danh SPDX; không được chuyển giao giấy phép cho các Bên Bị Loại Trừ; quyền khai thác văn bản và dữ liệu được bảo lưu rõ ràng.
- Thành phần bên thứ ba (bao gồm `juju/ratelimit` theo LGPL-3.0, xray-core theo MPL-2.0 và tệp nhị phân `sing-box` độc lập) vẫn theo giấy phép riêng và không bị ảnh hưởng bởi điều khoản loại trừ (xem [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).

Xem chi tiết đầy đủ và lưu ý tuân thủ khu vực tại:

- [LEGAL.vi.md](./LEGAL.vi.md) — ghi chú pháp lý và tuân thủ
- [THIRD_PARTY_LICENSES.vi.md](./THIRD_PARTY_LICENSES.vi.md) — thành phần và giấy phép bên thứ ba
> Lưu ý: cây phụ thuộc hiện tại không chứa `sing` / `sing-shadowsocks`. Chương trình `sing-box` được phân phối riêng dùng GPL-3.0 trở lên; nếu bạn gửi kèm, hãy cung cấp nguồn tương ứng (xem [THIRD_PARTY_LICENSES.md](./THIRD_PARTY_LICENSES.md)).
