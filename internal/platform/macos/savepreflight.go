//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var (
	classSavePanelDelegate objc.Class
	savePanelDelegates     = map[objc.ID]*savePanelPreflight{}
)

type savePanelPreflight struct {
	s           *surface
	id, attempt uint32
	approved    string
	refusal     driver.Event
}

func (p *savePanelPreflight) delegate(panel objc.ID) objc.ID {
	if classSavePanelDelegate == 0 {
		protocol := ffi.GetProtocol("NSOpenSavePanelDelegate")
		classSavePanelDelegate = register("NsgoSavePanelDelegate", apple.Class("NSObject"), []*objc.Protocol{protocol}, []objc.MethodDef{{
			Cmd: sel("panel:validateURL:error:"),
			Fn:  validateSaveURL,
		}})
	}
	delegate := ffi.GetID(objc.ID(classSavePanelDelegate), selNew)
	savePanelDelegates[delegate] = p
	ffi.SendID(panel, selSetDelegate, delegate)
	return delegate
}

// AppKit presents the error on the panel and keeps the filename
// editable when the delegate returns false.
func validateSaveURL(self objc.ID, _ objc.SEL, _ objc.ID, url objc.ID, outError *objc.ID) bool {
	p := savePanelDelegates[self]
	path := apple.GoString(ffi.GetID(url, sel("path")))
	p.attempt++
	p.s.checkingSave.Store(true)
	approved, reason := p.s.saves.Check(p.id, p.attempt, path, p.s.engine.Dispatch)
	p.s.checkingSave.Store(false)

	p.approved = ""
	p.refusal = driver.Event{}
	if approved {
		p.approved = path
		return true
	}
	p.refusal = driver.Event{Kind: driver.EventFiles, Count: p.id, Data: path, Text: reason}
	if outError != nil {
		message := ffi.GetIDOfIDID(objc.ID(apple.Class("NSDictionary")), sel("dictionaryWithObject:forKey:"), apple.NSString(reason), apple.NSString("NSLocalizedDescription"))
		*outError = ffi.GetIDOfIDIntID(objc.ID(apple.Class("NSError")), sel("errorWithDomain:code:userInfo:"), apple.NSString("NSGoSavePreflight"), 1, message)
	}
	return false
}
