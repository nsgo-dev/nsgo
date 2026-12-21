//go:build ios

package ios

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// The services UIKit performs: the pasteboard's images and files,
// opening URLs and files, the photo picker, the document picker for
// files and saves, the share sheet, and the app's appearance.

// errNoPasteboard is how tvOS, which has no pasteboard, refuses a clipboard write.
var errNoPasteboard = errors.New("UIPasteboard is unavailable on tvOS")

func generalPasteboard() objc.ID {
	if onTV() {
		return 0 // UIPasteboard is unavailable on tvOS.
	}
	return ffi.GetID(objc.ID(apple.Class("UIPasteboard")), sel("generalPasteboard"))
}

// pasteboardWrite is the text the app last put on the general pasteboard with ItemSetClipboard and the change count that left, so an expiry clears only that; on the main thread.
type pasteboardWrite struct {
	text  string
	count int
}

var generalWrite pasteboardWrite

// setClipboard answers an ItemSetClipboard. A sensitive write stays on this device, kept from Universal Clipboard (UIPasteboardOptionLocalOnly), and an expiring one carries its expiration (UIPasteboardOptionExpirationDate), which UIKit honors even once the app is suspended or gone.
func (w *pasteboardWrite) setClipboard(pb objc.ID, text string, sensitive bool, expire time.Duration) {
	if !sensitive && expire <= 0 {
		ffi.SendID(pb, sel("setString:"), apple.NSString(text))
	} else {
		item := ffi.GetIDOfIDID(objc.ID(apple.Class("NSDictionary")), sel("dictionaryWithObject:forKey:"), apple.NSString(text), apple.NSString("public.utf8-plain-text"))
		items := ffi.GetIDOfID(objc.ID(apple.Class("NSArray")), sel("arrayWithObject:"), item)
		options := ffi.GetID(objc.ID(apple.Class("NSMutableDictionary")), sel("dictionary"))
		if key := apple.Global(uikitPath, "UIPasteboardOptionLocalOnly"); sensitive && key != 0 {
			ffi.SendIDID(options, sel("setObject:forKey:"), ffi.GetIDOfBool(objc.ID(apple.Class("NSNumber")), sel("numberWithBool:"), true), key)
		}
		if key := apple.Global(uikitPath, "UIPasteboardOptionExpirationDate"); expire > 0 && key != 0 {
			ffi.SendIDID(options, sel("setObject:forKey:"), ffi.GetIDOfFloat(objc.ID(apple.Class("NSDate")), sel("dateWithTimeIntervalSinceNow:"), expire.Seconds()), key)
		}
		ffi.SendIDID(pb, sel("setItems:options:"), items, options)
	}
	*w = pasteboardWrite{text: text, count: ffi.GetInt(pb, sel("changeCount"))}
}

// clearClipboard answers an ItemClearClipboard: it empties the pasteboard if nothing changed it since setClipboard put text there.
func (w *pasteboardWrite) clearClipboard(pb objc.ID, text string) {
	if text == "" || w.text != text || w.count != ffi.GetInt(pb, sel("changeCount")) {
		return
	}
	ffi.SendID(pb, sel("setItems:"), ffi.GetID(objc.ID(apple.Class("NSArray")), sel("array")))
	*w = pasteboardWrite{}
}

// The pasteboard types of images, in the order a read prefers them.
var imageTypes = []string{"public.png", "public.jpeg", "public.heic", "public.tiff", "com.compuserve.gif"}

// setClipboardImage puts the image data encodes on the pasteboard as a
// PNG.
func setClipboardImage(data []byte) {
	pasteboard := generalPasteboard()
	if pasteboard == 0 {
		return
	}
	png, _, err := apple.PNG(data)
	if err != nil {
		return
	}
	ffi.SendIDID(pasteboard, sel("setData:forPasteboardType:"), apple.NSData(png), apple.NSString("public.png"))
}

var uiImagePNG func(image objc.ID) objc.ID

