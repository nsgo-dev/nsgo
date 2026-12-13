---
title: Phát hành và cập nhật
description: Phát hành trên GitHub và itch.io, và để ứng dụng tự cập nhật qua các kênh và phát hành theo giai đoạn.
group: Xây dựng và phát hành
order: 86
---

## Phát hành trên GitHub

Bản build máy tính ghi `install.sh` và `install.ps1` vào `dist/releases`, cài từ repository GitHub trong `release.github`, hoặc Git remote `origin`. Tải lên các tệp của bản phát hành:

```sh
gh release create v1.2.0 dist/releases/*.*
```

Sau đó người dùng cài hoặc cập nhật bằng một dòng lệnh mà bản build in ra:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Script kiểm tra checksum, rồi dùng ảnh đĩa, trình quản lý gói Linux hoặc trình cài đặt Windows im lặng. `HELLO_VERSION=1.1.0` (tên ứng dụng của bạn viết hoa) chọn một bản phát hành.

## Phát hành trên itch.io

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Khi đã đặt `BUTLER_API_KEY`, build và tải lên:

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

Sau lần tải lên web đầu tiên, đặt loại game là HTML trên itch.io ([Butler](https://itch.io/docs/butler/pushing.html)).

## Cập nhật

`updates` khiến ứng dụng tự cập nhật, theo cách của từng nền tảng:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. Chạy `nsgo keygen`. Commit khóa công khai dưới dạng `updates.key`; giữ khóa bí mật trong `NSGO_UPDATES_KEY` ở nơi build bản phát hành, như secret của CI.
2. Khi có `NSGO_UPDATES_KEY`, mỗi bản build trực tiếp ký trình cài đặt và ghi `appcast-<target>.xml`, một feed [Sparkle](https://sparkle-project.org). Tải chúng lên cùng trình cài đặt. Khi thay trình cài đặt hoặc APK, các feed cũ và tổng kiểm tra của chúng cho đích đó sẽ bị xóa. Các kênh Windows dùng chung tệp cài đặt, nên hãy dùng thư mục đầu ra riêng cho từng kênh.
3. `-release-notes notes.md` thêm ghi chú phát hành vào lời nhắc cập nhật.

| Nền tảng | Cách cập nhật |
| --- | --- |
| macOS | Sparkle tải, kiểm tra và cài ảnh đĩa mới; menu ứng dụng có mục Kiểm tra cập nhật… |
| Windows | WinSparkle chạy trình cài đặt mới ở chế độ im lặng |
| Linux, Android | Ứng dụng tải và kiểm tra gói, rồi cài khi người dùng đồng ý |
| iOS | App Store cập nhật nó |
| Web | `updater.Check` đề nghị tải lại phiên bản mới |

### Kiểm tra bản phát hành trực tiếp

Trước khi gộp các nguồn cấp hoặc tải tệp lên, hãy kiểm tra ngoại tuyến từng bản phát hành `direct`. Lệnh dùng `updates.key` để xác minh chữ ký của bộ cài đặt, đồng thời kiểm tra URL và tổng kiểm SHA-256. Nếu thiếu tệp hoặc chữ ký, lệnh sẽ báo lỗi.

```sh
nsgo publish preflight updates -target macos_universal,windows_x64 -channel direct -installers \
  -version 1.2.0 -build-number 12 -previous-build 11 -json
```

Dùng lại các giá trị đã truyền cho `nsgo build`, kể cả `-name`, `-id`, `-output` và `-release-channel` nếu đã đặt. Mặc định, lệnh kiểm tra các đích tạo appcast trong `build.targets`. Mọi đích chỉ định bằng `-target` đều bắt buộc trừ khi hệ thống tương ứng bị loại bằng `-skip-installers` trong cùng lệnh. `skipped` liệt kê các đích đã bỏ qua. Phép kiểm tra thất bại nếu không còn đích nào. Thêm `-previous-build` để yêu cầu số bản dựng lớn hơn hoặc phiên bản mới hơn nếu không có số bản dựng.

Dùng cùng giá trị `-phased-rollout` như khi dựng để kiểm tra khoảng thời gian giữa các đợt. `-phased-rollout 0` yêu cầu phát hành ngay cho tất cả người dùng.

### Kênh phát hành và phát hành theo giai đoạn

- `-release-channel beta` chỉ cung cấp bản phát hành cho người dùng đã đăng ký bằng `updater.SetChannel(cx, "beta")`. Hãy duy trì một `feed` gộp các mục của các kênh.
- `-phased-rollout 24h` tiếp cận thêm một phần bảy người dùng mỗi ngày; kiểm tra thủ công nhận ngay. Windows không có phát hành theo giai đoạn.

### Kênh

Kênh quyết định ai cập nhật ứng dụng. `-channel` ghi đè `updates.channel`:

| Kênh | Cho | Cập nhật |
| --- | --- | --- |
| `direct` | GitHub, trang web của bạn, Homebrew và winget | Ứng dụng tự cập nhật |
| `store` | Cửa hàng ứng dụng và Flathub | Cửa hàng lo ([gói cửa hàng](stores.md)) |
| `steam` | Steam | Steam lo ([depot](stores.md#depot-steam)) |
| `none` | Bản phân phối Linux và người đóng gói lại | Không gì |

Đừng bao giờ tải bản build trực tiếp lên cửa hàng. Bản phát hành trực tiếp cũng ghi Homebrew cask và manifest winget vào `dist/releases`. Ứng dụng được cài bởi cửa hàng, Flatpak hoặc TestFlight để việc cập nhật cho chúng.

### Kiểm tra từ ứng dụng

- `updater.Check(cx)` kiểm tra ngay, như mục menu; `updater.CheckInBackground(cx)` chỉ lên tiếng khi có bản mới; `updater.CheckDaily(cx)` tối đa một lần mỗi ngày.
- `updater.Status(cx)` theo dõi trạng thái, kể cả tiến độ tải trên Linux và Android.
- `updater.SetAutomaticChecks` và `updater.SetChannel` giữ lựa chọn của người dùng.
- `updater.CapabilityOf(cx)` cho biết bản này cập nhật thế nào, không cần yêu cầu mạng.

Bản build phát triển không bao giờ cập nhật.
