<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo: native Oberflächen auf jeder Plattform, geschrieben in Go" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a> | <a href="README.ko.md">한국어</a> | <a href="README.es.md">Español</a> | <a href="README.fr.md">Français</a> | <strong>Deutsch</strong> | <a href="README.pt.md">Português</a> | <a href="README.ru.md">Русский</a> | <a href="README.it.md">Italiano</a> | <a href="README.vi.md">Tiếng Việt</a> | <a href="README.id.md">Bahasa Indonesia</a> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  Eine plattformübergreifende native UI-Engine mit Go-Backend: App-Logik, reaktiver Graph und Layout laufen in Go, und jede Plattform zeichnet mit ihrer eigenen nativen UI, dem Design von <a href="https://nsh.dev">Native Shell (NSH)</a> folgend – für Teams, die das Modell von NSH wollen, ohne Rust zu schreiben.
</p>

## Erste Schritte

Mit [Go](https://go.dev/dl/) 1.27.5 oder neuer, und Xcode für iOS, tvOS und watchOS, installieren Sie `nsgo` ([andere Wege](../../docs/public/de/getting-started.md#nsgo-installieren)):

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # oder ohne Homebrew, auf macOS und Linux
nsgo init -module example.com/hello hello
cd hello
nsgo dev # -target web, ios_simulator, tvos_simulator, watchos_simulator, android oder miniprogram_wechat, um sie anderswo auszuführen
```

Eine App besteht aus Go-Komponenten, die Elemente zurückgeben, wobei Signale aktualisieren, was sie liest:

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
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="Die Willkommensseite der Galerie auf dem Desktop" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="Die Komponentenliste der Galerie auf einem Smartphone" width="21.6%">
  </picture>
</p>

`nsgo doctor` listet die Zielplattformen auf, die dieser Rechner baut und ausführt, und was den anderen fehlt. Um den Stand von `main` vor einem Release auszuprobieren, führen Sie `go get github.com/nsgo-dev/nsgo@main` aus.

## Highlights

- **Native Views.** Text, Eingabe, Scrollen, Menüs und Barrierefreiheit stammen von der jeweiligen Plattform; Effekte wie Liquid Glass werden anderswo nachgeahmt.
- **Jede Plattform von einem Mac aus.** Go und Xcode bauen jede Zielplattform: kein Android SDK, kein JDK, kein GTK und keine Windows-Toolchain, ein NDK nur für den x86_64-Android-Emulator.
- **Feingranulare Updates.** Komponenten laufen einmal und Signale aktualisieren nur, was sie liest – mit Flexbox- und Grid-Layout, Styles, Animationen und Lokalisierung.
- **Komponenten und Plattformdienste.** `base` bietet ungestylte Komponenten von Buttons bis zu einer `DataTable` mit einer Million Zeilen, `ui` gibt ihnen ihren Look, und Plattformdienste decken Navigation, Benachrichtigungen, Auswahldialoge und Fenster ab.
- **Klein und schnell.** Eine Zähler-App ist auf den Desktops etwa 8 MB groß und startet in den Benchmarks von NSGo schneller als NSH, MyGo und GPUI.

## Plattformen

macOS, iOS und App Clips, tvOS, watchOS, Android, Windows, Linux und Web laufen heute; HarmonyOS, Mini-Programme für WeChat, QQ, Alipay und Douyin sowie Mini-Spiele für WeChat und Douyin sind experimentell. [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms) beschreibt, wie jede Zielplattform ihr System erreicht, und Apps lassen sich auch in eigene iOS-, Android-, Go-Desktop- und Web-Apps einbetten.

## Testen

Tests bedienen die App mit `nsgotest` wie ein Nutzer, mit Drücken, Eingeben und Lesen des Bildschirms; `nsgo test` führt sie headless oder, mit `-target`, auf einer Plattform aus ([Dokumentation](../../docs/public/de/testing.md)).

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

NSGo ist noch früh in der Entwicklung, und seine API ist noch nicht stabil. Die [Releases](https://github.com/nsgo-dev/nsgo/releases) listen auf, was sich mit jedem Release geändert hat, und die [Issues](https://github.com/nsgo-dev/nsgo/issues) verfolgen, was noch fehlt.

## Dokumentation

Die [Dokumentation](https://nsgo.dev/de/docs/) behandelt Komponenten und Zustand, Layout, Styles, Navigation, eine Komponentenreferenz, Lokalisierung, Tests, Einbettung, Bauen und Ausliefern; die [Live-Demo](https://nsgo.dev/gallery/) führt die Galerie im Browser aus. Coding-Agents lernen NSGo über ihren Skill, `bunx skills add nsgo-dev/nsgo`, und lesen die Dokumentation als Markdown über [llms.txt](https://nsgo.dev/llms.txt).

Für Spiele erstellt [NSGo Game](https://github.com/nsgo-dev/game) 2D- und 3D-Spiele auf NSGo mit Szeneneditor und [Projektvorlagen](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md), etwa `nsgo init platformer2d mygame`. Für TSX schreibt [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) Apps so, wie NSH es tut, mit Hot Updates, die den Zustand erhalten, und signierten, gesandboxten Paketen, die eine Go-App ausführt: `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`.

## Entwicklung

```sh
go tool nsgo dev examples/gallery   # die Galerie ausführen
go tool nsgo check                  # jedes Paket prüfen
go tool nsgo test                   # die Tests jedes Pakets
```

Führen Sie `go tool nsgo check` und `go tool nsgo test` auf dem Commit aus, den Sie pushen, und füllen Sie danach den Block `Local CI` in der Pull-Request-Vorlage aus, den `pr-triage.yml` in `local-ci-pass`, `local-ci-fail` oder `local-ci-skipped` umwandelt; [Eine Änderung machen](https://nsgo.dev/de/docs/contributing/changes/) erklärt, was der Block braucht. [Mitwirken](https://nsgo.dev/de/docs/contributing/) beschreibt die restliche Einrichtung; lesen Sie [ARCHITECTURE.md](../../ARCHITECTURE.md) und [AGENTS.md](../../AGENTS.md), bevor Sie Code ändern, und [CHANGELOG.md](../../CHANGELOG.md) für die Änderungen seit dem letzten Release.

## Community

Fragen, Ideen und alles, was Sie mit NSGo bauen, sind in der Telegram-Gruppe [@nsgo_dev](https://t.me/nsgo_dev) willkommen; melden Sie Fehler und schlagen Sie Änderungen in den [Issues](https://github.com/nsgo-dev/nsgo/issues) vor. Folgen Sie dem Autor auf [GitHub](https://github.com/oneo-me), im [Blog](https://oneo.me) und auf [X](https://x.com/oneo666), oder unterstützen Sie über [GitHub Sponsors](https://github.com/sponsors/oneo-me).

## Sponsoren

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## Lizenz

Lizenziert unter der [Apache License, Version 2.0](../../LICENSE). NSGo ist eine Portierung von NSH, und [NOTICE](../../NOTICE) hält die Namensnennung fest, die diese Portierung schuldet. Name und Logo von NSGo sind Marken von ONEO, die die Lizenz nicht abdeckt; [TRADEMARKS.md](../../TRADEMARKS.md) beschreibt, wie Sie sie verwenden dürfen.

Sofern Sie nicht ausdrücklich etwas anderes angeben, wird jeder Beitrag, den Sie absichtlich zur Aufnahme in NSGo einreichen, wie in der Apache-2.0-Lizenz definiert, unter Apache-2.0 lizenziert, ohne zusätzliche Bedingungen.