// readClipboard answers an ItemReadClipboard. Asking whether the
// pasteboard holds text or images reads nothing, so iOS shows no paste
// notice for it.
func (s *surface) readClipboard(it *driver.MountItem) {
	pb := generalPasteboard()
	ev := driver.Event{Kind: driver.EventClipboard, Count: it.Count}
	if pb == 0 {
		s.engine.Dispatch(ev)
		return
	}
	switch it.Clipboard {
	case driver.ClipboardReadText:
		ev.Text = apple.GoString(ffi.GetID(pb, sel("string")))
	case driver.ClipboardReadHasText:
		ev.Finished = ffi.GetBool(pb, sel("hasStrings"))
	case driver.ClipboardReadHasImage:
		ev.Finished = ffi.GetBool(pb, sel("hasImages"))
	case driver.ClipboardReadFiles:
		apple.ForEach(ffi.GetID(pb, sel("URLs")), func(u objc.ID) {
			if ffi.GetBool(u, sel("isFileURL")) {
				ev.URIs = append(ev.URIs, apple.GoString(ffi.GetID(u, sel("absoluteString"))))
			}
		})
	case driver.ClipboardReadImage:
		if !ffi.GetBool(pb, sel("hasImages")) {
			break
		}
		var data []byte
		for _, t := range imageTypes {
			if d := ffi.GetIDOfID(pb, sel("dataForPasteboardType:"), apple.NSString(t)); d != 0 {
				data = apple.Bytes(d)
				break
			}
		}
		if data == nil {
			if uiImagePNG == nil {
				lib, err := purego.Dlopen(uikitPath, purego.RTLD_NOW)
				if err == nil {
					purego.RegisterLibFunc(&uiImagePNG, lib, "UIImagePNGRepresentation")
				}
			}
			if img := ffi.GetID(pb, sel("image")); img != 0 && uiImagePNG != nil {
				data = apple.Bytes(uiImagePNG(img))
			}
		}
		id := it.Count
		go func() {
			ev := driver.Event{Kind: driver.EventClipboard, Count: id}
			ev.Data = driver.ReadClipboardImage(apple.PNG(data))
			s.engine.Dispatch(ev)
		}()
		return
	}
	s.engine.Dispatch(ev)
}

// notifyNotification carries out a notification's item through the notification center; the badge needs the permission, and before iOS 16 is the application's. On tvOS, the center supports badges only.
func (s *surface) notifyNotification(it *driver.MountItem) {
	switch it.Kind {
	case driver.ItemNotificationPermission, driver.ItemShowNotification, driver.ItemCloseNotification, driver.ItemBadge:
		dispatchIOSNotification(onTV(), it, iosNotificationBackend{
			permission: apple.NotificationPermission,
			show:       apple.ShowNotification,
			close:      apple.CloseNotification,
			badge: func(count uint32) {
				if !apple.SetCenterBadge(count) {
					ffi.SendInt(ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication")), sel("setApplicationIconBadgeNumber:"), int(count))
				}
			},
		}, s.engine.Dispatch)
	case driver.ItemTaskProgress:
		// iOS has no app-icon progress surface.
	}
}

// openURL opens u in the app that handles it and reports whether one did.
func (s *surface) openURL(u string, id uint32) {
	openSystemURL(u, func(ok bool) { s.engine.Dispatch(driver.Event{Kind: driver.EventOpenURL, Count: id, Finished: ok}) })
}

// openSystemURL opens u in the app that handles it and calls answer with whether one did.
func openSystemURL(u string, answer func(opened bool)) {
	nsURL := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("URLWithString:"), apple.NSString(u))
	if nsURL == 0 {
		answer(false)
		return
	}
	done := objcblock.New(func(_ objc.Block, ok bool) { answer(ok) })
	app := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
	opts := ffi.GetID(objc.ID(apple.Class("NSDictionary")), sel("dictionary"))
	ffi.SendIDIDBlock(app, sel("openURL:options:completionHandler:"), nsURL, opts, done)
	ffi.BlockRelease(done)
}

// openFile shows the apps that open f, under its name, for the user to
// choose one, from the root's center; none shows when no app opens its
// type.
func (s *surface) openFile(f driver.SharedFile, id uint32) {
	u := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(f.Path))
	if s.opening != 0 {
		ffi.SendBool(s.opening, sel("dismissMenuAnimated:"), false)
		ffi.Send(s.opening, selRelease)
	}
	s.opening = ffi.GetIDOfID(objc.ID(apple.Class("UIDocumentInteractionController")), sel("interactionControllerWithURL:"), u)
	ffi.Send(s.opening, sel("retain"))
	ffi.SendID(s.opening, sel("setName:"), apple.NSString(f.Name))
	b := ffi.GetRect(s.native, selBounds)
	shown := ffi.GetBoolOfRectIDBool(s.opening, sel("presentOpenInMenuFromRect:inView:animated:"), apple.Rect(b.Size.Width/2, b.Size.Height/2, 0, 0), s.native, true)
	s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Finished: shown})
}

