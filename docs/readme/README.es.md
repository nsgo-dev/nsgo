<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo: UI nativa en cada plataforma, escrita en Go" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a> | <a href="README.ko.md">한국어</a> | <strong>Español</strong> | <a href="README.fr.md">Français</a> | <a href="README.de.md">Deutsch</a> | <a href="README.pt.md">Português</a> | <a href="README.ru.md">Русский</a> | <a href="README.it.md">Italiano</a> | <a href="README.vi.md">Tiếng Việt</a> | <a href="README.id.md">Bahasa Indonesia</a> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  Un motor de UI nativa multiplataforma con backend en Go: la lógica de la aplicación, el grafo reactivo y el diseño se ejecutan en Go, y cada plataforma dibuja con su propia UI nativa, siguiendo el diseño de <a href="https://nsh.dev">Native Shell (NSH)</a> para equipos que quieren el modelo de NSH sin escribir Rust.
</p>

## Primeros pasos

Con [Go](https://go.dev/dl/) 1.27.5 o posterior, y Xcode para iOS, tvOS y watchOS, instala `nsgo` ([otras formas](../../docs/public/es/getting-started.md#instalar-nsgo)):

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # o, sin Homebrew, en macOS y Linux
nsgo init -module example.com/hello hello
cd hello
nsgo dev # -target web, ios_simulator, tvos_simulator, watchos_simulator, android o miniprogram_wechat para ejecutarla en otro lugar
```

Una app se compone de componentes de Go que devuelven elementos, y las señales actualizan lo que las lee:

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
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="La página de bienvenida de la galería en el escritorio" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="La lista de componentes de la galería en un teléfono" width="21.6%">
  </picture>
</p>

`nsgo doctor` indica los destinos que esta máquina compila y ejecuta, y lo que les falta a los demás. Para probar lo que hay en `main` antes de que se publique, ejecuta `go get github.com/nsgo-dev/nsgo@main`.

## Puntos destacados

- **Vistas nativas.** El texto, la entrada, el desplazamiento, los menús y la accesibilidad son los de cada plataforma; los efectos como Liquid Glass se imitan en las demás.
- **Todas las plataformas desde una Mac.** Go y Xcode compilan todos los destinos: sin Android SDK, JDK, GTK ni toolchain de Windows, y un NDK solo para el emulador de Android x86_64.
- **Actualizaciones de grano fino.** Los componentes se ejecutan una vez y las señales actualizan solo lo que las lee, con diseño flexbox y grid, estilos, animaciones y localización.
- **Componentes y servicios de la plataforma.** `base` ofrece componentes sin estilo, desde botones hasta una `DataTable` de un millón de filas, `ui` les da su aspecto, y los servicios de la plataforma cubren navegación, notificaciones, selectores y ventanas.
- **Pequeño y rápido.** Una app de contador ocupa unos 8 MB empaquetada en escritorio y arranca más rápido que NSH, MyGo y GPUI en los benchmarks de NSGo.

## Plataformas

macOS, iOS y App Clips, tvOS, watchOS, Android, Windows, Linux y Web funcionan hoy; HarmonyOS, los miniprogramas de WeChat, QQ, Alipay y Douyin, y los minijuegos de WeChat y Douyin son experimentales. [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms) explica cómo llega cada destino a su sistema, y las apps también se integran en apps propias de iOS, Android, escritorio en Go y web.

## Pruebas

Las pruebas usan `nsgotest` para pulsar, escribir y leer la pantalla como lo hace un usuario; `nsgo test` las ejecuta sin interfaz o, con `-target`, en una plataforma ([documentación](../../docs/public/es/testing.md)).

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

## Estado

NSGo está en sus inicios y su API aún no es estable. [Releases](https://github.com/nsgo-dev/nsgo/releases) recoge lo que cambió en cada versión, y las [issues](https://github.com/nsgo-dev/nsgo/issues) registran lo que todavía falta.

## Documentación

La [documentación](https://nsgo.dev/es/docs/) cubre componentes y estado, diseño, estilos, navegación, una referencia de componentes, localización, pruebas, integración, compilación y distribución; la [demo en vivo](https://nsgo.dev/gallery/) ejecuta la galería en el navegador. Los agentes de programación aprenden NSGo con su skill, `bunx skills add nsgo-dev/nsgo`, y leen la documentación en Markdown desde [llms.txt](https://nsgo.dev/llms.txt).

Para juegos, [NSGo Game](https://github.com/nsgo-dev/game) crea juegos 2D y 3D sobre NSGo con un editor de escenas y [plantillas de proyecto](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md), como `nsgo init platformer2d mygame`. Para TSX, [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) escribe apps como lo hace NSH, con actualizaciones en caliente que conservan el estado y paquetes firmados y aislados que ejecuta una app en Go: `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`.

## Desarrollo

```sh
go tool nsgo dev examples/gallery   # ejecuta la galería
go tool nsgo check                  # revisa todos los paquetes
go tool nsgo test                   # las pruebas de todos los paquetes
```

Ejecuta `go tool nsgo check` y `go tool nsgo test` en el commit que subas, y luego rellena el bloque `Local CI` de la plantilla de pull request, que `pr-triage.yml` convierte en `local-ci-pass`, `local-ci-fail` o `local-ci-skipped`; [Hacer un cambio](https://nsgo.dev/es/docs/contributing/changes/) explica qué necesita el bloque. [Contribuir](https://nsgo.dev/es/docs/contributing/) describe el resto de la configuración; lee [ARCHITECTURE.md](../../ARCHITECTURE.md) y [AGENTS.md](../../AGENTS.md) antes de cambiar el código, y [CHANGELOG.md](../../CHANGELOG.md) para saber qué cambió desde la última versión.

## Comunidad

Las preguntas, ideas y lo que construyas con NSGo son bienvenidos en el grupo de Telegram [@nsgo_dev](https://t.me/nsgo_dev); informa de errores y propón cambios en [issues](https://github.com/nsgo-dev/nsgo/issues). Sigue al autor en [GitHub](https://github.com/oneo-me), [blog](https://oneo.me) y [X](https://x.com/oneo666), o patrocina en [GitHub Sponsors](https://github.com/sponsors/oneo-me).

## Patrocinadores

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## Licencia

Publicado bajo la [Licencia Apache, versión 2.0](../../LICENSE). NSGo es un port de NSH, y [NOTICE](../../NOTICE) recoge la atribución que ese port le debe. El nombre y el logotipo de NSGo son marcas de ONEO que la licencia no cubre; [TRADEMARKS.md](../../TRADEMARKS.md) explica cómo puedes usarlos.

Salvo que indiques explícitamente lo contrario, cualquier contribución que envíes intencionadamente para su inclusión en NSGo, tal como se define en la licencia Apache-2.0, se licenciará bajo Apache-2.0, sin términos ni condiciones adicionales.
