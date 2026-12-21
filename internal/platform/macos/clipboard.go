//go:build darwin && !ios

package macos

import (
	"errors"
	"fmt"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func pasteboardChangeCount(pb objc.ID) int64 {
	return int64(ffi.GetInt(pb, sel("changeCount")))
}

func readClipboardItems(pb objc.ID) ([]driver.ClipboardItem, error) {
	generation := pasteboardChangeCount(pb)
	native := ffi.GetID(pb, sel("pasteboardItems"))
	var items []driver.ClipboardItem
	remaining := uint(driver.MaxClipboardImage)
	for i := range ffi.GetUint(native, sel("count")) {
		object := ffi.GetIDOfUint(native, sel("objectAtIndex:"), i)
		types := ffi.GetID(object, sel("types"))
		var reps []driver.ClipboardRepresentation
		for j := range ffi.GetUint(types, sel("count")) {
			kind := ffi.GetIDOfUint(types, sel("objectAtIndex:"), j)
			data := ffi.GetIDOfID(object, sel("dataForType:"), kind)
			name := apple.GoString(kind)
			if data == 0 {
				reps = append(reps, driver.ClipboardRepresentation{Type: name})
				continue // retain presence-only and deferred format markers
			}
			n := ffi.GetUint(data, sel("length"))
			if n > remaining {
				return nil, driver.ErrClipboardQuota
			}
			remaining -= n
			reps = append(reps, driver.ClipboardRepresentation{Type: name, Data: apple.Bytes(data)})
		}
		if len(reps) > 0 {
			items = append(items, driver.ClipboardItem{Representations: reps})
		}
	}
	if pasteboardChangeCount(pb) != generation {
		return nil, errors.New("the clipboard changed while it was being read")
	}
	return items, nil
}

func clipboardFormats(pb objc.ID) ([]string, error) {
	native := ffi.GetID(pb, sel("pasteboardItems"))
	var formats []string
	seen := make(map[string]bool)
	for i := range ffi.GetUint(native, sel("count")) {
		object := ffi.GetIDOfUint(native, sel("objectAtIndex:"), i)
		types := ffi.GetID(object, sel("types"))
		for j := range ffi.GetUint(types, sel("count")) {
			name := apple.GoString(ffi.GetIDOfUint(types, sel("objectAtIndex:"), j))
			if name != "" && !seen[name] {
				seen[name] = true
				formats = append(formats, name)
			}
		}
	}
	return formats, nil
}

func writeClipboardItems(pb objc.ID, items []driver.ClipboardItem) error {
	list := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
	for _, item := range items {
		object := ffi.GetID(ffi.GetID(objc.ID(apple.Class("NSPasteboardItem")), selAlloc), sel("init"))
		seen := make(map[string]bool, len(item.Representations))
		for _, rep := range item.Representations {
			types := apple.PasteboardTypes(rep.Type)
			if len(types) == 0 {
				ffi.Send(object, selRelease)
				return fmt.Errorf("the pasteboard refused format %q", rep.Type)
			}
			data := apple.NSData(rep.Data)
			for _, t := range types {
				if seen[t] {
					continue
				}
				seen[t] = true
				if !ffi.GetBoolOfIDID(object, sel("setData:forType:"), data, apple.NSString(t)) {
					ffi.Send(object, selRelease)
					return fmt.Errorf("the pasteboard refused format %q", rep.Type)
				}
			}
		}
		ffi.SendID(list, sel("addObject:"), object)
		ffi.Send(object, selRelease)
	}
	ffi.Send(pb, sel("clearContents"))
	if len(items) > 0 && !ffi.GetBoolOfID(pb, sel("writeObjects:"), list) {
		return errors.New("the pasteboard refused the clipboard items")
	}
	return nil
}

// setClipboardText replaces the pasteboard's contents with text and reports whether the pasteboard took it.
func setClipboardText(pb objc.ID, text string) bool {
	ffi.Send(pb, sel("clearContents"))
	return ffi.GetBoolOfIDID(pb, sel("setString:forType:"), apple.NSString(text), apple.NSString(pasteboardText))
}

// The types nspasteboard.org defines for what clipboard managers should hide (concealed) and not record (transient), which 1Password and most managers follow.
const (
	pasteboardConcealed = "org.nspasteboard.ConcealedType"
	pasteboardTransient = "org.nspasteboard.TransientType"
)

// nsPasteboardContentsCurrentHostOnly is NSPasteboardContentsOptions' bit that keeps contents off other devices (Universal Clipboard).
const nsPasteboardContentsCurrentHostOnly = 1

// pasteboardWrite is the text the app last put on a pasteboard with ItemSetClipboard and the change count that left, so an expiry clears only that.
type pasteboardWrite struct {
	text  string
	count int64
}

// generalWrite is the general pasteboard's, on the main thread, shared by every window as the pasteboard is.
var generalWrite pasteboardWrite

// setClipboard answers an ItemSetClipboard: the text, and for a sensitive one the concealed and transient markers, kept on this Mac. It fails when the pasteboard refuses the text.
func (w *pasteboardWrite) setClipboard(pb objc.ID, text string, sensitive bool) error {
	var ok bool
	if !sensitive {
		ok = setClipboardText(pb, text)
	} else {
		ffi.SendUint(pb, sel("prepareForNewContentsWithOptions:"), uint(nsPasteboardContentsCurrentHostOnly))
		ok = ffi.GetBoolOfIDID(pb, sel("setString:forType:"), apple.NSString(text), apple.NSString(pasteboardText))
		empty := ffi.GetID(objc.ID(apple.Class("NSData")), sel("data"))
		ffi.SendIDID(pb, sel("setData:forType:"), empty, apple.NSString(pasteboardConcealed))
		ffi.SendIDID(pb, sel("setData:forType:"), empty, apple.NSString(pasteboardTransient))
	}
	*w = pasteboardWrite{text: text, count: pasteboardChangeCount(pb)}
	if !ok {
		return errors.New("the pasteboard refused the text")
	}
	return nil
}

// clearClipboard answers an ItemClearClipboard: it empties the pasteboard if nothing changed it since setClipboard put text there.
func (w *pasteboardWrite) clearClipboard(pb objc.ID, text string) {
	if text == "" || w.text != text || w.count != pasteboardChangeCount(pb) {
		return
	}
	ffi.Send(pb, sel("clearContents"))
	*w = pasteboardWrite{}
}

// writeClipboardFiles replaces the pasteboard's contents with the files at paths as file NSURLs, which Finder pastes as copies.
func writeClipboardFiles(pb objc.ID, paths []string) error {
	list := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
	for _, path := range paths {
		ffi.SendID(list, sel("addObject:"), ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(path)))
	}
	ffi.Send(pb, sel("clearContents"))
	if !ffi.GetBoolOfID(pb, sel("writeObjects:"), list) {
		return errors.New("the pasteboard refused the files")
	}
	return nil
}
