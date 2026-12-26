<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../.github/banner/en-dark.webp">
    <img src="../../.github/banner/en-light.webp" alt="NSGo : une interface native sur chaque plateforme, écrite en Go" width="100%">
  </picture>
</h1>

<p align="center">
  <a href="../../README.md">English</a> | <a href="README.zh-CN.md">简体中文</a> | <a href="README.zh-TW.md">繁體中文</a> | <a href="README.ja.md">日本語</a> | <a href="README.ko.md">한국어</a> | <a href="README.es.md">Español</a> | <strong>Français</strong> | <a href="README.de.md">Deutsch</a> | <a href="README.pt.md">Português</a> | <a href="README.ru.md">Русский</a> | <a href="README.it.md">Italiano</a> | <a href="README.vi.md">Tiếng Việt</a> | <a href="README.id.md">Bahasa Indonesia</a> | <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <a href="https://github.com/nsgo-dev/nsgo/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/nsgo-dev/nsgo"></a>
  <a href="https://pkg.go.dev/github.com/nsgo-dev/nsgo"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/nsgo-dev/nsgo.svg"></a>
  <a href="../../LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
  <a href="https://getmac.io"><img alt="Builds Powered by GetMac" src="https://getmac.io/badge.svg"></a>
</p>

<p align="center">
  Un moteur d’interface native multiplateforme avec un backend Go : la logique de l’app, le graphe réactif et la mise en page s’exécutent en Go, et chaque plateforme dessine avec sa propre interface native, suivant la conception de <a href="https://nsh.dev">Native Shell (NSH)</a> pour les équipes qui veulent le modèle de NSH sans écrire de Rust.
</p>

## Démarrer

