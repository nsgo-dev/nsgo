//go:build ios && nsgotest

package ios

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// SystemControl is what UIKit shows of a system control.
type SystemControl struct {
	Class, Title, Label string
	// Width and Height are its frame's, and FitWidth and FitHeight what it asks for.
	Width, Height, FitWidth, FitHeight float64
	Enabled                            bool
	// Menu are the titles of a button's menu, which Primary says a tap opens.
	Menu    []string
	Primary bool
	// Image says a button shows an image, Symbol that the image is an SF Symbol, Bold that its title's font is a bold one, and InsetStart and InsetEnd are the room its configuration keeps before and after the content.
	Image, Symbol, Bold  bool
	InsetStart, InsetEnd float64
	// FontSize is that of a button's title in points.
	FontSize float64
	// Segments are a segmented control's titles and Selected its choice.
	Segments []string
	Selected int
	Progress float32
	// Slider, stepper and date picker fields.
	Value, Min, Max, Step float64
	ValueText             string
	Wraps                 bool
	Mode, Style           int
	TintR, TintG, TintB   float64
	HasTint               bool
}

// SystemControlForTest describes the system control testID names; ok is false without one.
func SystemControlForTest(testID string) (c SystemControl, ok bool) {
	onMainSync(func() {
		for _, v := range runner.views {
			if v == nil || v.viewProps().TestID != testID {
				continue
			}
			ctl, is := v.component.(uiControl)
			if !is {
				continue
			}
			n := ctl.control()
			frame, fit := objc.Send[apple.CGRect](n, sel("frame")), objc.Send[apple.CGSize](n, sel("intrinsicContentSize"))
			c.Width, c.Height, c.FitWidth, c.FitHeight = frame.Size.Width, frame.Size.Height, fit.Width, fit.Height
			c.Label = apple.GoString(n.Send(sel("accessibilityLabel")))
			switch ctl.(type) {
			case *uiButton:
				config := n.Send(sel("configuration"))
				c.Class, c.Title, c.Enabled = "UIButton", apple.GoString(config.Send(sel("title"))), objc.Send[bool](n, sel("isEnabled"))
				c.Primary = objc.Send[bool](n, sel("showsMenuAsPrimaryAction"))
				insets := objc.Send[edgeInsets](config, sel("contentInsets"))
				c.InsetStart, c.InsetEnd = insets.Left, insets.Right
				if img := config.Send(sel("image")); img != 0 {
					c.Image, c.Symbol = true, objc.Send[bool](img, sel("isSymbolImage"))
				}
				if font := n.Send(sel("titleLabel")).Send(sel("font")); font != 0 {
					const traitBold = 1 << 1 // UIFontDescriptorTraitBold
					c.Bold, c.FontSize = objc.Send[uint32](font.Send(sel("fontDescriptor")), sel("symbolicTraits"))&traitBold != 0, objc.Send[float64](font, sel("pointSize"))
				}
				if menu := n.Send(sel("menu")); menu != 0 {
					apple.ForEach(menu.Send(sel("children")), func(el objc.ID) { c.Menu = append(c.Menu, apple.GoString(el.Send(sel("title")))) })
				}
			case *uiSegmented:
				c.Class, c.Enabled, c.Selected = "UISegmentedControl", objc.Send[bool](n, sel("isEnabled")), objc.Send[int](n, sel("selectedSegmentIndex"))
				for i := range objc.Send[uint](n, sel("numberOfSegments")) {
					c.Segments = append(c.Segments, apple.GoString(n.Send(sel("titleForSegmentAtIndex:"), i)))
				}
			case *uiProgress:
				c.Class, c.Progress = "UIProgressView", objc.Send[float32](n, sel("progress"))
			case *uiSlider:
				c.Class = "UISlider"
				c.Enabled = objc.Send[bool](n, sel("isEnabled"))
				c.Value = float64(objc.Send[float32](n, sel("value")))
				c.Min = float64(objc.Send[float32](n, sel("minimumValue")))
				c.Max = float64(objc.Send[float32](n, sel("maximumValue")))
				c.ValueText = apple.GoString(n.Send(sel("accessibilityValue")))
				if tint := n.Send(sel("minimumTrackTintColor")); tint != 0 {
					var a float64
					c.HasTint = objc.Send[bool](tint, sel("getRed:green:blue:alpha:"), &c.TintR, &c.TintG, &c.TintB, &a)
				}
			case *uiStepper:
				c.Class = "UIStepper"
				c.Enabled = objc.Send[bool](n, sel("isEnabled"))
				c.Value = objc.Send[float64](n, sel("value"))
				c.Min = objc.Send[float64](n, sel("minimumValue"))
				c.Max = objc.Send[float64](n, sel("maximumValue"))
				c.Step = objc.Send[float64](n, sel("stepValue"))
				c.Wraps = objc.Send[bool](n, sel("wraps"))
				if tint := n.Send(sel("tintColor")); tint != 0 {
					var a float64
					c.HasTint = objc.Send[bool](tint, sel("getRed:green:blue:alpha:"), &c.TintR, &c.TintG, &c.TintB, &a)
				}
			case *uiDatePicker:
				c.Class = "UIDatePicker"
				c.Enabled = objc.Send[bool](n, sel("isEnabled"))
				if c.FitWidth <= 0 || c.FitHeight <= 0 {
					fit := objc.Send[apple.CGSize](n, sel("sizeThatFits:"), apple.CGSize{})
					if fit.Width <= 0 || fit.Height <= 0 {
						fit = objc.Send[apple.CGSize](n, sel("systemLayoutSizeFittingSize:"), apple.CGSize{})
					}
					c.FitWidth, c.FitHeight = fit.Width, fit.Height
				}
				if dt := n.Send(sel("date")); dt != 0 {
					c.Value = objc.Send[float64](dt, sel("timeIntervalSince1970"))
				}
				c.Mode = objc.Send[int](n, sel("datePickerMode"))
				if objc.Send[bool](n, sel("respondsToSelector:"), sel("preferredDatePickerStyle")) {
					c.Style = objc.Send[int](n, sel("preferredDatePickerStyle"))
				}
				if tint := n.Send(sel("tintColor")); tint != 0 {
					var a float64
					c.HasTint = objc.Send[bool](tint, sel("getRed:green:blue:alpha:"), &c.TintR, &c.TintG, &c.TintB, &a)
				}
			}
			ok = true
			return
		}
	})
	return
}

