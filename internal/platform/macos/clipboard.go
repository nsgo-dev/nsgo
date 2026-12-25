//go:build darwin && !ios

package macos

import (
	"errors"
	"fmt"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func pasteboardChangeCount(pb objc.ID) int64 {
	return objc.Send[int64](pb, sel("changeCount"))
}

func readClipboardItems(pb objc.ID) ([]driver.ClipboardItem, error) {
	generation := pasteboardChangeCount(pb)
	native := pb.Send(sel("pasteboardItems"))
	var items []driver.ClipboardItem
	remaining := uint(driver.MaxClipboardImage)
	for i := range objc.Send[uint](native, sel("count")) {
		object := native.Send(sel("objectAtIndex:"), i)
		types := object.Send(sel("types"))
		var reps []driver.ClipboardRepresentation
		for j := range objc.Send[uint](types, sel("count")) {
			kind := types.Send(sel("objectAtIndex:"), j)
			data := object.Send(sel("dataForType:"), kind)
			name := apple.GoString(kind)
			if data == 0 {
				reps = append(reps, driver.ClipboardRepresentation{Type: name})
				continue // retain presence-only and deferred format markers
			}
			n := objc.Send[uint](data, sel("length"))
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
	native := pb.Send(sel("pasteboardItems"))
	var formats []string
	seen := make(map[string]bool)
	for i := range objc.Send[uint](native, sel("count")) {
		object := native.Send(sel("objectAtIndex:"), i)
		types := object.Send(sel("types"))
		for j := range objc.Send[uint](types, sel("count")) {
			name := apple.GoString(types.Send(sel("objectAtIndex:"), j))
			if name != "" && !seen[name] {
				seen[name] = true
				formats = append(formats, name)
			}
		}
	}
	return formats, nil
}

func writeClipboardItems(pb objc.ID, items []driver.ClipboardItem) error {
	list := objc.ID(apple.Class("NSMutableArray")).Send(sel("array"))
	for _, item := range items {
		object := objc.ID(apple.Class("NSPasteboardItem")).Send(selAlloc).Send(sel("init"))
		seen := make(map[string]bool, len(item.Representations))
		for _, rep := range item.Representations {
			types := apple.PasteboardTypes(rep.Type)
			if len(types) == 0 {
				object.Send(selRelease)
				return fmt.Errorf("the pasteboard refused format %q", rep.Type)
			}
			data := apple.NSData(rep.Data)
			for _, t := range types {
				if seen[t] {
					continue
				}
				seen[t] = true
				if !objc.Send[bool](object, sel("setData:forType:"), data, apple.NSString(t)) {
					object.Send(selRelease)
					return fmt.Errorf("the pasteboard refused format %q", rep.Type)
				}
			}
		}
		list.Send(sel("addObject:"), object)
		object.Send(selRelease)
	}
	pb.Send(sel("clearContents"))
	if len(items) > 0 && !objc.Send[bool](pb, sel("writeObjects:"), list) {
		return errors.New("the pasteboard refused the clipboard items")
	}
	return nil
}

// setClipboardText replaces the pasteboard's contents with text and reports whether the pasteboard took it.
func setClipboardText(pb objc.ID, text string) bool {
	pb.Send(sel("clearContents"))
	return objc.Send[bool](pb, sel("setString:forType:"), apple.NSString(text), apple.NSString(pasteboardText))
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

// setClipboard answers an ItemSetClipboard: the text, its HTML unless "", and for a sensitive one the concealed and transient markers, kept on this Mac. It fails when the pasteboard refuses the text.
func (w *pasteboardWrite) setClipboard(pb objc.ID, text, html string, sensitive bool) error {
	var ok bool
	if !sensitive {
		ok = setClipboardText(pb, text)
	} else {
		pb.Send(sel("prepareForNewContentsWithOptions:"), uint(nsPasteboardContentsCurrentHostOnly))
		ok = objc.Send[bool](pb, sel("setString:forType:"), apple.NSString(text), apple.NSString(pasteboardText))
		empty := objc.ID(apple.Class("NSData")).Send(sel("data"))
		pb.Send(sel("setData:forType:"), empty, apple.NSString(pasteboardConcealed))
		pb.Send(sel("setData:forType:"), empty, apple.NSString(pasteboardTransient))
	}
	if ok && html != "" {
		pb.Send(sel("setString:forType:"), apple.NSString(html), apple.NSString("public.html"))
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
	pb.Send(sel("clearContents"))
	*w = pasteboardWrite{}
}

// writeClipboardFiles replaces the pasteboard's contents with the files at paths as file NSURLs, which Finder pastes as copies.
func writeClipboardFiles(pb objc.ID, paths []string) error {
	list := objc.ID(apple.Class("NSMutableArray")).Send(sel("array"))
	for _, path := range paths {
		list.Send(sel("addObject:"), objc.ID(apple.Class("NSURL")).Send(sel("fileURLWithPath:"), apple.NSString(path)))
	}
	pb.Send(sel("clearContents"))
	if !objc.Send[bool](pb, sel("writeObjects:"), list) {
		return errors.New("the pasteboard refused the files")
	}
	return nil
}
