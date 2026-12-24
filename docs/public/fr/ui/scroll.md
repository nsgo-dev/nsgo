---
title: Scroll
description: La vue défilante de la plateforme, avec pagination, accrochage, zoom et actualisation.
group: Composants
order: 49
---

`core.Scroll` est la vue défilante de la plateforme. Elle remplit son conteneur et son contenu défile.

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.VStack(core.Style{Padding: core.All(16), Gap: 12}, rows...),
}}
```

Mettez la marge intérieure sur le contenu, pour que la barre de défilement reste au bord.

## Comportement

`Behavior` règle la pagination, l'accrochage, le rebond et quand le clavier se cache :

```go preview=scroll/paging height=240
core.Scroll{
	Behavior: core.ScrollBehavior{
		Paging:                    true,
		KeyboardDismissMode:       core.KeyboardDismissOnDrag,
		KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
	},
	Children: pages,
}
```

- `Horizontal` défile en travers.
- `MinZoomScale` et `MaxZoomScale` permettent le zoom par pincement.
- `HideIndicator` cache la barre de défilement ; `Bar` dessine la vôtre.
- `FlexContent` laisse les enfants grandir et rétrécir comme dans une boîte ordinaire avant de défiler ; une liste à l'intérieur prend la place restante et défile elle-même.
- `Behavior.ScrollbarInset` écarte la barre de défilement des barres qui flottent sur le contenu, qui défile toujours dessous. Sur iOS, la barre évite déjà la zone sûre, l'en-tête de navigation et le clavier, et cette marge s'y ajoute ; ailleurs, elle se compte depuis les bords de la vue.

## Tirer pour actualiser

Fixez `OnRefresh`, et `Refreshing` pendant le travail :

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## Défiler depuis le code

`Ref` fait défiler avec `ScrollTo` et `ScrollToEnd`. `ScrollBy` décale l'offset d'une différence sans arrêter un glissement ou une inertie en cours, pour compenser une ligne au-dessus mesurée plus haute que prévu. Une vue à l'intérieur se fait apparaître avec `Reveal` :

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll` rapporte le décalage ; `OffsetValues` le suit à chaque image, pour un en-tête qui se replie au défilement.

`AnchorContent` garde la position du lecteur quand du contenu s'ajoute au-dessus, comme au chargement d'anciens messages de chat.

## Bords

Chaque plateforme garde son effet de bord : un élastique sur macOS et iOS, un étirement sur Android, un arrêt sur Windows et Linux.
