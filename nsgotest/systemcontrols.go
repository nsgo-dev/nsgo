package nsgotest

import (
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// sizeSystemControl has a system button, switch, segmented control, progress bar, spinner, slider, stepper or date picker ask for about the size UIKit gives it, as its component does on a device, so a headless test sees one whose style leaves its size open.
func (a *App) sizeSystemControl(v *View) {
	var size driver.Size
	const letter = 9
	switch v.Component {
	case driver.ButtonComponent:
		title, _ := v.NativeProps["title"].(string)
		size = driver.Size{Width: driver.Points(24 + letter*utf8.RuneCountInString(title)), Height: 34}
		if flush, _ := v.NativeProps["flushEnd"].(bool); flush {
			size.Width -= 12
		}
		if v.NativeProps["icon"] != nil || v.NativeProps["symbol"] != nil {
			size.Width += 22
		}
	case driver.SegmentedComponent:
		items, _ := v.NativeProps["items"].([]driver.SegmentItem)
		size.Height = 32
		for _, s := range items {
			size.Width += driver.Points(24 + letter*utf8.RuneCountInString(s.Title))
		}
	case driver.SwitchComponent:
		size = driver.Size{Width: 51, Height: 31}
	case driver.ProgressComponent:
		size.Height = 4
	case driver.SpinnerComponent:
		size = driver.Size{Width: 20, Height: 20}
		if v.NativeProps["size"] == "large" {
			size = driver.Size{Width: 37, Height: 37}
		}
	case driver.SliderComponent:
		size.Height = 34
	case driver.StepperComponent:
		size = driver.Size{Width: 94, Height: 32}
	case driver.DatePickerComponent:
		switch v.NativeProps["style"] {
		case "inline":
			size = driver.Size{Width: 320, Height: 320}
		case "wheels":
			size = driver.Size{Width: 320, Height: 216}
		default:
			size = driver.Size{Width: 120, Height: 34}
			switch v.NativeProps["mode"] {
			case "time":
				size.Width = 84
			case "dateAndTime":
				size.Width = 200
			}
		}
	default:
		return
	}
	if size != v.systemSize {
		v.systemSize = size
		a.post(driver.Event{Kind: driver.EventNativeSize, ID: v.ID, Size: size})
	}
}

// changeNative reports the user's choice in v as the platform does, whose own controls show it before the app hears of it.
func (a *App) changeNative(v *View, choice any) {
	prop := ""
	switch v.Component {
	case driver.SwitchComponent:
		prop = "checked"
	case driver.SegmentedComponent, driver.TabBarComponent:
		prop = "selectedIndex"
	case driver.SliderComponent, driver.StepperComponent, driver.DatePickerComponent:
		prop = "value"
	}
	if prop != "" && a.target == nil && v.NativeProps != nil {
		v.NativeProps[prop] = choice
	}
	a.dispatch(driver.Event{Kind: driver.EventNative, ID: v.ID, Text: "change", Data: choice})
}
