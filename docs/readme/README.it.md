<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo: interfaccia nativa su ogni piattaforma, scritta in Go" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a> | <a href="README.ko.md">한국어</a> | <a href="README.es.md">Español</a> | <a href="README.fr.md">Français</a> | <a href="README.de.md">Deutsch</a> | <a href="README.pt.md">Português</a> | <a href="README.ru.md">Русский</a> | <strong>Italiano</strong> | <a href="README.vi.md">Tiếng Việt</a> | <a href="README.id.md">Bahasa Indonesia</a> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  Un motore UI nativo multipiattaforma con backend in Go: la logica dell'app, il grafo reattivo e il layout girano in Go, e ogni piattaforma disegna con la propria UI nativa, seguendo il design di <a href="https://nsh.dev">Native Shell (NSH)</a> per i team che vogliono il modello di NSH senza scrivere Rust.
</p>

## Per iniziare

Con [Go](https://go.dev/dl/) 1.27.5 o successivo, e Xcode per iOS, tvOS e watchOS, installa `nsgo` ([altri modi](../../docs/public/it/getting-started.md#installare-nsgo)):

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # oppure, senza Homebrew, su macOS e Linux
nsgo init -module example.com/hello hello
cd hello
nsgo dev # -target web, ios_simulator, tvos_simulator, watchos_simulator, android o miniprogram_wechat per eseguirla altrove
```

Un'app è fatta di componenti Go che restituiscono elementi, con signal che aggiornano ciò che li legge:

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
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="La pagina di benvenuto della gallery su desktop" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="L'elenco dei componenti della gallery su un telefono" width="21.6%">
  </picture>
</p>

`nsgo doctor` elenca i target che questa macchina compila ed esegue, e cosa manca agli altri. Per provare ciò che è su `main` prima del rilascio, esegui `go get github.com/nsgo-dev/nsgo@main`.

## Punti di forza

- **Viste native.** Testo, input, scorrimento, menu e accessibilità sono propri di ciascuna piattaforma; effetti come Liquid Glass vengono imitati altrove.
- **Ogni piattaforma da un solo Mac.** Go e Xcode compilano ogni target: niente Android SDK, JDK, GTK né toolchain Windows, un NDK solo per l'emulatore Android x86_64.
- **Aggiornamenti granulari.** I componenti girano una volta sola e i signal aggiornano solo ciò che li legge, con layout flexbox e grid, stili, animazioni e localizzazione.
- **Componenti e servizi di piattaforma.** `base` offre componenti senza stile, dai pulsanti a una `DataTable` da un milione di righe, `ui` dà loro l'aspetto, e i servizi di piattaforma coprono navigazione, notifiche, selettori e finestre.
- **Leggero e veloce.** Un'app contatore occupa circa 8 MB sui desktop e si avvia più velocemente di NSH, MyGo e GPUI nei benchmark di NSGo.

## Piattaforme

macOS, iOS e App Clips, tvOS, watchOS, Android, Windows, Linux e Web funzionano oggi; HarmonyOS, mini-programmi WeChat, QQ, Alipay e Douyin, e mini-giochi WeChat e Douyin sono sperimentali. [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms) spiega come ogni target raggiunge il proprio sistema, e le app si incorporano anche in app iOS, Android, desktop Go e web proprie.

## Test

I test usano `nsgotest` per premere, digitare e leggere lo schermo come farebbe un utente; `nsgo test` li esegue headless o, con `-target`, su una piattaforma ([documentazione](../../docs/public/it/testing.md)).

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

## Stato

NSGo è agli inizi e la sua API non è ancora stabile. Le [release](https://github.com/nsgo-dev/nsgo/releases) elencano cosa è cambiato in ciascuna versione, e le [issue](https://github.com/nsgo-dev/nsgo/issues) tracciano cosa manca ancora.

## Documentazione

La [documentazione](https://nsgo.dev/it/docs/) tratta componenti e stato, layout, stili, navigazione, un riferimento dei componenti, localizzazione, test, incorporamento, compilazione e distribuzione; la [demo dal vivo](https://nsgo.dev/gallery/) esegue la gallery nel browser. Gli agenti di programmazione imparano NSGo dalla sua skill, `bunx skills add nsgo-dev/nsgo`, e leggono la documentazione in Markdown da [llms.txt](https://nsgo.dev/llms.txt).

Per i giochi, [NSGo Game](https://github.com/nsgo-dev/game) crea giochi 2D e 3D su NSGo con un editor di scene e [modelli di progetto](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md), come `nsgo init platformer2d mygame`. Per TSX, [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) scrive app come fa NSH, con aggiornamenti a caldo che mantengono lo stato e pacchetti firmati e in sandbox eseguiti da un'app Go: `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`.

## Sviluppo

```sh
go tool nsgo dev examples/gallery   # esegue la gallery
go tool nsgo check                  # controlla ogni pacchetto
go tool nsgo test                   # i test di ogni pacchetto
```

Esegui `go tool nsgo check` e `go tool nsgo test` sul commit che pubblichi, poi compila il blocco `Local CI` nel modello di pull request, che `pr-triage.yml` trasforma in `local-ci-pass`, `local-ci-fail` o `local-ci-skipped`; [Fare una modifica](https://nsgo.dev/it/docs/contributing/changes/) spiega cosa serve al blocco. [Come contribuire](https://nsgo.dev/it/docs/contributing/) descrive il resto della configurazione; leggi [ARCHITECTURE.md](../../ARCHITECTURE.md) e [AGENTS.md](../../AGENTS.md) prima di modificare il codice, e [CHANGELOG.md](../../CHANGELOG.md) per cosa è cambiato dall'ultima release.

## Community

Domande, idee e ciò che costruisci con NSGo sono benvenuti nel gruppo Telegram [@nsgo_dev](https://t.me/nsgo_dev); segnala bug e proponi modifiche nelle [issue](https://github.com/nsgo-dev/nsgo/issues). Segui l'autore su [GitHub](https://github.com/oneo-me), sul [blog](https://oneo.me) e su [X](https://x.com/oneo666), o sostienilo su [GitHub Sponsors](https://github.com/sponsors/oneo-me).

## Sponsor

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## Licenza

Distribuito sotto la [Apache License, Version 2.0](../../LICENSE). NSGo è un port di NSH, e [NOTICE](../../NOTICE) riporta l'attribuzione dovuta per questo port. Il nome e il logo di NSGo sono marchi di ONEO non coperti dalla licenza; [TRADEMARKS.md](../../TRADEMARKS.md) spiega come usarli.

Salvo tua esplicita indicazione contraria, qualsiasi contributo che invii intenzionalmente per l'inclusione in NSGo, come definito nella licenza Apache-2.0, sarà concesso in licenza Apache-2.0, senza termini o condizioni aggiuntivi.
