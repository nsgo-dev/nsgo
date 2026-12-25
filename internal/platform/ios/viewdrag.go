//go:build ios

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

var viewDragDelegate objc.ID

func ensureViewDragDelegate() bool {
	if viewDragDelegate != 0 {
		return true
	}
	if apple.Class("UIDropInteraction") == 0 {
		return false
	}
	var protocols []*objc.Protocol
	if p := objc.GetProtocol("UIDragInteractionDelegate"); p != nil {
		protocols = append(protocols, p)
	}
	if p := objc.GetProtocol("UIDropInteractionDelegate"); p != nil {
		protocols = append(protocols, p)
	}
	class := register("NsgoViewDragDelegate", apple.Class("NSObject"), protocols, viewDragMethods())
	viewDragDelegate = objc.ID(class).Send(selNew)
	return viewDragDelegate != 0
}

// ensureDropInteraction installs the shared UIDropInteraction on s.native once,
// used for both internal EventViewDrag and external EventFileDrop sessions.
func (s *surface) ensureDropInteraction() {
	if s == nil || s.viewDrop || s.native == 0 || onTV() {
		return
	}
	if !ensureViewDragDelegate() {
		return
	}
	drop := objc.ID(apple.Class("UIDropInteraction")).Send(selAlloc).Send(sel("initWithDelegate:"), viewDragDelegate)
	s.native.Send(sel("addInteraction:"), drop)
	drop.Send(selRelease)
	s.viewDrop = true
}

func (v *view) setViewDrag(on bool) {
	if (v.viewDrag != 0) == on {
		return
	}
	if !on {
		v.native.Send(sel("removeInteraction:"), v.viewDrag)
		v.viewDrag = 0
		return
	}
	dragClass := apple.Class("UIDragInteraction")
	if dragClass == 0 || !ensureViewDragDelegate() {
		return
	}
	v.surface.ensureDropInteraction()
	v.viewDrag = objc.ID(dragClass).Send(selAlloc).Send(sel("initWithDelegate:"), viewDragDelegate)
	v.viewDrag.Send(sel("setEnabled:"), true)
	v.native.Send(sel("addInteraction:"), v.viewDrag)
	v.viewDrag.Send(selRelease)
}

// The local session holds the source view. No application data goes into the item provider or crosses a surface.
func localDragSource(interaction, session objc.ID) *view {
	drag := session.Send(sel("localDragSession"))
	if drag == 0 {
		return nil
	}
	v := views[drag.Send(sel("localContext"))]
	if v == nil || v.surface.native != interaction.Send(sel("view")) {
		return nil
	}
	return v
}

func (v *view) reportViewDrag(session objc.ID, phase driver.GesturePhase) {
	at := objc.Send[apple.CGPoint](session, selLocationInView, v.surface.native)
	v.report(driver.Event{Kind: driver.EventViewDrag, Phase: phase, Point: driver.Point{X: driver.Points(at.X), Y: driver.Points(at.Y)}})
}

func viewDragMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("dragInteraction:itemsForBeginningSession:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) objc.ID {
			view := interaction.Send(sel("view"))
			session.Send(sel("setLocalContext:"), view)
			provider := objc.ID(apple.Class("NSItemProvider")).Send(selAlloc).Send(sel("initWithObject:"), apple.NSString("nsgo.view"))
			item := objc.ID(apple.Class("UIDragItem")).Send(selAlloc).Send(sel("initWithItemProvider:"), provider)
			provider.Send(selRelease)
			blank := objcblock.New(func(objc.Block) objc.ID { return 0 })
			item.Send(sel("setPreviewProvider:"), blank)
			blank.Release()
			items := objc.ID(apple.Class("NSArray")).Send(sel("arrayWithObject:"), item)
			item.Send(selRelease)
			return items
		}},
		{Cmd: sel("dragInteraction:sessionIsRestrictedToDraggingApplication:"), Fn: func(objc.ID, objc.SEL, objc.ID, objc.ID) bool { return true }},
		{Cmd: sel("dragInteraction:sessionAllowsMoveOperation:"), Fn: func(objc.ID, objc.SEL, objc.ID, objc.ID) bool { return true }},
		{Cmd: sel("dragInteraction:sessionWillBegin:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) {
			if v := views[interaction.Send(sel("view"))]; v != nil {
				v.reportViewDrag(session, driver.GestureBegan)
			}
		}},
		{Cmd: sel("dragInteraction:session:didEndWithOperation:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID, _ uint) {
			if v := views[interaction.Send(sel("view"))]; v != nil {
				v.reportViewDrag(session, driver.GestureCancelled)
			}
		}},
		{Cmd: sel("dropInteraction:canHandleSession:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) bool {
			if localDragSource(interaction, session) != nil {
				return true
			}
			s := surfaceOfInteraction(interaction)
			return s != nil && s.hasFileDropView() && sessionHasFileDrop(session)
		}},
		{Cmd: sel("dropInteraction:sessionDidUpdate:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) objc.ID {
			operation := 0
			if v := localDragSource(interaction, session); v != nil {
				v.reportViewDrag(session, driver.GestureChanged)
				operation = 3 // UIDropOperationMove
			} else if s := surfaceOfInteraction(interaction); s != nil {
				v := s.fileDropTargetAt(session)
				s.setFileDropTarget(v)
				if v != nil {
					operation = 2 // UIDropOperationCopy
				}
			}
			return objc.ID(apple.Class("UIDropProposal")).Send(selAlloc).Send(sel("initWithDropOperation:"), operation).Send(sel("autorelease"))
		}},
		{Cmd: sel("dropInteraction:sessionDidExit:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) {
			if v := localDragSource(interaction, session); v != nil {
				v.report(driver.Event{Kind: driver.EventViewDrag, Phase: driver.GestureChanged, Index: driver.ViewDragExit})
			} else if s := surfaceOfInteraction(interaction); s != nil {
				s.setFileDropTarget(nil)
			}
		}},
		{Cmd: sel("dropInteraction:sessionDidEnd:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) {
			if localDragSource(interaction, session) == nil {
				if s := surfaceOfInteraction(interaction); s != nil {
					s.setFileDropTarget(nil)
				}
			}
		}},
		{Cmd: sel("dropInteraction:performDrop:"), Fn: func(_ objc.ID, _ objc.SEL, interaction, session objc.ID) {
			if v := localDragSource(interaction, session); v != nil {
				v.reportViewDrag(session, driver.GestureEnded)
			} else if s := surfaceOfInteraction(interaction); s != nil {
				s.performFileDrop(s.fileDropTargetAt(session), session)
			}
		}},
	}
}
