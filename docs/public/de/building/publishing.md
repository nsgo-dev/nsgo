---
title: Veröffentlichen und Updates
description: Auf GitHub und itch.io veröffentlichen und Apps sich über Kanäle und gestaffelte Rollouts selbst aktualisieren lassen.
group: Erstellen und veröffentlichen
order: 86
---

## Auf GitHub veröffentlichen

Ein Desktop-Build schreibt `install.sh` und `install.ps1` nach `dist/releases`, die aus dem GitHub-Repository in `release.github` oder dem Git-Remote `origin` installieren. Lade die Dateien des Releases hoch:

```sh
gh release create v1.2.0 dist/releases/*.*
```

Nutzer installieren oder aktualisieren dann mit einer Zeile, die der Build ausgibt:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Die Skripte prüfen Prüfsummen und nutzen dann das Disk-Image, den Linux-Paketmanager oder den stillen Windows-Installer. `HELLO_VERSION=1.1.0` (der Name deiner App in Großbuchstaben) wählt ein Release.

## Auf itch.io veröffentlichen

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Mit gesetztem `BUTLER_API_KEY` baue und lade hoch:

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

Setze nach dem ersten Web-Upload auf itch.io den Spieltyp auf HTML ([Butler](https://itch.io/docs/butler/pushing.html)).

## Updates

`updates` lässt die App sich selbst aktualisieren, auf die Art jeder Plattform:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. Führe `nsgo keygen` (oder `nsgo keygen -hybrid` für ein Post-Quanten-Schlüsselpaar aus ML-DSA-65 und Ed25519) aus. Committe den öffentlichen Schlüssel als `updates.key`; bewahre den geheimen in `NSGO_UPDATES_KEY` dort auf, wo Releases gebaut werden, etwa als CI-Secret.
2. Mit `NSGO_UPDATES_KEY` signiert jeder Direkt-Build seine Installer und schreibt `appcast-<target>.xml`, einen [Sparkle](https://sparkle-project.org)-Feed. Außerdem schreibt er `nsgo-update.yaml`, ein signiertes Manifest der Pakete aller Ziele, das der eigene Updater von NSGo lesen soll. Lade sie mit den Installern hoch. Beim Ersetzen eines Installers oder einer APK werden die alten Feeds und Prüfsummen des Ziels entfernt. Da Windows-Kanäle dieselbe Setup-Datei nutzen, baue sie in getrennten Ausgabeverzeichnissen.
3. `-release-notes notes.md` fügt der Update-Abfrage Versionshinweise hinzu.

| Plattform | Wie sie aktualisiert |
| --- | --- |
| macOS | Sparkle lädt das neue Disk-Image herunter, prüft und installiert es; das App-Menü bekommt Nach Updates suchen… |
| Windows | WinSparkle führt den neuen Installer still aus |
| Linux, Android | Die App lädt das Paket herunter, prüft es und installiert es mit Zustimmung des Nutzers |
| iOS | Der App Store aktualisiert sie |
| Web | `updater.Check` bietet an, eine neue Version neu zu laden |

### Eine direkte Veröffentlichung prüfen

Prüfe vor dem Zusammenführen der Feeds oder dem Hochladen der Dateien ein einzelnes `direct`-Release offline. Der Befehl verifiziert die Installationspakete mit `updates.key` und prüft URLs und SHA-256-Prüfsummen. Auch die Signatur von `nsgo-update.yaml` und die Größe jedes Pakets werden geprüft. Fehlende Dateien oder Signaturen führen zu einem Fehler.

Mit `-json` enthält die Standardausgabe auch bei ungültigen Optionen oder Projekteinstellungen einen Bericht mit `passed: false` und `errors`.

```sh
nsgo publish preflight updates -target macos_universal,windows_x64 -channel direct -installers \
  -version 1.2.0 -build-number 12 -previous-build 11 -json
```

Übernimm die Optionen aus `nsgo build`, auch `-name`, `-id`, `-output` und `-release-channel`, falls gesetzt. Standardmäßig werden die Appcast-Ziele aus `build.targets` geprüft. Jedes mit `-target` angegebene Ziel ist erforderlich, sofern derselbe Befehl sein System nicht mit `-skip-installers` ausschließt. `skipped` listet übersprungene Ziele auf. Ohne verbleibendes Ziel schlägt die Prüfung fehl. Mit `-previous-build` muss die Buildnummer steigen, bei Builds ohne Nummer die Version.

Prüfen Sie das Intervall mit dem `-phased-rollout` des Builds oder verlangen Sie mit `-phased-rollout 0` eine sofortige Freigabe für alle.

### Anderswo gebaute Pakete signieren

`nsgo sign updates` schreibt und signiert `nsgo-update.yaml` für Pakete, die nicht `nsgo build` gebaut hat, etwa die eines Nix-Builds, mit den Schlüsseln in `NSGO_UPDATES_KEY`:

```sh
nsgo sign updates -o dist/nsgo-update.yaml -version 1.2.0 -build-number 12 \
  linux_x64=dist/hello.deb windows_x64:exe=dist/hello.exe
```

- Lege die Pakete in den Ordner des Manifests: Es nennt sie über relative Pfade, sodass ein Spiegel des Ordners alles bereitstellt.
- Der Dateiname bestimmt die Art jedes Pakets; wo er das nicht tut, nenne sie hinter dem Ziel: `dmg`, `zip`, `setup`, `exe`, `deb`, `pacman`, `appimage` oder `apk`.
- Ein Manifest, das schon unter `-o` liegt, ist die Grundlage: Ein angegebenes Ziel ersetzt dessen Pakete, und ein weiteres Manifest als Argument fügt seine Ziele hinzu, wie es Rechner brauchen, die verschiedene Ziele gebaut haben.
- `NSGO_UPDATES_KEY` kann mehrere geheime Schlüssel durch Leerzeichen getrennt enthalten, und jeder signiert. Läuft der Befehl erneut mit einem anderen Schlüssel, kommt dessen Signatur hinzu, um Schlüssel zu wechseln oder auf einen hybriden umzusteigen.

### Release-Kanäle und gestaffelte Rollouts

- `-release-channel beta` bietet ein Release nur Nutzern an, die sich mit `updater.SetChannel(cx, "beta")` angemeldet haben. Pflege einen `feed`, der die Einträge der Kanäle zusammenführt.
- `-phased-rollout 24h` erreicht jeden Tag ein weiteres Siebtel der Nutzer; eine manuelle Prüfung bekommt es sofort. Windows hat keine gestaffelten Rollouts.

### Kanäle

Der Kanal entscheidet, wer die App aktualisiert. `-channel` überschreibt `updates.channel`:

| Kanal | Für | Updates |
| --- | --- | --- |
| `direct` | GitHub, deine Website, Homebrew und winget | Die App aktualisiert sich selbst |
| `store` | App-Stores und Flathub | Der Store ([Store-Pakete](stores.md)) |
| `steam` | Steam | Steam ([Depots](stores.md#steam-depots)) |
| `none` | Linux-Distributionen und Neupaketierer | Nichts |

Lade nie einen Direkt-Build in einen Store hoch. Direkt-Releases schreiben auch einen Homebrew-Cask und ein winget-Manifest nach `dist/releases`. Eine App, die ein Store, Flatpak oder TestFlight installiert hat, überlässt ihm die Updates.

### Aus der App prüfen

- `updater.Check(cx)` prüft jetzt, wie der Menüeintrag; `updater.CheckInBackground(cx)` meldet sich nur bei Neuem; `updater.CheckDaily(cx)` höchstens einmal am Tag.
- `updater.Status(cx)` folgt dem Zustand, einschließlich des Download-Fortschritts unter Linux und Android.
- `updater.SetAutomaticChecks` und `updater.SetChannel` behalten die Wahl des Nutzers.
- `updater.CapabilityOf(cx)` sagt, wie sich diese Kopie aktualisiert, ohne Netzwerkanfrage.

Entwicklungs-Builds aktualisieren sich nie.