// SetSystemControlValueForTest sets the native value of a UISlider, UIStepper or UIDatePicker and triggers UIControlEventValueChanged, as user interaction does.
func SetSystemControlValueForTest(testID string, value float64) bool {
	var done bool
	onMainSync(func() {
		for _, v := range runner.views {
			if v == nil || v.viewProps().TestID != testID {
				continue
			}
			switch ctl := v.component.(type) {
			case *uiSlider:
				ctl.view.Send(sel("setValue:animated:"), float32(value), false)
				ctl.view.Send(sel("sendActionsForControlEvents:"), controlValueChanged)
				done = true
				return
			case *uiStepper:
				ctl.view.Send(sel("setValue:"), value)
				ctl.view.Send(sel("sendActionsForControlEvents:"), controlValueChanged)
				done = true
				return
			case *uiDatePicker:
				dt := objc.ID(apple.Class("NSDate")).Send(sel("dateWithTimeIntervalSince1970:"), value)
				ctl.view.Send(sel("setDate:animated:"), dt, false)
				ctl.view.Send(sel("sendActionsForControlEvents:"), controlValueChanged)
				done = true
				return
			}
		}
	})
	return done
}

// HeaderSymbol is what UIKit shows of a bar button of a screen's RightSymbols: Menu are the titles of the menu it opens, and Acts that a tap presses instead.
type HeaderSymbol struct {
	Menu          []string
	Acts, Enabled bool
}

// HeaderSymbolsForTest describes the bar buttons of the screen testID names.
func HeaderSymbolsForTest(testID string) (out []HeaderSymbol) {
	onMainSync(func() {
		for _, item := range symbolButtonsForTest(testID) {
			b := HeaderSymbol{Acts: objc.Send[objc.SEL](item, sel("action")) != 0, Enabled: objc.Send[bool](item, sel("isEnabled"))}
			if menu := item.Send(sel("menu")); menu != 0 {
				apple.ForEach(menu.Send(sel("children")), func(el objc.ID) { b.Menu = append(b.Menu, apple.GoString(el.Send(sel("title")))) })
			}
			out = append(out, b)
		}
	})
	return
}

// PressHeaderSymbolForTest sends bar button i's action as a tap on it does.
func PressHeaderSymbolForTest(testID string, i int) {
	onMainSync(func() {
		item := symbolButtonsForTest(testID)[i]
		item.Send(sel("target")).Send(objc.Send[objc.SEL](item, sel("action")), item)
	})
}

func symbolButtonsForTest(testID string) []objc.ID {
	for _, v := range runner.views {
		if v != nil && v.bar != nil && v.viewProps().TestID == testID {
			return v.bar.symbolButtons
		}
	}
	return nil
}

// SetTextSizeForTest gives the window the text size of the UIContentSizeCategory constant named, or the system's own for "".
func SetTextSizeForTest(category string) {
	onMainSync(func() {
		overrides := runner.window.Send(sel("traitOverrides"))
		if category == "" {
			overrides.Send(sel("removeTrait:"), apple.Class("UITraitPreferredContentSizeCategory"))
		} else {
			overrides.Send(sel("setPreferredContentSizeCategory:"), apple.Global(uikitPath, category))
		}
		runner.window.Send(sel("layoutIfNeeded"))
	})
}

// SetBarGlassForTest has the bars t opens be those of a system with glass or without it.
func SetBarGlassForTest(t *testing.T, glass bool) {
	was := classicTabBar
	onMainSync(func() { classicTabBar = func() bool { return !glass } })
	t.Cleanup(func() { onMainSync(func() { classicTabBar = was }) })
}
