//go:build ios

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

var viewDragDelegate objc.ID

func (v *view) setViewDrag(on bool) {
	if (v.viewDrag != 0) == on {
		return
	}
	if !on {
		ffi.SendID(v.native, sel("removeInteraction:"), v.viewDrag)
		v.viewDrag = 0
		return
	}
	dragClass := apple.Class("UIDragInteraction")
	if dragClass == 0 || apple.Class("UIDropInteraction") == 0 {
		return
	}
	if viewDragDelegate == 0 {
		class := register("NsgoViewDragDelegate", apple.Class("NSObject"), []*objc.Protocol{ffi.GetProtocol("UIDragInteractionDelegate"), ffi.GetProtocol("UIDropInteractionDelegate")}, viewDragMethods())
		viewDragDelegate = ffi.GetID(objc.ID(class), selNew)
	}
	if s := v.surface; !s.viewDrop && s.native != 0 {
		drop := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("UIDropInteraction")), selAlloc), sel("initWithDelegate:"), viewDragDelegate)
		ffi.SendID(s.native, sel("addInteraction:"), drop)
		ffi.Send(drop, selRelease)
		s.viewDrop = true
	}
	v.viewDrag = ffi.GetIDOfID(ffi.GetID(objc.ID(dragClass), selAlloc), sel("initWithDelegate:"), viewDragDelegate)
	ffi.SendBool(v.viewDrag, sel("setEnabled:"), true)
	ffi.SendID(v.native, sel("addInteraction:"), v.viewDrag)
	ffi.Send(v.viewDrag, selRelease)
}

// The local session holds the source view. No application data goes into the item provider or crosses a surface.
func localDragSource(interaction, session objc.ID) *view {
	drag := ffi.GetID(session, sel("localDragSession"))
	if drag == 0 {
		return nil
	}
	v := views[ffi.GetID(drag, sel("localContext"))]
	if v == nil || v.surface.native != ffi.GetID(interaction, sel("view")) {
		return nil
	}
	return v
}

func (v *view) reportViewDrag(session objc.ID, phase driver.GesturePhase) {
	at := ffi.GetPointOfID(session, selLocationInView, v.surface.native)
	v.report(driver.Event{Kind: driver.EventViewDrag, Phase: phase, Point: driver.Point{X: driver.Points(at.X), Y: driver.Points(at.Y)}})
}

func viewDragMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("dragInteraction:itemsForBeginningSession:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) objc.ID {
			view := ffi.GetID(interaction, sel("view"))
			ffi.SendID(session, sel("setLocalContext:"), view)
			provider := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSItemProvider")), selAlloc), sel("initWithObject:"), apple.NSString("nsgo.view"))
			item := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("UIDragItem")), selAlloc), sel("initWithItemProvider:"), provider)
			ffi.Send(provider, selRelease)
			blank := objcblock.New(func(objc.Block) objc.ID { return 0 })
			ffi.SendBlock(item, sel("setPreviewProvider:"), blank)
			ffi.BlockRelease(blank)
			items := ffi.GetIDOfID(objc.ID(apple.Class("NSArray")), sel("arrayWithObject:"), item)
			ffi.Send(item, selRelease)
			return items
		}},
		{Cmd: sel("dragInteraction:sessionIsRestrictedToDraggingApplication:"), Fn: func(objc.ID, objc.SEL, objc.ID, objc.ID) bool { return true }},
		{Cmd: sel("dragInteraction:sessionAllowsMoveOperation:"), Fn: func(objc.ID, objc.SEL, objc.ID, objc.ID) bool { return true }},
		{Cmd: sel("dragInteraction:sessionWillBegin:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) {
			if v := views[ffi.GetID(interaction, sel("view"))]; v != nil {
				v.reportViewDrag(session, driver.GestureBegan)
			}
		}},
		{Cmd: sel("dragInteraction:session:didEndWithOperation:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID, _ uint) {
			if v := views[ffi.GetID(interaction, sel("view"))]; v != nil {
				v.reportViewDrag(session, driver.GestureCancelled)
			}
		}},
		{Cmd: sel("dropInteraction:canHandleSession:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) bool {
			return localDragSource(interaction, session) != nil
		}},
		{Cmd: sel("dropInteraction:sessionDidUpdate:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) objc.ID {
			operation := 0
			if v := localDragSource(interaction, session); v != nil {
				v.reportViewDrag(session, driver.GestureChanged)
				operation = 3 // UIDropOperationMove
			}
			return ffi.GetID(ffi.GetIDOfInt(ffi.GetID(objc.ID(apple.Class("UIDropProposal")), selAlloc), sel("initWithDropOperation:"), operation), sel("autorelease"))
		}},
		{Cmd: sel("dropInteraction:sessionDidExit:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) {
			if v := localDragSource(interaction, session); v != nil {
				v.report(driver.Event{Kind: driver.EventViewDrag, Phase: driver.GestureChanged, Index: driver.ViewDragExit})
			}
		}},
		{Cmd: sel("dropInteraction:performDrop:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) {
			if v := localDragSource(interaction, session); v != nil {
				v.reportViewDrag(session, driver.GestureEnded)
			}
		}},
	}
}
