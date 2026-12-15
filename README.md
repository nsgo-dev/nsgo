<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/banner/en-dark.webp">
    <img src=".github/banner/en-light.webp" alt="NSGo: native UI on every platform, written in Go" width="100%">
  </picture>
</h1>

<p align="center">
  <strong>English</strong> | <a href="docs/readme/README.zh-CN.md">简体中文</a> | <a href="docs/readme/README.zh-TW.md">繁體中文</a> | <a href="docs/readme/README.ja.md">日本語</a> | <a href="docs/readme/README.ko.md">한국어</a> | <a href="docs/readme/README.es.md">Español</a> | <a href="docs/readme/README.fr.md">Français</a> | <a href="docs/readme/README.de.md">Deutsch</a> | <a href="docs/readme/README.pt.md">Português</a> | <a href="docs/readme/README.ru.md">Русский</a> | <a href="docs/readme/README.it.md">Italiano</a> | <a href="docs/readme/README.vi.md">Tiếng Việt</a> | <a href="docs/readme/README.id.md">Bahasa Indonesia</a> | <a href="docs/readme/README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
</p>

<p align="center">
  A cross-platform native UI engine with a Go backend: app logic, the reactive graph and layout run in Go, and each platform draws with its own native UI, following the design of <a href="https://nsh.dev">Native Shell (NSH)</a> for teams that want NSH's model without writing Rust.
</p>

## Getting started

With [Go](https://go.dev/dl/) 1.27.5 or later, and Xcode for iOS, tvOS and watchOS, install `nsgo` ([other ways](docs/public/en/getting-started.md#install-nsgo)):

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # or, without Homebrew, on macOS and Linux
nsgo init -module example.com/hello hello
cd hello
nsgo dev # -target web, ios_simulator, tvos_simulator, watchos_simulator, android or miniprogram_wechat elsewhere
```

An app is Go components that return elements, with signals updating what reads them:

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
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/screens/desktop-en-dark.jpg">
    <img src="docs/assets/screens/desktop-en-light.jpg" alt="The gallery's Stocks demo on macOS" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/screens/phone-en-dark.jpg">
    <img src="docs/assets/screens/phone-en-light.jpg" alt="The gallery's component list on a phone" width="21.6%">
  </picture>
</p>

`nsgo doctor` lists the targets this machine builds and runs, and what the others lack. To try what is on `main` before it is released, run `go get github.com/nsgo-dev/nsgo@main`.

## Highlights

- **Native views.** Text, input methods, scrolling, menus and accessibility are each platform's own, and what one platform has, such as Liquid Glass, the others imitate.
- **Every platform from one Mac.** Go builds every target, with Xcode for iOS, tvOS and watchOS and an NDK only for the x86_64 Android emulator: no Android SDK, JDK, GTK or Windows toolchain.
- **Fine-grained updates.** Components run once and signals update only what reads them, with flexbox and grid layout, CSS-like styles, Tailwind classes, themes, animations on the platform's frame clock, and YAML message catalogs with CLDR plurals, numbers, dates and right-to-left layout.
- **Components and platform services.** `base` offers unstyled components from buttons to a million-row `DataTable`, charts, flow diagrams, a code editor, a rich-text editor and a terminal, `ui` gives them NSGo's look, and platform services cover navigation, notifications, permissions, pickers, sharing, haptics, in-app purchases, widgets, Live Activities, desktop windows, panels, menus, tray icons and global shortcuts.
- **Small, fast and tested as users act.** A counter app packs to about 8 MB on the desktops and starts faster than NSH, MyGo and GPUI in NSGo's benchmarks; the `nsgo` tool creates, runs, tests and packages apps for app stores, Flathub and direct downloads, and `nsgotest` presses, types and reads what is on screen headless or on each platform with native input and screenshots.

## Platforms

macOS, iOS and App Clips, tvOS, watchOS, Android, Windows, Linux and Web run today; HarmonyOS, WeChat, QQ, Alipay and Douyin mini programs, and WeChat and Douyin mini games, are experimental. [ARCHITECTURE.md](ARCHITECTURE.md#platforms) says how each target reaches its system, and apps also embed in iOS, Android, Go desktop and web apps of their own.

## Testing

Tests use `nsgotest` to press, type and read the screen as a user does; `nsgo test` runs them headless or, with `-target`, on a platform ([docs](docs/public/en/testing.md)).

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

## Status

NSGo is early, and its API is not stable yet. [Releases](https://github.com/nsgo-dev/nsgo/releases) list what each release changed, and the [roadmap](docs/roadmap.md) what is still missing.

## Documentation

The [docs](https://nsgo.dev/docs/) cover components and state, layout, styles, navigation, a component reference, localization, testing, embedding, building and shipping; the [live demo](https://nsgo.dev/gallery/) runs the gallery in the browser. Coding agents learn NSGo from its skill, `bunx skills add nsgo-dev/nsgo`, and read the docs as Markdown from [llms.txt](https://nsgo.dev/llms.txt).

For games, [NSGo Game](https://github.com/nsgo-dev/game) builds 2D and 3D games on NSGo with a scene editor and [project templates](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md), such as `nsgo init platformer2d mygame`. For TSX, [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) writes apps as NSH does, with hot updates that keep state and signed, sandboxed packages a Go app runs: `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`.

## Development

```sh
go tool nsgo dev examples/gallery   # run the gallery
go tool nsgo check                  # vet every package
go tool nsgo test                   # every package's tests
```

Run `go tool nsgo check` and `go tool nsgo test` on the commit you push, then fill the `Local CI` block in the pull request template, which `pr-triage.yml` turns into `local-ci-pass`, `local-ci-fail` or `local-ci-skipped`; [Making a change](https://nsgo.dev/docs/contributing/changes/) explains what the block needs. [Contributing](https://nsgo.dev/docs/contributing/) has the rest of the setup; read [ARCHITECTURE.md](ARCHITECTURE.md) and [AGENTS.md](AGENTS.md) before changing code, and [CHANGELOG.md](CHANGELOG.md) for what changed since the last release.

## Community

Questions, ideas and what you build with NSGo are welcome in the Telegram group [@nsgo_dev](https://t.me/nsgo_dev); report bugs and propose changes in [issues](https://github.com/nsgo-dev/nsgo/issues). Follow the author on [GitHub](https://github.com/oneo-me), [blog](https://oneo.me) and [X](https://x.com/oneo666), or sponsor on [GitHub Sponsors](https://github.com/sponsors/oneo-me).

## License

Licensed under the [Apache License, Version 2.0](LICENSE). NSGo is a port of NSH, and [NOTICE](NOTICE) records the attribution that port owes.

Unless you explicitly state otherwise, any contribution intentionally submitted for inclusion in NSGo by you, as defined in the Apache-2.0 license, shall be licensed under Apache-2.0, without any additional terms or conditions.
