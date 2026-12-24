---
title: Dialog
description: Modais, sheets e alertas.
group: Componentes
order: 51
---

`ui.Dialog` mostra uma superfície sobre o app, ou um sheet vindo de baixo em janelas pequenas com [`ui.SetAdapt`](../ui.md).

```go preview=dialog/basic height=360
open := core.NewSignal(cx, false)
ui.Dialog{
	Open:         open.Get,
	OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) },
	Title:        "Rename the file",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { open.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

## Abrir e fechar

O app guarda se ele está aberto. `OnOpenChange` ouve cada pedido para fechar, com um motivo, como Escape ou um toque fora.

- `NoCloseOnEscape` e `NoCloseOnBackdropPress` o mantêm aberto.
- `Title`, `Description` e `Footer` o preenchem; `Bare` deixa a superfície inteira para `Children`.
- `Description` e `Children` rolam entre o título e o rodapé quando são mais altos que a janela. Um `core.Scroll` ou `core.List` entre eles ocupa o espaço restante e rola sozinho.
- `Leading` e `Trailing` colocam botões, como Cancelar e Concluído, ao lado do título.
- `Style` e `StyleFunc` reestilizam a superfície.

## Sheets

`ui.Sheet` é um painel vindo de baixo. Um toque fora, Escape ou voltar chama `OnClose`; `CloseOnSwipe` adiciona um deslize para baixo.

`Detents` (`base.DetentMedium`, `DetentLarge`, `DetentHeight`, `DetentFraction`) o mantêm, assim como a forma de folha de `ui.Dialog`, nessas alturas: `DefaultDetent` escolhe a primeira, `Detent` com `OnDetentChange` a controla, e a alça, que leitores de tela ajustam, passa entre elas. `NoGrabber` oculta a de `ui.Dialog`.

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## Alertas

`ui.AlertDialog` pede ao usuário para confirmar. Cada ação o fecha; um toque fora, não.

```go preview=dialog/alert height=320
ui.AlertDialog{
	Open:         confirm.Get,
	OnOpenChange: func(v bool, _ base.Reason) { confirm.Set(v) },
	Title:        "Delete the note?",
	Description:  "This cannot be undone.",
	Actions: []ui.AlertAction{
		{Text: "Cancel", Variant: ui.ButtonSecondary, Role: core.AlertCancel},
		{Text: "Delete", Variant: ui.ButtonDanger, Role: core.AlertDestructive, Default: true, OnPress: remove},
	},
}
```

- `Role: core.AlertCancel` roda com Escape ou voltar.
- `Default: true` roda com Return e recebe o foco.

Para o alerta do próprio sistema, use `cx.ShowAlert` ([serviços da plataforma](../services.md#alertas-e-área-de-transferência)).

## Acessibilidade

Diálogos leem seu título e descrição ao abrir. O foco entra e volta quando fecham.

Precisa de aparência própria, ou das apresentações do iOS? Use [`base.Dialog` e `base.Sheet`](../authoring/base.md#dialog).
