---
title: List
description: N'importe quel nombre de lignes, construites seulement à l'écran, avec sélection.
group: Composants
order: 48
---

`ui.List` affiche des lignes sur une vue défilante native et ne construit que celles proches de l'écran.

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

## Lignes

`Count` donne le nombre de lignes. Si elles peuvent changer de position, utilisez un identifiant stable de l’élément comme `Key`.

`Row` construit chaque cellule une seule fois. Quand le défilement lui attribue un autre élément, `ContentFunc` relit `row.Index()` pour afficher le titre actuel.

Les lignes peuvent avoir des hauteurs différentes ; `EstimatedSize` est une estimation pour celles pas encore construites.

`Header`, `Footer` et `Empty` ajoutent du contenu autour des lignes ; `Gap` et `Columns` les disposent.

## Sélection

`ui.NewSelection(cx, multiple)` crée une sélection. Les flèches la déplacent, Maj l'étend, et Entrée ou un double-clic appelle `OnActivate`.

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

- `OnSelectionChange` s'exécute quand l'utilisateur change la sélection, pas quand l'application le fait.
- `TapSelects` fait qu'un toucher sélectionne au lieu d'ouvrir, sur téléphone.
- `RowLabel` nomme une ligne pour les lecteurs d'écran et la saisie rapide.

## Chargement et défilement

`OnLoadMore` s'exécute près de la fin. `Ref` fait défiler avec `ScrollToIndex` et `ScrollToEnd`. Plus dans [Listes et défilement](../lists.md).
