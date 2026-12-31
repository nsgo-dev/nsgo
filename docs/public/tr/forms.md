---
title: Formlar
description: Metin alanları, odak, klavye, seçimler ve doğrulama.
group: Temel kavramlar
order: 28
---

## Metin alanları

`ui.Input` platformun metin alanıdır. `Value` ve `OnChange` ile metni uygulama tutar:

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

- `Masked` karakterleri gizler; `Multiline` sarar ve büyür.
- `Readonly` seçmeye izin verir ama düzenlemeye izin vermez; `Disabled` onu kapatır.
- `KeyboardType`, `core.KeyboardEmail` gibi telefon klavyesini seçer.
- `AutoComplete` sisteme neyi otomatik dolduracağını söyler.
- `MaxLength` uzunluğu sınırlar.
- `OnKeyPress` ve `OnPaste` tuşları ve yapıştırmaları dinler.
- `Suggest`, bir `ui.SuggestList` ile `@` veya başka bir tetikleyiciden sonra tamamlamalar önerir.

## Odak ve klavye

`Ref.Focus()` bir alana odaklanır; `cx.DismissKeyboard()` telefon klavyesini kapatır. `OnFocus` ve `OnBlur` odağı izler.

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

İçeriği `core.EnvKeyboard` ile telefon klavyesinin üstünde tutun; klavyenin animasyonuyla birlikte hareket eder:

```go
core.VStack(core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, form...)
```

Bir kaydırma görünümü sürüklerken klavyeyi gizleyebilir:

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## Seçimler

- `ui.Switch`: hemen uygulanan bir ayar.
- `ui.Checkbox`: işaretli, işaretsiz veya karışık.
- `ui.RadioGroup` ve `ui.Radio`: birkaç seçenekten biri.
- `ui.Select`: açılır menüde veya sayfada birçok seçenekten biri.
- `ui.NumberInput`: `Min`, `Max`, `Step` ve `Precision` içeren bir sayı.
- `ui.DatePicker` (`DefaultMonth` boşken açıldığı aydır), `ui.TimeField`, `ui.ColorPicker`, `ui.TagInput` ve `ui.OtpInput` (`Validation: base.OtpInputAlphanumeric` rakamların yanında harfleri de alır).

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

## Gruplanmış satırlar

`ui.FormSection` satırları bir kartın üzerine, üstte başlık, altta dipnot ve satırlar arasında ayırıcıyla koyar. `ui.FormRow` bir satırdır: bir başlık, bir ayrıntı, bir simge veya bir denetim.

- `CardStyle` kartı değiştirir; `DividerInset` ayırıcıları ayarlar.
- `LeadingWidth`, `TileSize` ve `MinHeight` bir satırı boyutlandırır.
- `TileColor` ve `IconColor` bir simgeyi ve karosunu renklendirir, `ValueStyle` değeri biçimlendirir, `Accessory: ui.FormRowAccessoryExternal` ise uygulamadan çıkan bir satırı okla bitirir.
- Tek seçim için bölümü `base.RadioGroup` ile sarın ve satırlara `Role: core.RoleRadio` verin.

## Doğrulama

Kurallar uygulamaya aittir: hatayı bir sinyalde tutun, `OnSubmit` veya `OnBlur` içinde ayarlayın ve `core.Show` ile gösterin:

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

Çevreleyen görünümün `Ref`'inde `AnimateLayout` çağırmak mesajın girişini canlandırır.
