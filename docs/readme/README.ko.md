<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo: Go로 작성하는 모든 플랫폼의 네이티브 UI" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a> | <strong>한국어</strong> | <a href="README.es.md">Español</a> | <a href="README.fr.md">Français</a> | <a href="README.de.md">Deutsch</a> | <a href="README.pt.md">Português</a> | <a href="README.ru.md">Русский</a> | <a href="README.it.md">Italiano</a> | <a href="README.vi.md">Tiếng Việt</a> | <a href="README.id.md">Bahasa Indonesia</a> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  Go 백엔드를 갖춘 크로스 플랫폼 네이티브 UI 엔진입니다. 앱 로직, 반응형 그래프, 레이아웃은 Go에서 실행되고, 각 플랫폼은 자체 네이티브 UI로 그리며, Rust를 쓰지 않고 NSH의 모델을 원하는 팀을 위해 <a href="https://nsh.dev">Native Shell(NSH)</a>의 설계를 따릅니다.
</p>

## 시작하기

[Go](https://go.dev/dl/) 1.27.5 이상(iOS, tvOS, watchOS에는 Xcode도)을 준비하고 `nsgo`를 설치합니다([다른 방법](../../docs/public/ko/getting-started.md#nsgo-설치)):

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # Homebrew 없이 설치할 때(macOS와 Linux)
nsgo init -module example.com/hello hello
cd hello
nsgo dev # 다른 곳에서 실행하려면 -target web, ios_simulator, tvos_simulator, watchos_simulator, android 또는 miniprogram_wechat
```

앱은 요소를 반환하는 Go 컴포넌트로 이루어지며, 시그널이 자신을 읽는 부분을 업데이트합니다:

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
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="macOS에서 실행한 갤러리의 Stocks 데모" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="휴대폰에서 본 갤러리의 컴포넌트 목록" width="21.6%">
  </picture>
</p>

`nsgo doctor`는 이 기기에서 빌드하고 실행할 수 있는 대상과, 나머지 대상에 부족한 것을 나열합니다. 릴리스 전의 `main`을 써 보려면 `go get github.com/nsgo-dev/nsgo@main`을 실행하세요.

## 주요 특징

- **네이티브 뷰.** 텍스트, 입력, 스크롤, 메뉴, 접근성은 각 플랫폼 고유의 것을 쓰며, Liquid Glass 같은 효과는 다른 플랫폼이 따라 구현합니다.
- **Mac 한 대로 모든 플랫폼을.** Go와 Xcode가 모든 대상을 빌드합니다. Android SDK, JDK, GTK, Windows 툴체인이 필요 없고, NDK는 x86_64 Android 에뮬레이터에만 씁니다.
- **세밀한 업데이트.** 컴포넌트는 한 번만 실행되고 시그널은 자신을 읽는 부분만 업데이트하며, flexbox와 grid 레이아웃, 스타일, 애니메이션, 현지화를 지원합니다.
- **컴포넌트와 플랫폼 서비스.** `base`는 버튼부터 백만 행짜리 `DataTable`까지 스타일 없는 컴포넌트를 제공하고, `ui`는 여기에 디자인을 입히며, 플랫폼 서비스는 내비게이션, 알림, 선택기, 창을 다룹니다.
- **작고 빠름.** 카운터 앱은 데스크톱에서 약 8 MB로 패키징되며, NSGo의 벤치마크에서 NSH, MyGo, GPUI보다 빠르게 시작합니다.

## 플랫폼

macOS, iOS 및 App Clips, tvOS, watchOS, Android, Windows, Linux, 웹은 오늘날 실행되며, HarmonyOS, WeChat, QQ, Alipay, Douyin 미니 프로그램, WeChat 및 Douyin 미니 게임은 실험적입니다. [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms)는 각 대상이 시스템에 어떻게 연결되는지 설명하며, 앱은 자체 iOS, Android, Go 데스크톱, 웹 앱에 임베드할 수도 있습니다.

## 테스트

테스트는 `nsgotest`로 사용자처럼 화면을 누르고, 입력하고, 읽습니다. `nsgo test`는 이를 헤드리스로 실행하거나 `-target`을 주면 플랫폼에서 실행합니다([문서](../../docs/public/ko/testing.md)).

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

## 현황

NSGo는 초기 단계이며 API는 아직 안정적이지 않습니다. [Releases](https://github.com/nsgo-dev/nsgo/releases)는 각 릴리스의 변경 사항을, [issues](https://github.com/nsgo-dev/nsgo/issues)는 아직 부족한 부분을 추적합니다.

## 문서

[문서](https://nsgo.dev/ko/docs/)는 컴포넌트와 상태, 레이아웃, 스타일, 내비게이션, 컴포넌트 레퍼런스, 현지화, 테스트, 임베딩, 빌드와 배포를 다룹니다. [라이브 데모](https://nsgo.dev/gallery/)는 브라우저에서 갤러리를 실행합니다. 코딩 에이전트는 스킬 `bunx skills add nsgo-dev/nsgo`로 NSGo를 익히고, [llms.txt](https://nsgo.dev/llms.txt)에서 문서를 Markdown으로 읽습니다.

게임에는 [NSGo Game](https://github.com/nsgo-dev/game)이 씬 에디터와 [프로젝트 템플릿](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md)으로 NSGo 위에서 2D와 3D 게임을 만듭니다. 예: `nsgo init platformer2d mygame`. TSX에는 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)가 있어 NSH처럼 앱을 작성하고, 상태를 유지하는 핫 업데이트와 Go 앱이 실행하는 서명된 샌드박스 패키지를 제공합니다: `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`.

## 개발

```sh
go tool nsgo dev examples/gallery   # 갤러리 실행
go tool nsgo check                  # 모든 패키지 검사
go tool nsgo test                   # 모든 패키지의 테스트 실행
```

푸시하는 커밋에서 `go tool nsgo check`와 `go tool nsgo test`를 실행한 다음, 풀 리퀘스트 템플릿의 `Local CI` 블록을 채우세요. `pr-triage.yml`이 이를 `local-ci-pass`, `local-ci-fail`, `local-ci-skipped`로 바꿉니다. 블록에 무엇이 필요한지는 [변경하기](https://nsgo.dev/ko/docs/contributing/changes/)에 설명되어 있습니다. 나머지 설정은 [기여하기](https://nsgo.dev/ko/docs/contributing/)에 있습니다. 코드를 변경하기 전에 [ARCHITECTURE.md](../../ARCHITECTURE.md)와 [AGENTS.md](../../AGENTS.md)를 읽고, 지난 릴리스 이후의 변경 사항은 [CHANGELOG.md](../../CHANGELOG.md)에서 확인하세요.

## 커뮤니티

질문, 아이디어, NSGo로 만든 결과물은 Telegram 그룹 [@nsgo_dev](https://t.me/nsgo_dev)에서 언제든 환영합니다. 버그 신고와 변경 제안은 [issues](https://github.com/nsgo-dev/nsgo/issues)에 남겨 주세요. 작성자를 [GitHub](https://github.com/oneo-me), [블로그](https://oneo.me), [X](https://x.com/oneo666)에서 팔로우하거나 [GitHub Sponsors](https://github.com/sponsors/oneo-me)에서 후원하세요.

## 후원

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## 라이선스

[Apache License, Version 2.0](../../LICENSE)에 따라 라이선스가 부여됩니다. NSGo는 NSH의 포트이며, [NOTICE](../../NOTICE)에 이 포트에 따른 저작자 표시가 기록되어 있습니다. NSGo 이름과 로고는 라이선스가 다루지 않는 ONEO의 상표이며, 사용 방법은 [TRADEMARKS.md](../../TRADEMARKS.md)에 있습니다.

명시적으로 달리 밝히지 않는 한, Apache-2.0 라이선스에 정의된 대로 귀하가 NSGo에 포함되도록 의도적으로 제출한 모든 기여는 추가 조건 없이 Apache-2.0에 따라 라이선스가 부여됩니다.
