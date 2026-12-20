---
title: List
description: Beliebig viele Zeilen, nur im Sichtbereich gebaut, mit Auswahl.
group: Komponenten
order: 48
---

`ui.List` zeigt Zeilen auf einer nativen Scroll-View und baut nur die in der Nähe des Bildschirms.

```go preview=list/basic height=280
ui.List{
	Count:         func() int { return len(items) },
	Key:           func(i int) any { return items[i].ID },
	EstimatedSize: 44,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { return items[row.Index()].Title }, Style: core.Style{FontSize: 13}}
	},
}
```

## Zeilen

`Count` gibt die Zeilenzahl an. Wenn Zeilen ihre Position ändern können, verwende eine stabile ID des Eintrags als `Key`.

`Row` baut jede Zelle einmal. Zeigt sie beim Scrollen einen anderen Eintrag, liest `ContentFunc` erneut `row.Index()` für den aktuellen Titel.

Zeilen dürfen unterschiedlich hoch sein; `EstimatedSize` ist eine Schätzung für noch nicht gebaute.

`Header`, `Footer` und `Empty` fügen Inhalt um die Zeilen hinzu; `Gap` und `Columns` ordnen sie an.

## Auswahl

`ui.NewSelection(cx, multiple)` erzeugt eine Auswahl. Pfeiltasten bewegen sie, Umschalt erweitert sie, und Return oder ein Doppelklick ruft `OnActivate` auf.

```go preview=list/selection height=320
selected := ui.NewSelection(cx, true)
rowTitle := func(i int) string { return items[i].Title }
ui.List{
	Count:      count,
	Key:        func(i int) any { return items[i].ID },
	Selection:  selected,
	OnActivate: func(i int) { open(items[i]) },
	RowLabel:   rowTitle,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { return rowTitle(row.Index()) }, Style: core.Style{FontSize: 13}}
	},
}
```

- `OnSelectionChange` läuft, wenn der Nutzer die Auswahl ändert, nicht wenn die App es tut.
- `TapSelects` lässt einen Tipp auf Telefonen auswählen statt öffnen.
- `RowLabel` benennt eine Zeile für Screenreader und Schnellsuche.

## Laden und Scrollen

`OnLoadMore` läuft nahe dem Ende. `Ref` scrollt mit `ScrollToIndex` und `ScrollToEnd`. Mehr unter [Listen und Scrollen](../lists.md).
