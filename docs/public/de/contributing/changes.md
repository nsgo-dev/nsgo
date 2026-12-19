---
title: Eine Änderung machen
description: "Was ein Pull Request an NSGo braucht: jedes Backend, Tests, Dokumentation und eine Changelog-Zeile."
group: Mitwirken
order: 112
---

## Bevor du beginnst

Öffne für alles, was größer als ein Fix ist, ein Issue oder eine Diskussion, um dich zuerst auf das Design zu einigen. Offene Fragen werden in [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions) entschieden.

## Jedes Backend

Eine Änderung in einem Backend gehört meist auch in die anderen. Mache sie auf jedem Ziel oder eröffne ein [Issue](https://github.com/nsgo-dev/nsgo/issues/new) für die Lücke, mit dem Label ihrer Plattform.

## Prüfungen

```sh
go tool nsgo check   # vet every package
go tool nsgo test    # every package's tests
```

Füge einen Test für deine Änderung hinzu und führe die [Galerie](../contributing.md#die-galerie) auf den berührten Plattformen aus. Formatiere mit `gofmt`; CI scheitert an unformatierten Dateien.

## Der Pull Request

1. Betitle ihn als Conventional Commit, etwa `fix(linux): keep the caret after a paste`; er wird zum Squash-Commit.
2. Fülle die Vorlage aus: berührte Ziele, Screenshots vorher und nachher, ausgeführte Prüfungen.
3. Fülle den Block `Local CI` aus: den gepushten Commit, seine `main`-Basis, jeden Befehl mit Exit-Code als `→ N`, das Ergebnis und was ein lokaler Lauf nicht abdeckt.

Ein Bot versieht den Pull Request anhand dieses Blocks mit `local-ci-pass`, `local-ci-fail` oder `local-ci-skipped`. Über das Zusammenführen entscheiden weiterhin die Pflichtprüfungen.

Ein `fix`, der Code ändert, ohne einen Test zu ändern (eine `_test.go`-Datei, ein `testdata`-Fixture oder `internal/moduletest`), erhält das Label `needs-regression-test`, bis er einen hinzufügt oder sein Text eine Zeile enthält, die mit `No test:` beginnt und den Grund nennt, etwa einen Fehler, den nur ein echtes Gerät, eine Eingabemethode oder ein GPU-Geräteverlust zeigt. Das Label blockiert das Zusammenführen nie.

## Dokumentation und Changelog

- Aktualisiere das Dokument, dessen Fakten sich ändern: `docs/architecture/` dafür, wie NSGo funktioniert, `docs/public/` dafür, wie Apps es nutzen ([Dokumentation und Website](docs.md)).
- Halte `README.md` und `docs/readme/README.zh-CN.md` gleichwertig.
- Halte, was Nutzer sehen, als eine Zeile fest, etwa `(#12 by @you)`, in einer eigenen Datei in `changelog.d/` unter ihrer Überschrift, etwa `### Fixed` ([Format](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)).
- Setze Änderungen, die Apps zum Anpassen ihres Codes zwingen, unter `### Breaking` und sage, wie man aktualisiert. Ein reines Umbenennen oder Verschieben behält den alten Namen stattdessen ein Minor-Release lang als weiterleitende Deklaration mit `//go:fix inline` und `Deprecated:`, aufgeführt unter `### Deprecated` ([Umbenennen und Verschieben](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/api-stability.md#renames-and-moves)).
