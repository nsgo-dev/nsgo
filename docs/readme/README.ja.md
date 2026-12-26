<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo：あらゆるプラットフォームのネイティブ UI を Go で" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <strong>日本語</strong> | <a href="README.ko.md">한국어</a> | <a href="README.es.md">Español</a> | <a href="README.fr.md">Français</a> | <a href="README.de.md">Deutsch</a> | <a href="README.pt.md">Português</a> | <a href="README.ru.md">Русский</a> | <a href="README.it.md">Italiano</a> | <a href="README.vi.md">Tiếng Việt</a> | <a href="README.id.md">Bahasa Indonesia</a> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  Go をバックエンドとするクロスプラットフォームのネイティブ UI エンジンです。アプリのロジック、リアクティブグラフ、レイアウトは Go で動き、各プラットフォームは独自のネイティブ UI で描画し、Rust を書かずに NSH のモデルを使いたいチームのために <a href="https://nsh.dev">Native Shell（NSH）</a> の設計に従います。
</p>

## はじめに

[Go](https://go.dev/dl/) 1.27.5 以降（iOS、tvOS、watchOS 向けには Xcode も）を用意して `nsgo` をインストールします（[ほかの方法](../../docs/public/ja/getting-started.md#nsgo-のインストール)）：

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # Homebrew を使わない場合（macOS と Linux）
nsgo init -module example.com/hello hello
cd hello
nsgo dev # ほかで実行するなら -target web, ios_simulator, tvos_simulator, watchos_simulator, android, miniprogram_wechat
```

アプリは要素を返す Go のコンポーネントでできており、シグナルがそれを読む部分を更新します：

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
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="macOS で動くギャラリーの Stocks デモ" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="スマートフォンで表示したギャラリーのコンポーネント一覧" width="21.6%">
  </picture>
</p>

`nsgo doctor` はこのマシンでビルド・実行できるターゲットと、ほかのターゲットに足りないものを一覧表示します。リリース前の `main` を試すには、`go get github.com/nsgo-dev/nsgo@main` を実行します。

## 特長

- **ネイティブビュー。** テキスト、入力、スクロール、メニュー、アクセシビリティはそれぞれのプラットフォーム本来のものを使い、Liquid Glass のような効果はほかのプラットフォームで再現します。
- **1 台の Mac ですべてのプラットフォームを。** Go と Xcode がすべてのターゲットをビルドします。Android SDK、JDK、GTK、Windows ツールチェーンは要らず、NDK は x86_64 Android エミュレータ用だけです。
- **きめ細かな更新。** コンポーネントは一度だけ実行され、シグナルはそれを読む部分だけを更新します。flexbox と grid のレイアウト、スタイル、アニメーション、ローカライズを備えます。
- **コンポーネントとプラットフォームサービス。** `base` にはボタンから 100 万行の `DataTable` までスタイルなしのコンポーネントがあり、`ui` がそれらにスタイルを与え、プラットフォームサービスがナビゲーション、通知、ピッカー、ウインドウをカバーします。
- **小さく速い。** カウンターアプリはデスクトップで約 8 MB に収まり、NSGo のベンチマークでは NSH、MyGo、GPUI より速く起動します。

## プラットフォーム

macOS、iOS と App Clips、tvOS、watchOS、Android、Windows、Linux、Web は今日動いており、HarmonyOS、WeChat、QQ、Alipay、Douyin のミニプログラム、WeChat と Douyin のミニゲームは実験的です。[ARCHITECTURE.md](../../ARCHITECTURE.md#platforms) に各ターゲットがどうシステムに到達するかを説明し、アプリは独自の iOS、Android、Go デスクトップ、Web アプリにも組み込めます。

## テスト

テストは `nsgotest` でユーザーと同じように画面を押し、入力し、読み取ります。`nsgo test` はヘッドレスで、`-target` を付ければプラットフォーム上で実行します（[ドキュメント](../../docs/public/ja/testing.md)）。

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

## 現状

NSGo は開発の初期段階にあり、API はまだ安定していません。[Releases](https://github.com/nsgo-dev/nsgo/releases) は各リリースの変更点を、[issues](https://github.com/nsgo-dev/nsgo/issues) はまだ足りないものをまとめています。

## ドキュメント

[ドキュメント](https://nsgo.dev/ja/docs/) はコンポーネントと状態、レイアウト、スタイル、ナビゲーション、コンポーネントリファレンス、ローカライズ、テスト、埋め込み、ビルドと配布を扱います。[ライブデモ](https://nsgo.dev/gallery/) はギャラリーをブラウザで動かします。コーディングエージェントはスキル `bunx skills add nsgo-dev/nsgo` で NSGo を学び、[llms.txt](https://nsgo.dev/llms.txt) からドキュメントを Markdown で読みます。

ゲームには [NSGo Game](https://github.com/nsgo-dev/game) があり、シーンエディターと[プロジェクトテンプレート](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md)を使って NSGo 上で 2D と 3D のゲームを作れます。たとえば `nsgo init platformer2d mygame` です。TSX には [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) があり、NSH と同じようにアプリを書き、状態を保つホットアップデートと、Go アプリが実行する署名済み・サンドボックス化されたパッケージを提供します：`nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`。

## 開発

```sh
go tool nsgo dev examples/gallery   # ギャラリーを実行
go tool nsgo check                  # すべてのパッケージを検査
go tool nsgo test                   # すべてのパッケージのテストを実行
```

プッシュするコミットで `go tool nsgo check` と `go tool nsgo test` を実行し、プルリクエストのテンプレートにある `Local CI` ブロックを埋めてください。`pr-triage.yml` がそれを `local-ci-pass`、`local-ci-fail`、`local-ci-skipped` に変えます。ブロックに何が必要かは[変更を加える](https://nsgo.dev/ja/docs/contributing/changes/)に説明があります。残りのセットアップは[コントリビュート](https://nsgo.dev/ja/docs/contributing/)にあります。コードを変更する前に [ARCHITECTURE.md](../../ARCHITECTURE.md) と [AGENTS.md](../../AGENTS.md) を読み、前回のリリース以降の変更は [CHANGELOG.md](../../CHANGELOG.md) で確認してください。

## コミュニティ

質問やアイデア、NSGo で作ったものは Telegram グループ [@nsgo_dev](https://t.me/nsgo_dev) で歓迎しています。バグの報告や変更の提案は [issues](https://github.com/nsgo-dev/nsgo/issues) へどうぞ。作者を [GitHub](https://github.com/oneo-me)、[ブログ](https://oneo.me)、[X](https://x.com/oneo666) でフォローするか、[GitHub Sponsors](https://github.com/sponsors/oneo-me) でスポンサーになってください。

## スポンサー

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## ライセンス

[Apache License, Version 2.0](../../LICENSE) のもとでライセンスされています。NSGo は NSH の移植であり、移植に伴う帰属表示は [NOTICE](../../NOTICE) に記載しています。NSGo の名称とロゴは ONEO の商標でありライセンスの対象外です。使い方は [TRADEMARKS.md](../../TRADEMARKS.md) を参照してください。

明示的に別段の定めをしない限り、あなたが NSGo に含めることを意図して提出したコントリビューションは、Apache-2.0 ライセンスの定義に従い、追加の条項や条件なしに Apache-2.0 のもとでライセンスされるものとします。