// share presents UIActivityViewController for r's files, under their
// names, and text; on iPads it is a popover pointing at r.From.
func (s *surface) share(r driver.ShareRequest, id uint32) {
	items := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
	for _, f := range r.Files {
		path, err := f.Stage(filepath.Join(os.TempDir(), "nsgo-share"))
		if err != nil {
			s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Text: err.Error()})
			return
		}
		ffi.SendID(items, sel("addObject:"), ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(path)))
	}
	if r.Text != "" {
		ffi.SendID(items, sel("addObject:"), apple.NSString(r.Text))
	}
	ctrl := ffi.GetIDOfIDID(ffi.GetID(objc.ID(apple.Class("UIActivityViewController")), selAlloc), sel("initWithActivityItems:applicationActivities:"), items, objc.ID(0))
	defer ffi.Send(ctrl, selRelease)
	if pop := ffi.GetID(ctrl, sel("popoverPresentationController")); pop != 0 {
		from := r.From
		if from == (driver.Bounds{}) {
			b := ffi.GetRect(s.native, selBounds)
			from.Origin = driver.Point{X: driver.Points(b.Size.Width / 2), Y: driver.Points(b.Size.Height / 2)}
		}
		ffi.SendID(pop, sel("setSourceView:"), s.native)
		ffi.SendRect(pop, sel("setSourceRect:"), apple.Rect(float64(from.Origin.X), float64(from.Origin.Y),
			float64(from.Size.Width), float64(from.Size.Height)))
	}
	ffi.SendIDBoolID(s.topController(), sel("presentViewController:animated:completion:"), ctrl, true, objc.ID(0))
	s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Finished: true})
}

var (
	pickerOnce     sync.Once
	classPicker    objc.Class
	pickerRequests = map[objc.ID]pickRequest{}
)

type pickRequest struct {
	r  driver.PickRequest
	id uint32
}

// pickImages presents PHPickerViewController for the images r asks for;
// picking needs no permission. The picked images load and are prepared
// off the main thread, in the order picked.
func (s *surface) pickImages(r driver.PickRequest, id uint32) {
	if onTV() {
		s.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: id})
		return // PHPickerViewController is unavailable on tvOS.
	}
	pickerOnce.Do(func() {
		if _, err := purego.Dlopen("/System/Library/Frameworks/PhotosUI.framework/PhotosUI", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return
		}
		var protocols []*objc.Protocol
		if p := ffi.GetProtocol("PHPickerViewControllerDelegate"); p != nil {
			protocols = append(protocols, p)
		}
		classPicker = register("NsgoPickerDelegate", apple.Class("NSObject"), protocols, []objc.MethodDef{{
			Cmd: sel("picker:didFinishPicking:"),
			Fn: func(self objc.ID, _ objc.SEL, picker, results objc.ID) {
				ffi.SendBoolID(picker, sel("dismissViewControllerAnimated:completion:"), true, objc.ID(0))
				req, ok := pickerRequests[self]
				if !ok {
					return
				}
				delete(pickerRequests, self)
				defer ffi.Send(self, selRelease)
				s.picked(req, results)
			},
		}})
	})
	if classPicker == 0 {
		s.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: id})
		return
	}
	config := ffi.GetID(ffi.GetID(objc.ID(apple.Class("PHPickerConfiguration")), selAlloc), sel("init"))
	defer ffi.Send(config, selRelease)
	ffi.SendInt(config, sel("setSelectionLimit:"), max(r.Limit, 1))
	ffi.SendID(config, sel("setFilter:"), ffi.GetID(objc.ID(apple.Class("PHPickerFilter")), sel("imagesFilter")))
	if ffi.GetBoolOfSel(config, sel("respondsToSelector:"), sel("setSelection:")) {
		const ordered = 1
		ffi.SendInt(config, sel("setSelection:"), ordered)
	}
	picker := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("PHPickerViewController")), selAlloc), sel("initWithConfiguration:"), config)
	defer ffi.Send(picker, selRelease)
	delegate := ffi.GetID(objc.ID(classPicker), selNew)
	pickerRequests[delegate] = pickRequest{r, id}
	ffi.SendID(picker, sel("setDelegate:"), delegate)
	ffi.SendIDBoolID(s.topController(), sel("presentViewController:animated:completion:"), picker, true, objc.ID(0))
}

