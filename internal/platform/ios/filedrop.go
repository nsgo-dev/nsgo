//go:build ios

package ios

import (
	"os"
	"slices"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// External file and image drops on iOS: the surface's UIDropInteraction
// accepts external file/image sessions, hit-tests the innermost enabled view
// listening for EventFileDrop bounded by the topmost modal, reports
// EventFileDragEnter / EventFileDragLeave, stages dropped NSItemProvider files
// into tmp/nsgo-drop/<batch>/..., and dispatches EventFileDrop with file://
// URLs. A shared UITextDropDelegate on UITextView/UITextField declines
// non-text drops so images and files fall through to enclosing OnFileDrop
// views while preserving normal plain-text drops.

type dropItem struct {
	provider objc.ID
	uti      string
}

func surfaceOfInteraction(interaction objc.ID) *surface {
	if interaction == 0 {
		return nil
	}
	if v := views[interaction.Send(sel("view"))]; v != nil {
		return v.surface
	}
	return nil
}

func (s *surface) hasFileDropView() bool {
	if s == nil {
		return false
	}
	for _, v := range s.views {
		if v != nil && v.events.Has(driver.EventFileDrop) {
			return true
		}
	}
	return false
}

// providerDropType returns the Uniform Type Identifier to load as a file
// representation from provider, or "" if provider carries only inline text,
// web links, or internal view-drag markers.
func providerDropType(provider objc.ID) string {
	if provider == 0 {
		return ""
	}
	var utis []string
	if types := provider.Send(sel("registeredTypeIdentifiers")); types != 0 {
		apple.ForEach(types, func(t objc.ID) {
			if s := apple.GoString(t); s != "" {
				utis = append(utis, s)
			}
		})
	}
	// Reject internal NSGo view drags before checking conformance.
	if slices.Contains(utis, "nsgo.view") {
		return ""
	}
	for _, pref := range preferredFileDropTypes {
		if objc.Send[bool](provider, sel("hasItemConformingToTypeIdentifier:"), apple.NSString(pref)) {
			return pref
		}
	}
	return dropTypeIdentifier(utis)
}

func sessionFileDropItems(session objc.ID) []dropItem {
	if session == 0 {
		return nil
	}
	var items []dropItem
	apple.ForEach(session.Send(sel("items")), func(item objc.ID) {
		p := item.Send(sel("itemProvider"))
		if uti := providerDropType(p); uti != "" {
			items = append(items, dropItem{provider: p, uti: uti})
		}
	})
	return items
}

func sessionHasFileDrop(session objc.ID) bool {
	return len(sessionFileDropItems(session)) > 0
}

// fileDropTargetAt returns the innermost enabled view at session's location
// listening for EventFileDrop, within the newest modal or above it.
func (s *surface) fileDropTargetAt(session objc.ID) *view {
	if s == nil || s.native == 0 || session == 0 {
		return nil
	}
	loc := objc.Send[apple.CGPoint](session, selLocationInView, s.native)
	hit := s.native.Send(sel("hitTest:withEvent:"), loc, objc.ID(0))
	var modal *view
	if n := len(s.modals); n > 0 {
		modal = s.modals[n-1]
	}
	for n := hit; n != 0 && n != s.native; n = n.Send(selSuperview) {
		v := views[n]
		if v == nil || s.views == nil || int(v.id) >= len(s.views) || s.views[v.id] != v {
			continue
		}
		if v.native != n && (v.input == nil || v.input.field != n) {
			continue
		}
		if v.events.Has(driver.EventFileDrop) {
			if v.viewProps().Disabled {
				return nil
			}
			if modal != nil && !objc.Send[bool](v.native, sel("isDescendantOfView:"), modal.native) && !v.above(modal) {
				return nil
			}
			return v
		}
		if v.kind == driver.KindModal {
			return nil
		}
	}
	return nil
}

// setFileDropTarget updates the hovered file-drop destination, reporting
// EventFileDragLeave and EventFileDragEnter transitions.
func (s *surface) setFileDropTarget(v *view) {
	if s == nil || s.fileDropTarget == v {
		return
	}
	if old := s.fileDropTarget; old != nil {
		old.dispatch(driver.EventFileDragLeave)
	}
	s.fileDropTarget = v
	if v != nil {
		v.dispatch(driver.EventFileDragEnter)
	}
}

// performFileDrop stages every dropped file/media item into
// tmp/nsgo-drop/<batch>/... and dispatches EventFileDrop with file:// URLs.
func (s *surface) performFileDrop(v *view, session objc.ID) {
	items := sessionFileDropItems(session)
	if v == nil || len(items) == 0 {
		s.setFileDropTarget(nil)
		return
	}
	batchDir, err := newDropBatchDir(os.TempDir())
	if err != nil {
		s.setFileDropTarget(nil)
		return
	}
	s.setFileDropTarget(v)

	targetID := v.id
	uris := make([]string, len(items))
	var (
		mu   sync.Mutex
		used = map[string]bool{}
		wg   sync.WaitGroup
	)
	for i, item := range items {
		suggested := apple.GoString(item.provider.Send(sel("suggestedName")))
		wg.Add(1)
		// UIKit deletes the temporary URL passed to the completion handler as
		// soon as the handler returns, so stage the file synchronously here.
		done := objcblock.New(func(_ objc.Block, nsURL, _ objc.ID) {
			defer wg.Done()
			if nsURL == 0 {
				return
			}
			srcPath := apple.GoString(nsURL.Send(sel("path")))
			if srcPath == "" {
				return
			}
			mu.Lock()
			staged, stageErr := stageDroppedFile(batchDir, srcPath, suggested, used)
			mu.Unlock()
			if stageErr == nil {
				uris[i] = staged
			}
		})
		item.provider.Send(sel("loadFileRepresentationForTypeIdentifier:completionHandler:"), apple.NSString(item.uti), done)
		done.Release()
	}
	go func() {
		wg.Wait()
		var out []string
		for _, u := range uris {
			if u != "" {
				out = append(out, u)
			}
		}
		apple.OnMain(func() {
			if s.closed || int(targetID) >= len(s.views) || s.views[targetID] != v {
				s.setFileDropTarget(nil)
				return
			}
			if len(out) > 0 {
				v.report(driver.Event{Kind: driver.EventFileDrop, URIs: out})
			}
			s.setFileDropTarget(nil)
		})
	}()
}

var (
	textDropDelegateOnce sync.Once
	textDropDelegateInst objc.ID
)

// textDropDelegate returns the shared UITextDropDelegate attached to native
// text editors. Non-text file/image drops are declined so they fall through to
// enclosing OnFileDrop views while plain-text drops continue to work normally.
func textDropDelegate() objc.ID {
	textDropDelegateOnce.Do(func() {
		if onTV() || apple.Class("UITextDropProposal") == 0 {
			return
		}
		var protocols []*objc.Protocol
		if p := objc.GetProtocol("UITextDropDelegate"); p != nil {
			protocols = append(protocols, p)
		}
		class := register("NsgoTextDropDelegate", apple.Class("NSObject"), protocols, []objc.MethodDef{
			{Cmd: sel("textDroppableView:willBecomeEditableForDrop:"), Fn: func(_ objc.ID, _ objc.SEL, _, drop objc.ID) int {
				const (
					editabilityNo  = 0 // UITextDropEditabilityNo
					editabilityYes = 2 // UITextDropEditabilityYes
				)
				if drop != 0 && sessionHasFileDrop(drop.Send(sel("dropSession"))) {
					return editabilityNo
				}
				return editabilityYes
			}},
			{Cmd: sel("textDroppableView:proposalForDrop:"), Fn: func(_ objc.ID, _ objc.SEL, _, drop objc.ID) objc.ID {
				const (
					opCancel = 0 // UIDropOperationCancel
					opCopy   = 2 // UIDropOperationCopy
					opMove   = 3 // UIDropOperationMove
				)
				op := opCopy
				if drop != 0 {
					session := drop.Send(sel("dropSession"))
					if sessionHasFileDrop(session) {
						op = opCancel
					} else if session != 0 && session.Send(sel("localDragSession")) != 0 {
						op = opMove
					}
				}
				return objc.ID(apple.Class("UITextDropProposal")).Send(selAlloc).Send(sel("initWithDropOperation:"), op).Send(sel("autorelease"))
			}},
		})
		textDropDelegateInst = objc.ID(class).Send(selNew)
	})
	return textDropDelegateInst
}
