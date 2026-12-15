<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/zh-dark.webp">
    <img src="../../.github/banner/zh-light.webp" alt="NSGo：每个平台的原生 UI，用 Go 编写" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <strong>简体中文</strong> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a> | <a href="README.ko.md">한국어</a> | <a href="README.es.md">Español</a> | <a href="README.fr.md">Français</a> | <a href="README.de.md">Deutsch</a> | <a href="README.pt.md">Português</a> | <a href="README.ru.md">Русский</a> | <a href="README.it.md">Italiano</a> | <a href="README.vi.md">Tiếng Việt</a> | <a href="README.id.md">Bahasa Indonesia</a> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="版本" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go 文档" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="许可证" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
</p>

<p align="center">
  以 Go 为后端的跨平台原生 UI 引擎：应用逻辑、响应式图和布局运行在 Go 中，各平台用原生 UI 绘制；它参考 <a href="https://nsh.dev">Native Shell（NSH）</a>的设计，让团队不写 Rust 也能使用 NSH 的模型。
</p>

## 快速开始

安装 [Go](https://go.dev/dl/) 1.27.5 或更新版本（构建 iOS、tvOS 和 watchOS 还需 Xcode）和 `nsgo`（[其他安装方式](../../docs/public/zh/getting-started.md#安装-nsgo)）：

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # 不用 Homebrew 时（macOS 和 Linux）
nsgo init -module example.com/hello hello
cd hello
nsgo dev # 加 -target web、ios_simulator、tvos_simulator、watchos_simulator、android 或 miniprogram_wechat 在别处运行
```

应用由返回元素的 Go 组件构成，signal 变化时只更新读取它的部分：

```go
package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Class: "gap-3 p-6", Children: []core.Node{
		ui.Textf(func() string { return fmt.Sprintf("Clicks: %d", count.Get()) }, 20, ui.Semibold, ui.ColorsOf(cx).Text),
		ui.Button{Text: "Click me", OnPress: func() { count.Set(count.Get() + 1) }},
	}}
}

