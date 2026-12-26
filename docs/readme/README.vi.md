<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo: giao diện gốc trên mọi nền tảng, viết bằng Go" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a> | <a href="README.ko.md">한국어</a> | <a href="README.es.md">Español</a> | <a href="README.fr.md">Français</a> | <a href="README.de.md">Deutsch</a> | <a href="README.pt.md">Português</a> | <a href="README.ru.md">Русский</a> | <a href="README.it.md">Italiano</a> | <strong>Tiếng Việt</strong> | <a href="README.id.md">Bahasa Indonesia</a> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  Engine giao diện gốc đa nền tảng với backend Go: logic ứng dụng, đồ thị phản ứng (reactive graph) và bố cục chạy trong Go, còn mỗi nền tảng vẽ bằng giao diện gốc của riêng mình, theo thiết kế của <a href="https://nsh.dev">Native Shell (NSH)</a> dành cho các nhóm muốn có mô hình của NSH mà không phải viết Rust.
</p>

## Bắt đầu

Với [Go](https://go.dev/dl/) 1.27.5 trở lên, cùng Xcode cho iOS, tvOS và watchOS, hãy cài `nsgo` ([cách khác](../../docs/public/vi/getting-started.md#cài-nsgo)):

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # hoặc, không dùng Homebrew, trên macOS và Linux
nsgo init -module example.com/hello hello
cd hello
nsgo dev # thêm -target web, ios_simulator, tvos_simulator, watchos_simulator, android hoặc miniprogram_wechat để chạy ở nơi khác
```

Một ứng dụng là các component Go trả về element, với signal cập nhật những gì đọc nó:

```go
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.Box("gap-3 p-6",
		core.Text{Class: "text-xl font-semibold", ContentFunc: core.Format("Clicks: %d", count)},
		ui.Button{Text: "Click me", OnPress: func() { count.Set(count.Get() + 1) }},
	)
}

func main() { nsgo.Run(Root) }
```

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/desktop-en-dark.jpg">
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="Trang chào mừng của gallery trên máy tính" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="Danh sách component của gallery trên điện thoại" width="21.6%">
  </picture>
</p>

`nsgo doctor` liệt kê những target máy này build và chạy được, cùng những gì các target còn lại thiếu. Để thử những gì đang có trên `main` trước khi phát hành, hãy chạy `go get github.com/nsgo-dev/nsgo@main`.

## Điểm nổi bật

- **View gốc.** Văn bản, nhập liệu, cuộn, menu và trợ năng đều là của riêng từng nền tảng; các hiệu ứng như Liquid Glass được mô phỏng ở nơi khác.
- **Mọi nền tảng từ một máy Mac.** Go và Xcode build mọi target: không cần Android SDK, JDK, GTK hay toolchain Windows, NDK chỉ cho trình giả lập Android x86_64.
- **Cập nhật chi tiết.** Component chỉ chạy một lần và signal chỉ cập nhật những gì đọc nó, với bố cục flexbox và grid, style, animation và bản địa hóa.
- **Component và dịch vụ nền tảng.** `base` cung cấp các component không style, từ nút bấm đến `DataTable` một triệu dòng, `ui` tạo style cho chúng, còn dịch vụ nền tảng bao gồm điều hướng, thông báo, bộ chọn và cửa sổ.
- **Nhỏ gọn và nhanh.** Một ứng dụng đếm số chỉ khoảng 8 MB trên desktop và khởi động nhanh hơn NSH, MyGo và GPUI trong các benchmark của NSGo.

## Nền tảng

macOS, iOS và App Clips, tvOS, watchOS, Android, Windows, Linux và Web hiện đã chạy được; HarmonyOS, mini program WeChat, QQ, Alipay và Douyin, cùng mini game WeChat và Douyin là thử nghiệm. [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms) mô tả cách mỗi target tiếp cận hệ thống của nó, và ứng dụng còn có thể được nhúng vào các ứng dụng iOS, Android, desktop Go và web riêng.

## Kiểm thử

Kiểm thử dùng `nsgotest` để nhấn, gõ và đọc màn hình như người dùng; `nsgo test` chạy chúng ở chế độ headless hoặc, với `-target`, trên một nền tảng ([tài liệu](../../docs/public/vi/testing.md)).

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }
func TestClick(t *testing.T) {
	app := nsgotest.Start(t, Root)
	var before int
	fmt.Sscanf(app.Find("text:/^Clicks: /").Text, "Clicks: %d", &before)
	app.Press("role:button Click me")
	app.Find(fmt.Sprintf("text:Clicks: %d", before+1))
}
```

