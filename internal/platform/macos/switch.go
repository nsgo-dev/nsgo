//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// nsSwitch is core.SystemSwitch's component, which the backend registers
// itself: an NSSwitch reporting the user's choice as "change".
type nsSwitch struct {
	cx      *driver.NativeContext
	view    objc.ID
	invalid bool
}

var (
	classSwitch  objc.Class
	nsSwitches   = map[objc.ID]*nsSwitch{}
	switchTarget objc.ID
)

func newSwitch(cx *driver.NativeContext) driver.NativeComponent {
	if switchTarget == 0 {
		class := register("NsgoSwitchTarget", apple.Class("NSObject"), nil, []objc.MethodDef{
			{Cmd: sel("changed:"), Fn: func(_ objc.ID, _ objc.SEL, sender objc.ID) {
				if s := nsSwitches[sender]; s != nil {
					s.cx.Emit("change", s.on())
				}
			}},
		})
		switchTarget = ffi.GetID(objc.ID(class), selNew)
	}
	if classSwitch == 0 {
		classSwitch = register("NsgoSwitch", apple.Class("NSSwitch"), nil, []objc.MethodDef{
			{Cmd: sel("accessibilityAttributeNames"), Fn: func(self objc.ID, cmd objc.SEL) objc.ID {
				names := apple.SuperGetID(self, cmd)
				if nsSwitches[self] == nil || names == 0 {
					return names
				}
				return axAddAttr(names, axAttrInvalid)
			}},
			{Cmd: sel("accessibilityAttributeValue:"), Fn: func(self objc.ID, cmd objc.SEL, name objc.ID) objc.ID {
				if s := nsSwitches[self]; s != nil && apple.GoString(name) == axAttrInvalid {
					return axInvalidValue(s.invalid)
				}
				return apple.SuperGetIDOfID(self, cmd, name)
			}},
			{Cmd: sel("accessibilityIsAttributeSettable:"), Fn: func(self objc.ID, cmd objc.SEL, name objc.ID) bool {
				if nsSwitches[self] != nil && apple.GoString(name) == axAttrInvalid {
					return false
				}
				return apple.SuperGetBoolOfID(self, cmd, name)
			}},
		})
	}
	s := &nsSwitch{cx: cx, view: ffi.GetID(objc.ID(classSwitch), selNew)}
	ffi.SendID(s.view, sel("setTarget:"), switchTarget)
	ffi.SendSel(s.view, sel("setAction:"), sel("changed:"))
	nsSwitches[s.view] = s
	s.measure()
	return s
}

func (s *nsSwitch) on() bool { return ffi.GetInt(s.view, sel("state")) == 1 }

// measure asks for the switch's size at its control size.
func (s *nsSwitch) measure() {
	fit := ffi.GetSize(s.view, sel("intrinsicContentSize"))
	if fit.Width <= 0 || fit.Height <= 0 {
		fit = ffi.GetSize(s.view, sel("fittingSize"))
	}
	s.cx.SetSize(driver.Size{Width: driver.Points(fit.Width), Height: driver.Points(fit.Height)})
}

func (s *nsSwitch) View() any { return s.view }

func (s *nsSwitch) SetProp(name string, value any) {
	switch name {
	case "checked":
		on, _ := value.(bool)
		if s.on() != on {
			state := 0
			if on {
				state = 1
			}
			ffi.SendInt(s.view, sel("setState:"), state)
		}
	case "disabled":
		off, _ := value.(bool)
		ffi.SendBool(s.view, sel("setEnabled:"), !off)
	case "size":
		// NSControlSize: regular, small, mini, large.
		size := 0
		switch value {
		case "small":
			size = 1
		case "large":
			size = 3
		}
		ffi.SendUint(s.view, sel("setControlSize:"), uint(size))
		s.measure()
	}
}

func (s *nsSwitch) Command(name string, _ any) {
	if name == "activate" && ffi.GetBool(s.view, sel("isEnabled")) {
		ffi.SendID(ffi.GetID(s.view, sel("window")), sel("makeFirstResponder:"), s.view)
		ffi.SendID(s.view, sel("performClick:"), objc.ID(0))
	}
}

func (s *nsSwitch) Close() {
	delete(nsSwitches, s.view)
	ffi.SendID(s.view, sel("setTarget:"), objc.ID(0))
	ffi.Send(s.view, selRelease)
}
