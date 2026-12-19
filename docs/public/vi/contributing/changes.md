---
title: Thực hiện thay đổi
description: "Pull request gửi NSGo cần gì: mọi backend, kiểm thử, tài liệu và một dòng changelog."
group: Đóng góp
order: 112
---

## Trước khi bắt đầu

Mở issue hoặc thảo luận cho mọi thứ lớn hơn một bản sửa lỗi, để thống nhất thiết kế trước. Câu hỏi mở được quyết định trong [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions).

## Mọi backend

Thay đổi ở một backend thường cũng thuộc về các backend khác. Hãy làm nó trên mọi target, hoặc mở một [issue](https://github.com/nsgo-dev/nsgo/issues/new) cho khoảng trống, gắn nhãn nền tảng của nó.

## Kiểm tra

```sh
go tool nsgo check   # vet every package
go tool nsgo test    # every package's tests
```

Thêm kiểm thử cho phần bạn sửa, và chạy [gallery](../contributing.md#gallery) trên các nền tảng đã chạm tới. Định dạng bằng `gofmt`; CI thất bại với tệp chưa định dạng.

## Pull request

1. Đặt tiêu đề theo Conventional Commit, như `fix(linux): keep the caret after a paste`; nó trở thành squash commit.
2. Điền mẫu: target đã chạm tới, ảnh chụp trước và sau, các kiểm tra đã chạy.
3. Điền khối `Local CI`: commit bạn đã push, nền `main` của nó, mỗi lệnh kèm mã thoát dạng `→ N`, kết quả, và những gì lần chạy cục bộ không bao phủ.

Một bot gắn nhãn pull request là `local-ci-pass`, `local-ci-fail` hoặc `local-ci-skipped` dựa trên khối đó. Các kiểm tra bắt buộc vẫn quyết định việc merge.

Một `fix` thay đổi mã mà không thay đổi kiểm thử nào (tệp `_test.go`, fixture trong `testdata` hoặc `internal/moduletest`) sẽ bị gắn nhãn `needs-regression-test` cho đến khi thêm kiểm thử, hoặc cho đến khi phần mô tả có một dòng bắt đầu bằng `No test:` nêu lý do, chẳng hạn lỗi chỉ hiện trên thiết bị thật, bộ gõ hoặc khi mất thiết bị GPU. Nhãn này không bao giờ chặn việc merge.

## Tài liệu và changelog

- Cập nhật tài liệu có thông tin thay đổi: `docs/architecture/` cho cách NSGo hoạt động, `docs/public/` cho cách ứng dụng dùng nó ([Tài liệu và trang web](docs.md)).
- Giữ `README.md` và `docs/readme/README.zh-CN.md` tương đương.
- Ghi những gì người dùng thấy thành một dòng, như `(#12 by @you)`, trong một tệp riêng ở `changelog.d/` dưới tiêu đề của nó, như `### Fixed` ([định dạng](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)).
- Đặt các thay đổi buộc ứng dụng phải sửa mã dưới `### Breaking`, kèm cách cập nhật. Việc chỉ đổi tên hoặc chuyển chỗ thì giữ tên cũ thêm một bản phụ dưới dạng khai báo chuyển tiếp có `//go:fix inline` và `Deprecated:`, ghi dưới `### Deprecated` ([đổi tên và chuyển chỗ](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/api-stability.md#renames-and-moves)).
