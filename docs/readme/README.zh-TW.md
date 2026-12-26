<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo：每個平台的原生 UI，以 Go 撰寫" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <strong>繁體中文</strong> | <a href="README.ja.md">日本語</a> | <a href="README.ko.md">한국어</a> | <a href="README.es.md">Español</a> | <a href="README.fr.md">Français</a> | <a href="README.de.md">Deutsch</a> | <a href="README.pt.md">Português</a> | <a href="README.ru.md">Русский</a> | <a href="README.it.md">Italiano</a> | <a href="README.vi.md">Tiếng Việt</a> | <a href="README.id.md">Bahasa Indonesia</a> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  以 Go 為後端的跨平台原生 UI 引擎：應用程式邏輯、響應式圖與版面配置在 Go 中執行，各平台以自己的原生 UI 繪製；它沿用 <a href="https://nsh.dev">Native Shell（NSH）</a> 的設計，適合想要 NSH 的模型、但不想寫 Rust 的團隊。
</p>

## 快速開始

安裝 [Go](https://go.dev/dl/) 1.27.5 或更新版本（建置 iOS、tvOS 與 watchOS 還需要 Xcode）和 `nsgo`（[其他安裝方式](../../docs/public/zh-tw/getting-started.md#安裝-nsgo)）：

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # 不用 Homebrew 時（macOS 與 Linux）
nsgo init -module example.com/hello hello
cd hello
nsgo dev # 加上 -target web、ios_simulator、tvos_simulator、watchos_simulator、android 或 miniprogram_wechat 在其他平台執行
```

應用程式由回傳元素的 Go 元件組成，訊號變化時只更新讀取它的部分：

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
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="macOS 上 gallery 的 Stocks 範例" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="手機上 gallery 的元件清單" width="21.6%">
  </picture>
</p>

`nsgo doctor` 列出本機能建置、執行哪些目標，以及其餘目標缺少什麼。想在發布前試用 `main` 上的最新程式碼，請執行 `go get github.com/nsgo-dev/nsgo@main`。

## 特色

- **原生視圖。** 文字、輸入、捲動、選單與無障礙功能都採用各平台自己的實作；Liquid Glass 等系統效果在其他平台會模仿。
- **一台 Mac 建置所有平台。** Go 與 Xcode 建置所有目標：不需要 Android SDK、JDK、GTK 或 Windows 工具鏈，僅 x86_64 Android 模擬器需要 NDK。
- **細粒度更新。** 元件只執行一次，訊號只更新讀取它的部分，並支援 flexbox 與 grid 版面配置、樣式、動畫和在地化。
- **元件與平台服務。** `base` 提供從按鈕到百萬列 `DataTable` 的無樣式元件，`ui` 為它們加上外觀，平台服務涵蓋導覽、通知、選擇器與視窗。
- **小而快。** 一個計數器應用程式在桌面上打包後約 8 MB，在 NSGo 的效能測試中啟動比 NSH、MyGo 和 GPUI 更快。

## 平台

macOS、iOS 及輕 App（App Clip）、tvOS、watchOS、Android、Windows、Linux 和 Web 現已可用；鴻蒙、微信、QQ、支付寶和抖音小程式，以及微信和抖音小遊戲為實驗性。各目標如何對接系統見 [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms)，應用程式也可嵌入自己的 iOS、Android、Go 桌面和 Web 應用程式。

## 測試

測試用 `nsgotest` 像使用者一樣點按、輸入並讀取螢幕上的內容；`nsgo test` 可無介面執行它們，加上 `-target` 則在指定平台上執行（[文件](../../docs/public/zh-tw/testing.md)）。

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

## 狀態

NSGo 仍處於早期階段，API 尚未穩定。每個版本的變更見 [Releases](https://github.com/nsgo-dev/nsgo/releases)，仍缺少的部分見 [issues](https://github.com/nsgo-dev/nsgo/issues)。

## 文件

[文件](https://nsgo.dev/zh-tw/docs/)介紹元件與狀態、版面配置、樣式、導覽、元件參考、在地化、測試、嵌入以及建置與發布；[線上體驗](https://nsgo.dev/gallery/)可在瀏覽器中執行 gallery。程式設計智慧體透過 NSGo 的技能（`bunx skills add nsgo-dev/nsgo`）學習它，並從 [llms.txt](https://nsgo.dev/llms.txt) 以 Markdown 閱讀文件。

做遊戲可以用 [NSGo Game](https://github.com/nsgo-dev/game)，它在 NSGo 上用 Go 開發 2D 和 3D 遊戲，附場景編輯器和[專案範本](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md)，例如 `nsgo init platformer2d mygame`。用 TSX 寫應用程式可以用 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)，像 NSH 一樣寫，熱更新會保留狀態，並打包成由 Go 應用程式執行、經過簽署且沙盒化的套件：`nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`。

## 開發

```sh
go tool nsgo dev examples/gallery   # 執行 gallery
go tool nsgo check                  # 檢查所有套件
go tool nsgo test                   # 執行所有套件的測試
```

在推送的提交上執行 `go tool nsgo check` 和 `go tool nsgo test`，然後填寫 pull request 範本裡的 `Local CI` 區塊；`pr-triage.yml` 會把它變成 `local-ci-pass`、`local-ci-fail` 或 `local-ci-skipped`，[提交變更](https://nsgo.dev/zh-tw/docs/contributing/changes/)說明區塊裡需要寫什麼。其餘的開發環境設定見[參與貢獻](https://nsgo.dev/zh-tw/docs/contributing/)；修改程式碼前請先閱讀 [ARCHITECTURE.md](../../ARCHITECTURE.md) 和 [AGENTS.md](../../AGENTS.md)，上次發布以來的變更見 [CHANGELOG.md](../../CHANGELOG.md)。

## 社群

歡迎到 Telegram 群組 [@nsgo_dev](https://t.me/nsgo_dev) 提問、交流想法，或分享你用 NSGo 打造的作品；Bug 與修改建議請提交到 [issues](https://github.com/nsgo-dev/nsgo/issues)。在 [GitHub](https://github.com/oneo-me)、[部落格](https://oneo.me)和 [X](https://x.com/oneo666) 關注作者，或在 [GitHub 贊助](https://github.com/sponsors/oneo-me)支持開發。

## 贊助

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## 授權

本專案採用 [Apache License 2.0](../../LICENSE) 授權。NSGo 是 NSH 的移植版本，[NOTICE](../../NOTICE) 記載了移植所需的署名。NSGo 名稱與標誌是 ONEO 的商標，不在授權範圍內，使用方式請見 [TRADEMARKS.md](../../TRADEMARKS.md)。

除非你另有明確聲明，否則你有意提交以納入 NSGo 的任何貢獻，依 Apache-2.0 授權條款的定義，皆以 Apache-2.0 授權，不附加任何額外條款或條件。
