//go:build android || nsgoandroidhost

package android

import (
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// systemButton is Android's Material 3 button (core.SystemButton), backed by
// dev.oneo.nsgo.SystemButton in the Java runtime.
type systemButton struct {
	cx                 *driver.NativeContext
	canvasTextLanguage *atomic.Bool
}

func (s *surface) newSystemButton(cx *driver.NativeContext) driver.NativeComponent {
	return &systemButton{cx: cx, canvasTextLanguage: &s.canvasTextLanguageCap}
}

func (*systemButton) View() any { return "dev.oneo.nsgo.SystemButton" }

func (*systemButton) SetProp(string, any) {}

// ViewProps implements driver.AndroidPropMapper.
func (b *systemButton) ViewProps(name string, value any) []driver.AndroidViewProp {
	switch name {
	case "title", "variant", "size", "symbol":
		s, _ := value.(string)
		return []driver.AndroidViewProp{{Name: name, Value: s}}
	case "disabled", "busy", "popUp", "alignStart", "flushEnd", "semibold", "dark":
		on, _ := value.(bool)
		return []driver.AndroidViewProp{{Name: name, Value: on}}
	case "fontScale":
		var scale float64
		switch v := value.(type) {
		case float32:
			scale = float64(v)
		case float64:
			scale = v
		}
		return []driver.AndroidViewProp{{Name: name, Value: scale}}
	case "tint", "onTint", "container", "onContainer":
		return []driver.AndroidViewProp{{Name: name, Value: argbColor(value)}}
	case "icon":
		icon, _ := value.(driver.MenuIcon)
		drawing, template := encodeButtonIcon(icon, b.canvasTextLanguage != nil && b.canvasTextLanguage.Load())
		return []driver.AndroidViewProp{
			{Name: "iconTemplate", Value: template},
			{Name: "iconDrawing", Value: drawing},
		}
	}
	return nil
}

// ViewEvent implements driver.AndroidEventMapper.
func (b *systemButton) ViewEvent(name string, _ []any) {
	if name == "onPress" {
		b.cx.Emit("press", nil)
	}
}

func (*systemButton) Command(string, any) {}
func (*systemButton) Close()              {}

// systemSegmented is Android's Material 3 segmented button
// (core.SystemSegmented), backed by dev.oneo.nsgo.SegmentedButton.
type systemSegmented struct {
	cx                 *driver.NativeContext
	canvasTextLanguage *atomic.Bool
}

func (s *surface) newSystemSegmented(cx *driver.NativeContext) driver.NativeComponent {
	return &systemSegmented{cx: cx, canvasTextLanguage: &s.canvasTextLanguageCap}
}

func (*systemSegmented) View() any { return "dev.oneo.nsgo.SegmentedButton" }

func (*systemSegmented) SetProp(string, any) {}

// ViewProps implements driver.AndroidPropMapper.
func (s *systemSegmented) ViewProps(name string, value any) []driver.AndroidViewProp {
	switch name {
	case "items":
		items, _ := value.([]driver.SegmentItem)
		data, err := encodeSegmentItems(items, s.canvasTextLanguage != nil && s.canvasTextLanguage.Load())
		if err != nil {
			return nil
		}
		return []driver.AndroidViewProp{{Name: "items", Value: string(data)}}
	case "selectedIndex":
		index := -1
		switch v := value.(type) {
		case int:
			index = v
		case float64:
			index = int(v)
		}
		return []driver.AndroidViewProp{{Name: "selectedIndex", Value: index}}
	case "disabled", "dark":
		on, _ := value.(bool)
		return []driver.AndroidViewProp{{Name: name, Value: on}}
	case "fontScale":
		var scale float64
		switch v := value.(type) {
		case float32:
			scale = float64(v)
		case float64:
			scale = v
		}
		return []driver.AndroidViewProp{{Name: name, Value: scale}}
	case "accent", "selectedContainer", "selectedContent", "content", "outline":
		return []driver.AndroidViewProp{{Name: name, Value: argbColor(value)}}
	}
	return nil
}

// ViewEvent implements driver.AndroidEventMapper.
func (s *systemSegmented) ViewEvent(name string, args []any) {
	if name != "onChange" || len(args) < 1 {
		return
	}
	if index, ok := args[0].(float64); ok {
		s.cx.Emit("change", int(index))
	}
}

func (*systemSegmented) Command(string, any) {}
func (*systemSegmented) Close()              {}

// systemProgress is Android's Material 3 linear progress indicator
// (core.SystemProgress), backed by dev.oneo.nsgo.ProgressIndicator.
type systemProgress struct{ cx *driver.NativeContext }

// progressIndicatorHeight is Material 3's linear progress indicator height in dp.
const progressIndicatorHeight driver.Points = 4

func newSystemProgress(cx *driver.NativeContext) driver.NativeComponent {
	cx.SetSize(driver.Size{Height: progressIndicatorHeight})
	return &systemProgress{cx: cx}
}

func (*systemProgress) View() any { return "dev.oneo.nsgo.ProgressIndicator" }

func (*systemProgress) SetProp(string, any) {}

// ViewProps implements driver.AndroidPropMapper.
func (*systemProgress) ViewProps(name string, value any) []driver.AndroidViewProp {
	switch name {
	case "value":
		v, _ := value.(float64)
		return []driver.AndroidViewProp{{Name: "value", Value: v}}
	case "tint", "track":
		return []driver.AndroidViewProp{{Name: name, Value: argbColor(value)}}
	case "dark":
		on, _ := value.(bool)
		return []driver.AndroidViewProp{{Name: "dark", Value: on}}
	}
	return nil
}

func (*systemProgress) Command(string, any) {}
func (*systemProgress) Close()              {}
