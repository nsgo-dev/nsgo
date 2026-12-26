<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo: нативный интерфейс на каждой платформе, написанный на Go" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a> | <a href="README.ko.md">한국어</a> | <a href="README.es.md">Español</a> | <a href="README.fr.md">Français</a> | <a href="README.de.md">Deutsch</a> | <a href="README.pt.md">Português</a> | <strong>Русский</strong> | <a href="README.it.md">Italiano</a> | <a href="README.vi.md">Tiếng Việt</a> | <a href="README.id.md">Bahasa Indonesia</a> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  Кроссплатформенный движок нативного UI с бэкендом на Go: логика приложения, реактивный граф и раскладка работают на Go, а каждая платформа рисует своим нативным UI, следуя дизайну <a href="https://nsh.dev">Native Shell (NSH)</a> — для команд, которым нужна модель NSH без написания кода на Rust.
</p>

## Начало работы

С [Go](https://go.dev/dl/) 1.27.5 или новее, а также с Xcode для iOS, tvOS и watchOS, установите `nsgo` ([другие способы](../../docs/public/ru/getting-started.md#установить-nsgo)):

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # или без Homebrew, на macOS и Linux
nsgo init -module example.com/hello hello
cd hello
nsgo dev # -target web, ios_simulator, tvos_simulator, watchos_simulator, android или miniprogram_wechat для запуска в другом месте
```

Приложение — это Go-компоненты, возвращающие элементы, а сигналы обновляют то, что их читает:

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
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="Приветственная страница галереи на компьютере" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="Список компонентов галереи на телефоне" width="21.6%">
  </picture>
</p>

`nsgo doctor` перечисляет целевые платформы, которые эта машина собирает и запускает, и чего не хватает остальным. Чтобы попробовать то, что есть в `main`, до выхода релиза, выполните `go get github.com/nsgo-dev/nsgo@main`.

## Основное

- **Нативные представления.** Текст, ввод, прокрутка, меню и специальные возможности — собственные у каждой платформы; эффекты вроде Liquid Glass в других местах имитируются.
- **Все платформы с одного Mac.** Go и Xcode собирают любую цель: без Android SDK, JDK, GTK и инструментов сборки Windows; NDK — только для эмулятора Android на x86_64.
- **Точечные обновления.** Компоненты выполняются один раз, а сигналы обновляют только то, что их читает; есть раскладка flexbox и grid, стили, анимации и локализация.
- **Компоненты и сервисы платформы.** `base` предлагает нестилизованные компоненты — от кнопок до `DataTable` на миллион строк, `ui` придаёт им стиль, а сервисы платформы охватывают навигацию, уведомления, средства выбора и окна.
- **Компактный и быстрый.** Приложение-счётчик весит около 8 МБ на десктопах и в бенчмарках NSGo запускается быстрее, чем NSH, MyGo и GPUI.

## Платформы

macOS, iOS и App Clips, tvOS, watchOS, Android, Windows, Linux и Web работают уже сегодня; HarmonyOS, мини-программы WeChat, QQ, Alipay и Douyin, а также мини-игры WeChat и Douyin — экспериментальные. В [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms) описано, как каждый целевой вариант обращается к своей системе, а приложения также встраиваются в собственные iOS-, Android-, десктопные Go- и веб-приложения.

## Тестирование

Тесты используют `nsgotest`, чтобы нажимать, вводить и читать экран, как это делает пользователь; `nsgo test` запускает их в headless-режиме или, с `-target`, на платформе ([документация](../../docs/public/ru/testing.md)).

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

## Статус

NSGo находится на ранней стадии, и его API пока не стабилен. В [Releases](https://github.com/nsgo-dev/nsgo/releases) перечислено, что изменилось в каждом релизе, а в [issues](https://github.com/nsgo-dev/nsgo/issues) — чего ещё не хватает.

## Документация

[Документация](https://nsgo.dev/ru/docs/) охватывает компоненты и состояние, раскладку, стили, навигацию, справочник компонентов, локализацию, тестирование, встраивание, сборку и поставку; [живое демо](https://nsgo.dev/gallery/) запускает галерею в браузере. ИИ-агенты для программирования изучают NSGo по его навыку, `bunx skills add nsgo-dev/nsgo`, и читают документацию в Markdown из [llms.txt](https://nsgo.dev/llms.txt).

Для игр [NSGo Game](https://github.com/nsgo-dev/game) создаёт 2D- и 3D-игры на NSGo с редактором сцен и [шаблонами проектов](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md), например `nsgo init platformer2d mygame`. Для TSX [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) пишет приложения так, как это делает NSH, с горячими обновлениями, сохраняющими состояние, и подписанными изолированными пакетами, которые запускает Go-приложение: `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`.

## Разработка

```sh
go tool nsgo dev examples/gallery   # запустить галерею
go tool nsgo check                  # проверить каждый пакет
go tool nsgo test                   # тесты каждого пакета
```

Запустите `go tool nsgo check` и `go tool nsgo test` на коммите, который отправляете, затем заполните блок `Local CI` в шаблоне pull request — `pr-triage.yml` превратит его в `local-ci-pass`, `local-ci-fail` или `local-ci-skipped`; [Внесение изменения](https://nsgo.dev/ru/docs/contributing/changes/) объясняет, что нужно в блоке. Остальная настройка описана в разделе [«Участие в разработке»](https://nsgo.dev/ru/docs/contributing/); прочитайте [ARCHITECTURE.md](../../ARCHITECTURE.md) и [AGENTS.md](../../AGENTS.md), прежде чем менять код, а в [CHANGELOG.md](../../CHANGELOG.md) смотрите, что изменилось с последнего релиза.

## Сообщество

Вопросы, идеи и то, что вы создаёте с NSGo, приветствуются в группе Telegram [@nsgo_dev](https://t.me/nsgo_dev); об ошибках сообщайте и предлагайте изменения в [issues](https://github.com/nsgo-dev/nsgo/issues). Следите за автором в [GitHub](https://github.com/oneo-me), [блоге](https://oneo.me) и [X](https://x.com/oneo666) или поддерживайте проект через [GitHub Sponsors](https://github.com/sponsors/oneo-me).

## Спонсоры

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## Лицензия

Распространяется по [лицензии Apache версии 2.0](../../LICENSE). NSGo — порт NSH, и в [NOTICE](../../NOTICE) указано авторство, которым этот порт обязан. Название и логотип NSGo — товарные знаки ONEO, на которые лицензия не распространяется; как их использовать, описано в [TRADEMARKS.md](../../TRADEMARKS.md).

Если вы явно не укажете иное, любой вклад, намеренно отправленный вами для включения в NSGo, как определено в лицензии Apache-2.0, лицензируется по Apache-2.0 без каких-либо дополнительных условий.