// picked loads the data of the picker's results and answers with them
// prepared as the request asks.
func (s *surface) picked(req pickRequest, results objc.ID) {
	var providers []objc.ID
	apple.ForEach(results, func(res objc.ID) {
		if len(providers) < max(req.r.Limit, 1) {
			providers = append(providers, ffi.GetID(res, sel("itemProvider")))
		}
	})
	files := make([]driver.PickedFile, len(providers))
	var wg sync.WaitGroup
	for i, p := range providers {
		files[i].Name = apple.GoString(ffi.GetID(p, sel("suggestedName")))
		wg.Add(1)
		done := objcblock.New(func(_ objc.Block, data, err objc.ID) {
			files[i].Data = apple.Bytes(data)
			wg.Done()
		})
		ffi.SendIDBlock(p, sel("loadDataRepresentationForTypeIdentifier:completionHandler:"), apple.NSString("public.image"), done)
		ffi.BlockRelease(done)
	}
	go func() {
		wg.Wait()
		var out []driver.PickedFile
		for _, f := range files {
			if len(f.Data) > 0 {
				out = append(out, apple.PreparePicked(req.r, f))
			}
		}
		s.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: req.id, Data: driver.FinishPick(req.r, out, nil)})
	}()
}

var (
	documentsOnce    sync.Once
	classDocuments   objc.Class
	documentRequests = map[objc.ID]documentRequest{}
)

// documentRequest is a pick or a save a document picker answers.
type documentRequest struct {
	id    uint32
	limit int
	// folders says the pick is of folders.
	folders bool
	// persist says a folder pick creates a security-scoped bookmark token.
	persist bool
	// staged is the directory of the file a save exports, removed once
	// the picker closed; "" for a pick.
	staged string
}

// presentDocuments presents a document picker for req, made by its
// initializer, whose delegate answers it.
func (s *surface) presentDocuments(picker objc.ID, req documentRequest) {
	documentsOnce.Do(func() {
		var protocols []*objc.Protocol
		if p := ffi.GetProtocol("UIDocumentPickerDelegate"); p != nil {
			protocols = append(protocols, p)
		}
		answer := func(self objc.ID, urls objc.ID) {
			req, ok := documentRequests[self]
			if !ok {
				return
			}
			delete(documentRequests, self)
			defer ffi.Send(self, selRelease)
			ev := driver.Event{Kind: driver.EventFiles, Count: req.id}
			if req.staged != "" {
				os.RemoveAll(req.staged)
				ev.Finished = urls != 0 && ffi.GetInt(urls, sel("count")) > 0
			} else if urls != 0 && req.folders {
				ev.Data = pickedFolders(urls, req.limit, req.persist)
			} else if urls != 0 {
				var files []driver.File
				apple.ForEach(urls, func(u objc.ID) {
					if len(files) < max(req.limit, 1) {
						files = append(files, driver.File{Path: apple.GoString(ffi.GetID(u, sel("path"))), Temporary: true})
					}
				})
				ev.Data = files
			}
			s.engine.Dispatch(ev)
		}
		classDocuments = register("NsgoDocumentPickerDelegate", apple.Class("NSObject"), protocols, []objc.MethodDef{{
			Cmd: sel("documentPicker:didPickDocumentsAtURLs:"),
			Fn:  func(self objc.ID, _ objc.SEL, _, urls objc.ID) { answer(self, urls) },
		}, {
			Cmd: sel("documentPickerWasCancelled:"),
			Fn:  func(self objc.ID, _ objc.SEL, _ objc.ID) { answer(self, 0) },
		}})
	})
	defer ffi.Send(picker, selRelease)
	delegate := ffi.GetID(objc.ID(classDocuments), selNew)
	documentRequests[delegate] = req
	ffi.SendID(picker, sel("setDelegate:"), delegate)
	ffi.SendIDBoolID(s.topController(), sel("presentViewController:animated:completion:"), picker, true, objc.ID(0))
}

// pickFiles presents UIDocumentPickerViewController for the files r
// offers, which copies the ones picked into the app's temporary
// directory; picking needs no permission.
func (s *surface) pickFiles(r driver.FilesRequest, id uint32) {
	picker := ffi.GetIDOfIDBool(ffi.GetID(objc.ID(apple.Class("UIDocumentPickerViewController")), selAlloc), sel("initForOpeningContentTypes:asCopy:"), apple.ContentTypes(r), true)
	ffi.SendBool(picker, sel("setAllowsMultipleSelection:"), r.Limit > 1)
	setDocumentStart(picker, r.Start)
	s.presentDocuments(picker, documentRequest{id: id, limit: r.Limit})
}

