//go:build ios

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// uiSwitch is core.SystemSwitch's component, which the backend registers
// itself: a UISwitch reporting the user's choice as "change".
type uiSwitch struct {
	cx   *driver.NativeContext
	view objc.ID
}

var (
	uiSwitches   = map[objc.ID]*uiSwitch{}
	switchTarget objc.ID
)

func registerSwitch() {
	class := register("NsgoSwitchTarget", apple.Class("NSObject"), nil, []objc.MethodDef{
		{Cmd: sel("changed:"), Fn: func(_ objc.ID, _ objc.SEL, sender objc.ID) {
			if s := uiSwitches[sender]; s != nil {
				s.cx.Emit("change", ffi.GetBool(sender, sel("isOn")))
			}
		}},
	})
	switchTarget = ffi.GetID(objc.ID(class), selNew)
}

func newSwitch(cx *driver.NativeContext) driver.NativeComponent {
	if switchTarget == 0 {
		registerSwitch()
	}
	s := &uiSwitch{cx: cx, view: ffi.GetID(objc.ID(apple.Class("UISwitch")), selNew)}
	const valueChanged = 1 << 12
	ffi.SendIDSelUint(s.view, sel("addTarget:action:forControlEvents:"), switchTarget, sel("changed:"), uint(valueChanged))
	uiSwitches[s.view] = s
	fit := ffi.GetSize(s.view, sel("intrinsicContentSize"))
	if fit.Width <= 0 || fit.Height <= 0 {
		fit = apple.CGSize{Width: 51, Height: 31}
	}
	cx.SetSize(driver.Size{Width: driver.Points(fit.Width), Height: driver.Points(fit.Height)})
	return s
}

func (s *uiSwitch) View() any { return s.view }

func (s *uiSwitch) SetProp(name string, value any) {
	switch name {
	case "checked":
		on, _ := value.(bool)
		if ffi.GetBool(s.view, sel("isOn")) != on {
			ffi.SendBoolBool(s.view, sel("setOn:animated:"), on, ffi.GetID(s.view, sel("window")) != 0)
		}
	case "disabled":
		off, _ := value.(bool)
		ffi.SendBool(s.view, sel("setEnabled:"), !off)
	}
}

func (s *uiSwitch) Command(name string, _ any) {
	if name == "activate" && ffi.GetBool(s.view, sel("isEnabled")) {
		on := !ffi.GetBool(s.view, sel("isOn"))
		ffi.SendBoolBool(s.view, sel("setOn:animated:"), on, true)
		s.cx.Emit("change", on)
	}
}

func (s *uiSwitch) Close() {
	delete(uiSwitches, s.view)
	ffi.SendIDSelUint(s.view, sel("removeTarget:action:forControlEvents:"), switchTarget, sel("changed:"), uint(1<<12))
	ffi.Send(s.view, selRelease)
}