Avec [Go](https://go.dev/dl/) 1.27.5 ou plus récent, et Xcode pour iOS, tvOS et watchOS, installez `nsgo` ([autres méthodes](../../docs/public/fr/getting-started.md#installer-nsgo)) :

```sh
brew install nsgo-dev/tap/nsgo
curl -fsSL https://nsgo.dev/install.sh | sh # ou, sans Homebrew, sur macOS et Linux
nsgo init -module example.com/hello hello
cd hello
nsgo dev # -target web, ios_simulator, tvos_simulator, watchos_simulator, android ou miniprogram_wechat pour l’exécuter ailleurs
```

Une app est faite de composants Go qui renvoient des éléments, et les signaux mettent à jour ce qui les lit :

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
    <img src="../../docs/assets/screens/desktop-en-light.jpg" alt="La page d’accueil de la galerie sur ordinateur" width="75%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../docs/assets/screens/phone-en-dark.jpg">
    <img src="../../docs/assets/screens/phone-en-light.jpg" alt="La liste des composants de la galerie sur un téléphone" width="21.6%">
  </picture>
</p>

`nsgo doctor` liste les cibles que cette machine compile et exécute, et ce qui manque aux autres. Pour essayer ce qui est sur `main` avant sa publication, lancez `go get github.com/nsgo-dev/nsgo@main`.

## Points forts

- **Vues natives.** Le texte, la saisie, le défilement, les menus et l’accessibilité sont ceux de chaque plateforme ; les effets comme Liquid Glass sont imités ailleurs.
- **Toutes les plateformes depuis un seul Mac.** Go et Xcode compilent chaque cible : ni SDK Android, ni JDK, ni GTK, ni chaîne d’outils Windows, un NDK uniquement pour l’émulateur Android x86_64.
- **Mises à jour fines.** Les composants s’exécutent une seule fois et les signaux ne mettent à jour que ce qui les lit, avec une mise en page flexbox et grid, des styles, des animations et de la localisation.
- **Composants et services de la plateforme.** `base` propose des composants sans style, des boutons à une `DataTable` d’un million de lignes, `ui` leur donne leur apparence, et les services de la plateforme couvrent la navigation, les notifications, les sélecteurs et les fenêtres.
- **Léger et rapide.** Une app de compteur pèse environ 8 Mo sur ordinateur et démarre plus vite que NSH, MyGo et GPUI dans les benchmarks de NSGo.

## Plateformes

macOS, iOS et App Clips, tvOS, watchOS, Android, Windows, Linux et Web fonctionnent aujourd’hui ; HarmonyOS, les mini-programmes WeChat, QQ, Alipay et Douyin, ainsi que les mini-jeux WeChat et Douyin sont expérimentaux. [ARCHITECTURE.md](../../ARCHITECTURE.md#platforms) explique comment chaque cible atteint son système, et les apps s’intègrent aussi dans des apps iOS, Android, de bureau Go et web existantes.

## Tests

Les tests utilisent `nsgotest` pour appuyer, taper et lire l’écran comme un utilisateur ; `nsgo test` les exécute sans interface ou, avec `-target`, sur une plateforme ([documentation](../../docs/public/fr/testing.md)).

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

## État

NSGo en est à ses débuts, et son API n’est pas encore stable. Les [Releases](https://github.com/nsgo-dev/nsgo/releases) listent ce que chaque version a changé, et les [issues](https://github.com/nsgo-dev/nsgo/issues) suivent ce qui manque encore.

## Documentation

La [documentation](https://nsgo.dev/fr/docs/) couvre les composants et l’état, la mise en page, les styles, la navigation, une référence des composants, la localisation, les tests, l’intégration, la compilation et la distribution ; la [démo en ligne](https://nsgo.dev/gallery/) exécute la galerie dans le navigateur. Les agents de code apprennent NSGo grâce à sa skill, `bunx skills add nsgo-dev/nsgo`, et lisent la documentation en Markdown depuis [llms.txt](https://nsgo.dev/llms.txt).

Pour les jeux, [NSGo Game](https://github.com/nsgo-dev/game) crée des jeux 2D et 3D sur NSGo avec un éditeur de scènes et des [modèles de projet](https://github.com/nsgo-dev/game/blob/main/docs/en/templates.md), comme `nsgo init platformer2d mygame`. Pour TSX, [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) écrit les apps comme le fait NSH, avec des mises à jour à chaud qui conservent l’état et des paquets signés et isolés qu’une app Go exécute : `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp`.

## Développement

```sh
go tool nsgo dev examples/gallery   # lancer la galerie
go tool nsgo check                  # vérifier chaque paquet
go tool nsgo test                   # les tests de chaque paquet
```

Lancez `go tool nsgo check` et `go tool nsgo test` sur le commit que vous poussez, puis remplissez le bloc `Local CI` du modèle de pull request, que `pr-triage.yml` transforme en `local-ci-pass`, `local-ci-fail` ou `local-ci-skipped` ; [Faire un changement](https://nsgo.dev/fr/docs/contributing/changes/) explique ce dont le bloc a besoin. [Contribuer](https://nsgo.dev/fr/docs/contributing/) décrit le reste de la configuration ; lisez [ARCHITECTURE.md](../../ARCHITECTURE.md) et [AGENTS.md](../../AGENTS.md) avant de modifier le code, et [CHANGELOG.md](../../CHANGELOG.md) pour ce qui a changé depuis la dernière version.

## Communauté

Questions, idées et ce que vous construisez avec NSGo sont les bienvenus dans le groupe Telegram [@nsgo_dev](https://t.me/nsgo_dev) ; signalez les bugs et proposez des changements dans les [issues](https://github.com/nsgo-dev/nsgo/issues). Suivez l’auteur sur [GitHub](https://github.com/oneo-me), le [blog](https://oneo.me) et [X](https://x.com/oneo666), ou soutenez-le sur [GitHub Sponsors](https://github.com/sponsors/oneo-me).

## Sponsors

<a href="https://blacksmith.sh"><img src="../../.github/sponsors/blacksmith-powered-wob.png" alt="CI powered by Blacksmith" width="300"></a>

## Licence

Distribué sous la [licence Apache, version 2.0](../../LICENSE). NSGo est un portage de NSH, et [NOTICE](../../NOTICE) consigne l’attribution que ce portage lui doit. Le nom et le logo NSGo sont des marques d’ONEO que la licence ne couvre pas ; [TRADEMARKS.md](../../TRADEMARKS.md) indique comment les utiliser.

Sauf mention explicite contraire de votre part, toute contribution que vous soumettez intentionnellement pour inclusion dans NSGo, au sens de la licence Apache-2.0, est placée sous licence Apache-2.0, sans conditions supplémentaires.