## Trạng thái

NSGo còn ở giai đoạn đầu và API chưa ổn định. [Releases](https://github.com/nsgo-dev/nsgo/releases) liệt kê những thay đổi của mỗi bản phát hành, còn [issues](https://github.com/nsgo-dev/nsgo/issues) theo dõi những gì vẫn còn thiếu.

## Tài liệu

[Tài liệu](https://nsgo.dev/vi/docs/) bao gồm component và trạng thái, bố cục, style, điều hướng, tài liệu tham khảo component, bản địa hóa, kiểm thử, nhúng, build và phát hành; [bản demo trực tuyến](https://nsgo.dev/gallery/) chạy gallery ngay trong trình duyệt. Các coding agent học NSGo từ skill của nó, `bunx skills add nsgo-dev/nsgo`, và đọc tài liệu dạng Markdown từ [llms.txt](https://nsgo.dev/llms.txt).

Để làm game, [NSGo Game](https://github.com/nsgo-dev/game) xây dựng game 2D và 3D trên NSGo bằng Go, kèm trình chỉnh sửa scene và [template dự án](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md), như `nsgo init platformer2d mygame`. Để viết ứng dụng bằng TSX, [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) viết app như NSH, với cập nhật nóng giữ nguyên trạng thái và các gói đã ký, chạy trong sandbox để một app Go chạy: `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`.

## Phát triển

```sh
go tool nsgo dev examples/gallery   # chạy gallery
go tool nsgo check                  # kiểm tra mọi package
go tool nsgo test                   # kiểm thử của mọi package
```

Chạy `go tool nsgo check` và `go tool nsgo test` trên commit bạn đẩy lên, rồi điền khối `Local CI` trong template pull request; `pr-triage.yml` biến nó thành `local-ci-pass`, `local-ci-fail` hoặc `local-ci-skipped`; [Thực hiện thay đổi](https://nsgo.dev/vi/docs/contributing/changes/) giải thích khối này cần gì. Phần thiết lập còn lại nằm trong [Đóng góp](https://nsgo.dev/vi/docs/contributing/); hãy đọc [ARCHITECTURE.md](../../ARCHITECTURE.md) và [AGENTS.md](../../AGENTS.md) trước khi sửa mã, và [CHANGELOG.md](../../CHANGELOG.md) để biết những gì đã thay đổi kể từ bản phát hành gần nhất.

## Cộng đồng

Câu hỏi, ý tưởng và những gì bạn xây dựng với NSGo đều được chào đón trong nhóm Telegram [@nsgo_dev](https://t.me/nsgo_dev); hãy báo lỗi và đề xuất thay đổi trong [issues](https://github.com/nsgo-dev/nsgo/issues). Theo dõi tác giả trên [GitHub](https://github.com/oneo-me), [blog](https://oneo.me) và [X](https://x.com/oneo666), hoặc tài trợ qua [GitHub Sponsors](https://github.com/sponsors/oneo-me).

## Nhà tài trợ

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## Giấy phép

Phát hành theo [Apache License, Version 2.0](../../LICENSE). NSGo là bản port của NSH, và [NOTICE](../../NOTICE) ghi nhận phần ghi công mà bản port này cần có. Tên và logo NSGo là nhãn hiệu của ONEO, không thuộc phạm vi giấy phép; [TRADEMARKS.md](../../TRADEMARKS.md) cho biết cách bạn được dùng chúng.

Trừ khi bạn nêu rõ khác đi, mọi đóng góp bạn chủ ý gửi để đưa vào NSGo, theo định nghĩa của giấy phép Apache-2.0, sẽ được cấp phép theo Apache-2.0, không kèm bất kỳ điều khoản hay điều kiện bổ sung nào.