func main() { nsgo.Run(Root) }
```

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/desktop-zh-dark.jpg">
    <img src="../../docs/assets/screens/desktop-zh-light.jpg" alt="macOS 上 gallery 的 Stocks 示例" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-zh-dark.jpg">
    <img src="../../docs/assets/screens/phone-zh-light.jpg" alt="手机上 gallery 的组件列表" width="21.6%">
  </picture>
</p>

`nsgo doctor` 列出本机能构建、运行哪些目标，以及其余目标缺什么。想在发布前试用 `main` 上的最新代码，运行 `go get github.com/nsgo-dev/nsgo@main`。

## 亮点

- **原生视图。** 文字、输入法、滚动、菜单和无障碍都使用各平台自己的实现；某个平台独有的效果（例如 Liquid Glass），其他平台会模仿。
- **一台 Mac 构建所有平台。** Go 构建所有目标，iOS、tvOS 和 watchOS 另需 Xcode，只有 x86_64 Android 模拟器需要 NDK：不需要 Android SDK、JDK、GTK 或 Windows 工具链。
- **细粒度更新。** 组件只运行一次，signal 只更新读取它的部分；支持 flexbox 与 grid 布局、类 CSS 样式、Tailwind 类名、主题、跟随平台帧时钟的动画，以及支持 CLDR 复数规则、数字、日期格式和从右到左布局的 YAML 消息目录。
- **组件与平台服务。** `base` 提供无样式组件，从按钮到百万行的 `DataTable`、图表、流程图、代码编辑器、富文本编辑器和终端，`ui` 为它们加上 NSGo 的外观；平台服务覆盖导航、通知、权限、选择器、分享、触感反馈、应用内购买、小组件、实时活动，以及桌面的窗口、面板、菜单、托盘图标和全局快捷键。
- **小而快，像用户一样测试。** 一个计数器应用在桌面上打包后约 8 MB，在 NSGo 的基准测试中启动比 NSH、MyGo 和 GPUI 更快；`nsgo` 工具创建、运行、测试应用并打包发布到应用商店、Flathub 或带自动更新的直接下载，`nsgotest` 点按、输入并读取屏幕上的内容，可无界面运行，也可在各平台上以原生输入运行并截图。

## 平台

macOS、iOS 及轻 App（App Clip）、tvOS、watchOS、Android、Windows、Linux 和 Web 现已可用；鸿蒙、微信、QQ、支付宝和抖音小程序，以及微信和抖音小游戏为试验性。各目标如何对接系统见 [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms)，应用也可嵌入独立的 iOS、Android、Go 桌面和 Web 应用。

## 测试

测试用 `nsgotest` 像用户一样点按、输入并读取屏幕上的内容；`nsgo test` 可无界面运行它们，加 `-target` 则在指定平台上运行（[文档](../../docs/public/zh/testing.md)）。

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

## 状态

NSGo 处于早期阶段，API 尚未稳定。每个版本的变更见 [Releases](https://github.com/nsgo-dev/nsgo/releases)，仍缺少的部分见[路线图](../../docs/roadmap.md)。

## 文档

[文档](https://nsgo.dev/zh/docs/)介绍组件与状态、布局、样式、导航、组件参考、本地化、测试、嵌入以及构建与发布；[在线体验](https://nsgo.dev/gallery/)可在浏览器中运行 gallery。编程智能体可以通过 NSGo 的技能学习它（`bunx skills add nsgo-dev/nsgo`），并从 [llms.txt](https://nsgo.dev/llms.txt) 以 Markdown 阅读文档。

做游戏可以用 [NSGo Game](https://github.com/nsgo-dev/game)，它在 NSGo 上用 Go 开发 2D 和 3D 游戏，带场景编辑器和[项目模板](https://github.com/nsgo-dev/game/blob/main/docs/zh/templates.md)，例如 `nsgo init platformer2d mygame`。用 TSX 写应用可以用 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)，像 NSH 一样写，热更新保留状态，并打包成由 Go 应用运行的、签名且沙盒化的包：`nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`。

## 开发

```sh
go tool nsgo dev examples/gallery   # 运行 gallery
go tool nsgo check                  # 检查所有包
go tool nsgo test                   # 运行所有包的测试
```

在推送的提交上运行 `go tool nsgo check` 和 `go tool nsgo test`，然后填写 pull request 模板里的 `Local CI` 块；`pr-triage.yml` 会据此打上 `local-ci-pass`、`local-ci-fail` 或 `local-ci-skipped`，[提交改动](https://nsgo.dev/zh/docs/contributing/changes/)说明了块里需要写什么。其余的开发环境配置见[参与开发](https://nsgo.dev/zh/docs/contributing/)；修改代码前请先阅读 [ARCHITECTURE.md](../../ARCHITECTURE.md) 和 [AGENTS.md](../../AGENTS.md)，上次发布以来的变更见 [CHANGELOG.md](../../CHANGELOG.md)。

## 社区

欢迎到 Telegram 群组 [@nsgo_dev](https://t.me/nsgo_dev) 提问、交流想法，或分享你用 NSGo 做的东西；Bug 和改动建议请提到 [issues](https://github.com/nsgo-dev/nsgo/issues)。在 [GitHub](https://github.com/oneo-me)、[博客](https://oneo.me)和 [X](https://x.com/oneo666) 关注作者，或在 [GitHub 赞助](https://github.com/sponsors/oneo-me)支持开发。

## 许可证

本项目以 [Apache License 2.0](../../LICENSE) 授权。NSGo 是 NSH 的移植，[NOTICE](../../NOTICE) 记录了移植所需的署名。

除非你明确声明，否则你提交给 NSGo 的任何贡献，按 Apache-2.0 许可证的定义，均以 Apache-2.0 授权，不附加任何额外条款或条件。