// pickDirectories presents UIDocumentPickerViewController for folders,
// which it opens where they are rather than copying them; picking needs
// no permission.
func (s *surface) pickDirectories(r driver.DirectoriesRequest, id uint32) {
	folder := ffi.GetIDOfID(apple.UTType(), sel("typeWithIdentifier:"), apple.NSString("public.folder"))
	types := ffi.GetIDOfID(objc.ID(apple.Class("NSArray")), sel("arrayWithObject:"), folder)
	picker := ffi.GetIDOfIDBool(ffi.GetID(objc.ID(apple.Class("UIDocumentPickerViewController")), selAlloc), sel("initForOpeningContentTypes:asCopy:"), types, false)
	ffi.SendBool(picker, sel("setAllowsMultipleSelection:"), r.Limit > 1)
	setDocumentStart(picker, r.Start)
	s.presentDocuments(picker, documentRequest{id: id, limit: r.Limit, folders: true, persist: r.Persist})
}

// setDocumentStart opens a document picker in start when it is a folder on disk, leaving UIKit's own folder otherwise.
func setDocumentStart(picker objc.ID, start string) {
	if start == "" {
		return
	}
	if info, err := os.Stat(start); err != nil || !info.IsDir() {
		return
	}
	url := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(start))
	if url != 0 {
		ffi.SendID(picker, sel("setDirectoryURL:"), url)
	}
}

// pickedFolders are the folders a document picker opened, at most limit.
// Each stays in its security scope while the app runs, so the app reads
// it by its path, as on the desktops. When persist is true, each folder
// also carries a security-scoped bookmark token for OpenDirectory and is
// tracked so ReleaseDirectory can end its security scope.
func pickedFolders(urls objc.ID, limit int, persist bool) []driver.Directory {
	var dirs []driver.Directory
	apple.ForEach(urls, func(u objc.ID) {
		if len(dirs) < max(limit, 1) {
			scoped := ffi.GetBool(u, sel("startAccessingSecurityScopedResource"))
			d := driver.Directory{Name: apple.GoString(ffi.GetID(u, sel("lastPathComponent"))), Path: apple.GoString(ffi.GetID(u, sel("path")))}
			if persist {
				if token, ok := apple.CreateDirectoryBookmark(u, false, true); ok {
					d.Token = token
					apple.TrackScopedDirectory(token, u, scoped)
				}
			}
			dirs = append(dirs, d)
		}
	})
	return dirs
}

// saveFile presents UIDocumentPickerViewController exporting a copy of
// the file r saves, under its name.
func (s *surface) saveFile(r driver.SaveRequest, id uint32) {
	if r.Preflight {
		s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Text: driver.NoSavePreflight})
		return
	}
	path, err := r.Stage(filepath.Join(os.TempDir(), "nsgo-save"))
	if err != nil {
		s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Text: err.Error()})
		return
	}
	urls := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
	ffi.SendID(urls, sel("addObject:"), ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(path)))
	picker := ffi.GetIDOfIDBool(ffi.GetID(objc.ID(apple.Class("UIDocumentPickerViewController")), selAlloc), sel("initForExportingURLs:asCopy:"), urls, true)
	setDocumentStart(picker, r.Start)
	s.presentDocuments(picker, documentRequest{id: id, staged: filepath.Dir(path)})
}

// setAppearance shows a standalone app's windows, one a scene, and the system views in them, in a, or in the system's appearance: the app forces one for all its scenes.
func setAppearance(a driver.Appearance) {
	for _, s := range scenes {
		s.appearance = a
		if s.window != 0 {
			ffi.SendInt(s.window, sel("setOverrideUserInterfaceStyle:"), uiStyle(a))
		}
	}
}

// uiStyle is UIKit's interface style of a, unspecified for the system's.
func uiStyle(a driver.Appearance) int {
	switch a {
	case driver.AppearanceLight:
		return 1
	case driver.AppearanceDark:
		return 2
	}
	return 0
}

// onMac reports whether the app is an iPhone or iPad app running on a
// Mac.
func onMac() bool {
	info := ffi.GetID(objc.ID(apple.Class("NSProcessInfo")), sel("processInfo"))
	return ffi.GetBoolOfSel(info, sel("respondsToSelector:"), sel("isiOSAppOnMac")) && ffi.GetBool(info, sel("isiOSAppOnMac"))
}
