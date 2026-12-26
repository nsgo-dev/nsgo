<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo: UI nativa em toda plataforma, escrita em Go" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a> | <a href="README.ko.md">한국어</a> | <a href="README.es.md">Español</a> | <a href="README.fr.md">Français</a> | <a href="README.de.md">Deutsch</a> | <strong>Português</strong> | <a href="README.ru.md">Русский</a> | <a href="README.it.md">Italiano</a> | <a href="README.vi.md">Tiếng Việt</a> | <a href="README.id.md">Bahasa Indonesia</a> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  Um motor de UI nativa multiplataforma com backend em Go: a lógica do app, o grafo reativo e o layout rodam em Go, e cada plataforma desenha com sua própria UI nativa, seguindo o design do <a href="https://nsh.dev">Native Shell (NSH)</a> para equipes que querem o modelo do NSH sem escrever Rust.
</p>

## Primeiros passos

Com o [Go](https://go.dev/dl/) 1.27.5 ou superior, e o Xcode para iOS, tvOS e watchOS, instale o `nsgo` ([outras formas](../../docs/public/pt/getting-started.md#instalar-o-nsgo)):

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # ou, sem Homebrew, no macOS e no Linux
nsgo init -module example.com/hello hello
cd hello
nsgo dev # -target web, ios_simulator, tvos_simulator, watchos_simulator, android ou miniprogram_wechat para rodar em outro lugar
```

Um app é feito de componentes Go que retornam elementos, com signals atualizando o que os lê:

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
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="A página de boas-vindas da galeria no desktop" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="A lista de componentes da galeria em um celular" width="21.6%">
  </picture>
</p>

`nsgo doctor` lista os alvos que esta máquina compila e roda, e o que falta para os outros. Para experimentar o que está na `main` antes do lançamento, rode `go get github.com/nsgo-dev/nsgo@main`.

## Destaques

- **Views nativas.** Texto, entrada, rolagem, menus e acessibilidade são de cada plataforma; efeitos como o Liquid Glass são imitados nas outras.
- **Todas as plataformas a partir de um Mac.** Go e Xcode compilam todos os alvos: sem Android SDK, JDK, GTK ou toolchain do Windows, e um NDK apenas para o emulador Android x86_64.
- **Atualizações granulares.** Os componentes rodam uma vez e os signals atualizam só o que os lê, com layout flexbox e grid, estilos, animações e localização.
- **Componentes e serviços da plataforma.** `base` oferece componentes sem estilo, de botões a uma `DataTable` de um milhão de linhas, `ui` dá estilo a eles, e os serviços da plataforma cobrem navegação, notificações, seletores e janelas.
- **Pequeno e rápido.** Um app de contador fica com cerca de 8 MB nos desktops e inicia mais rápido que NSH, MyGo e GPUI nos benchmarks do NSGo.

## Plataformas

macOS, iOS e App Clips, tvOS, watchOS, Android, Windows, Linux e Web funcionam hoje; HarmonyOS, miniprogramas WeChat, QQ, Alipay e Douyin, e minijogos WeChat e Douyin são experimentais. O [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms) explica como cada alvo chega ao seu sistema, e os apps também podem ser incorporados em apps iOS, Android, desktop em Go e web próprios.

## Testes

Os testes usam `nsgotest` para pressionar, digitar e ler a tela como um usuário faria; `nsgo test` os executa em modo headless ou, com `-target`, em uma plataforma ([documentação](../../docs/public/pt/testing.md)).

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

O NSGo está no início, e sua API ainda não é estável. As [Releases](https://github.com/nsgo-dev/nsgo/releases) listam o que cada versão mudou, e as [issues](https://github.com/nsgo-dev/nsgo/issues) acompanham o que ainda falta.

## Documentação

A [documentação](https://nsgo.dev/pt/docs/) cobre componentes e estado, layout, estilos, navegação, uma referência de componentes, localização, testes, incorporação, build e distribuição; a [demo ao vivo](https://nsgo.dev/gallery/) roda a galeria no navegador. Agentes de programação aprendem NSGo pela sua skill, `bunx skills add nsgo-dev/nsgo`, e leem a documentação em Markdown a partir do [llms.txt](https://nsgo.dev/llms.txt).

Para jogos, [NSGo Game](https://github.com/nsgo-dev/game) cria jogos 2D e 3D sobre o NSGo com um editor de cenas e [modelos de projeto](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md), como `nsgo init platformer2d mygame`. Para TSX, [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) escreve apps como o NSH, com atualizações a quente que preservam o estado e pacotes assinados e em sandbox executados por um app Go: `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`.

## Desenvolvimento

```sh
go tool nsgo dev examples/gallery   # rodar a galeria
go tool nsgo check                  # verificar todos os pacotes
go tool nsgo test                   # os testes de todos os pacotes
```

Rode `go tool nsgo check` e `go tool nsgo test` no commit que você enviar, depois preencha o bloco `Local CI` do modelo de pull request, que o `pr-triage.yml` transforma em `local-ci-pass`, `local-ci-fail` ou `local-ci-skipped`; [Fazer uma mudança](https://nsgo.dev/pt/docs/contributing/changes/) explica o que o bloco precisa. [Contribuir](https://nsgo.dev/pt/docs/contributing/) traz o restante da configuração; leia o [ARCHITECTURE.md](../../ARCHITECTURE.md) e o [AGENTS.md](../../AGENTS.md) antes de alterar o código, e o [CHANGELOG.md](../../CHANGELOG.md) para ver o que mudou desde a última versão.

## Comunidade

Perguntas, ideias e o que você constrói com NSGo são bem-vindos no grupo no Telegram [@nsgo_dev](https://t.me/nsgo_dev); relate bugs e proponha mudanças nas [issues](https://github.com/nsgo-dev/nsgo/issues). Siga o autor no [GitHub](https://github.com/oneo-me), no [blog](https://oneo.me) e no [X](https://x.com/oneo666), ou apoie no [GitHub Sponsors](https://github.com/sponsors/oneo-me).

## Patrocinadores

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## Licença

Licenciado sob a [Apache License, Version 2.0](../../LICENSE). O NSGo é um port do NSH, e o [NOTICE](../../NOTICE) registra a atribuição que esse port deve. O nome e o logotipo do NSGo são marcas de ONEO que a licença não cobre; o [TRADEMARKS.md](../../TRADEMARKS.md) explica como usá-los.

Salvo declaração explícita em contrário, qualquer contribuição enviada intencionalmente por você para inclusão no NSGo, conforme definido na licença Apache-2.0, será licenciada sob a Apache-2.0, sem quaisquer termos ou condições adicionais.
