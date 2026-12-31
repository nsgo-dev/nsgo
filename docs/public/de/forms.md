---
title: Formulare
description: Textfelder, Fokus, Tastatur, Auswahlen und Validierung.
group: Kernkonzepte
order: 28
---

## Textfelder

`ui.Input` ist das Textfeld der Plattform. Mit `Value` und `OnChange` hält die App den Text:

```go
name, email := core.NewSignal(cx, ""), &core.Ref{}

ui.Input{
	Value:         name.Get,
	OnChange:      name.Set,
	Placeholder:   "Your name",
	ReturnKeyType: core.ReturnKeyNext,
	OnSubmit:      func(string) { email.Focus() },
}
```

- `Masked` verbirgt Zeichen; `Multiline` bricht um und wächst.
- `Readonly` erlaubt Auswählen, aber nicht Bearbeiten; `Disabled` schaltet es ab.
- `KeyboardType` wählt die Telefontastatur, etwa `core.KeyboardEmail`.
- `AutoComplete` sagt dem System, was es automatisch ausfüllen soll.
- `MaxLength` begrenzt die Länge.
- `OnKeyPress` und `OnPaste` hören Tasten und Einfügen.
- `Suggest` mit einer `ui.SuggestList` bietet Vervollständigungen nach `@` oder einem anderen Auslöser.

## Fokus und Tastatur

`Ref.Focus()` fokussiert ein Feld; `cx.DismissKeyboard()` schließt die Telefontastatur. `OnFocus` und `OnBlur` verfolgen den Fokus.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

Halte Inhalt mit `core.EnvKeyboard` über der Telefontastatur; er bewegt sich mit der Animation der Tastatur:

```go
core.VStack(core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, form...)
```

Eine Scroll-View kann die Tastatur beim Ziehen ausblenden:

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## Auswahlen

- `ui.Switch`: eine Einstellung, die sofort gilt.
- `ui.Checkbox`: angehakt, nicht angehakt oder gemischt.
- `ui.RadioGroup` und `ui.Radio`: eins von wenigen.
- `ui.Select`: eins von vielen, in einem Dropdown oder Sheet.
- `ui.NumberInput`: eine Zahl mit `Min`, `Max`, `Step` und `Precision`.
- `ui.DatePicker` (`DefaultMonth` ist der Monat, mit dem ein leerer öffnet), `ui.TimeField`, `ui.ColorPicker`, `ui.TagInput` und `ui.OtpInput` (`Validation: base.OtpInputAlphanumeric` nimmt Buchstaben wie Ziffern).

```go
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}

size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options:  []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:    size.Get,
	OnChange: size.Set,
	Label:    "Size",
}
```

```go
gravity := core.NewSignal(cx, 9.81)
ui.NumberInput{Value: gravity.Get, OnChange: gravity.Set, Min: 0, Max: 100, Step: 0.1, Precision: 0.01, Label: "Gravity"}
```

## Gruppierte Zeilen

`ui.FormSection` setzt Zeilen auf eine Karte, mit Titel darüber, Fußzeile darunter und Trennlinie zwischen den Zeilen. `ui.FormRow` ist eine Zeile: ein Titel, ein Detail, ein Icon oder ein Steuerelement.

- `CardStyle` ändert die Karte; `DividerInset` passt Trennlinien an.
- `LeadingWidth`, `TileSize` und `MinHeight` bemessen eine Zeile.
- `TileColor` und `IconColor` färben ein Symbol und seine Kachel, `ValueStyle` gestaltet den Wert, und `Accessory: ui.FormRowAccessoryExternal` beendet eine Zeile, die die App verlässt, mit einem Pfeil.
- Für eine Einfachauswahl umschließe den Abschnitt mit `base.RadioGroup` und gib Zeilen `Role: core.RoleRadio`.

## Validierung

Die App besitzt die Regeln: Halte den Fehler in einem Signal, setze ihn in `OnSubmit` oder `OnBlur` und zeige ihn mit `core.Show`:

```go
address := core.NewSignal(cx, "")
err := core.NewSignal(cx, "")
core.VStack(core.Style{Gap: 4},
	ui.Input{
		Value:    address.Get,
		OnChange: func(v string) { address.Set(v); err.Set("") },
		Label:    "Email",
		OnSubmit: func(string) {
			if !strings.Contains(address.Get(), "@") {
				err.Set("Enter an email address.")
			}
		},
	},
	core.Show{
		When: func() bool { return err.Get() != "" },
		Then: func(*core.Scope) core.Node {
			return core.Text{ContentFunc: err.Get, Style: core.Style{FontSize: 12, Color: core.ColorDanger}}
		},
	},
)
```

`AnimateLayout` auf dem `Ref` der umgebenden Ansicht animiert das Einblenden der Meldung.
