---
title: List
description: Qualquer número de linhas, construídas só quando visíveis, com seleção.
group: Componentes
order: 48
---

`ui.List` mostra linhas em uma scroll view nativa e só constrói as próximas da tela.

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

## Linhas

`Count` indica o número de linhas. Se as linhas puderem mudar de posição, use um ID estável do item como `Key`.

`Row` cria cada célula uma vez. Quando a célula mostra outro item durante a rolagem, `ContentFunc` lê `row.Index()` novamente para mostrar o título atual.

As linhas podem ter alturas diferentes; `EstimatedSize` é uma estimativa para as ainda não construídas.

`Header`, `Footer` e `Empty` adicionam conteúdo em volta das linhas; `Gap` e `Columns` as organizam.

## Seleção

`ui.NewSelection(cx, multiple)` cria uma seleção. As setas a movem, Shift a estende, e Return ou um clique duplo chama `OnActivate`.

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

- `OnSelectionChange` roda quando o usuário muda a seleção, não quando o app muda.
- `TapSelects` faz um toque selecionar em vez de abrir, em celulares.
- `RowLabel` nomeia uma linha para leitores de tela e busca ao digitar.

## Carregamento e rolagem

`OnLoadMore` roda perto do fim. `Ref` rola com `ScrollToIndex` e `ScrollToEnd`. Mais em [Listas e rolagem](../lists.md).
