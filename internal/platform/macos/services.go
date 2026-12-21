//go:build darwin && !ios

package macos

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/desktop/locales"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// The services AppKit performs: the clipboard's images and files,
// opening URLs and files, the photo and file pickers, the save panel,
// the share picker, context menus, the app's appearance and the
// window's frame and level.

func generalPasteboard() objc.ID {
	return ffi.GetID(objc.ID(apple.Class("NSPasteboard")), sel("generalPasteboard"))
}

// The pasteboard types of images, in the order a read prefers them.
var imageTypes = []string{"public.png", "public.tiff", "public.jpeg", "public.heic", "com.compuserve.gif"}

// setClipboardImage puts the image data encodes on the pasteboard as a
// PNG and a TIFF, which every Mac app reads.
func setClipboardImage(data []byte) {
	img := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSImage")), selAlloc), sel("initWithData:"), apple.NSData(data))
	if img == 0 {
		return
	}
	defer ffi.Send(img, selRelease)
	pb := generalPasteboard()
	ffi.Send(pb, sel("clearContents"))
	if png, _, err := apple.PNG(data); err == nil {
		ffi.SendIDID(pb, sel("setData:forType:"), apple.NSData(png), apple.NSString("public.png"))
	}
	if tiff := ffi.GetID(img, sel("TIFFRepresentation")); tiff != 0 {
		ffi.SendIDID(pb, sel("setData:forType:"), tiff, apple.NSString("public.tiff"))
	}
}

// availableType returns the first of types the pasteboard holds, "" for
// none, without reading its data.
func availableType(pb objc.ID, types []string) string {
	arr := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
	for _, t := range types {
		ffi.SendID(arr, sel("addObject:"), apple.NSString(t))
	}
	return apple.GoString(ffi.GetIDOfID(pb, sel("availableTypeFromArray:"), arr))
}

// readClipboard answers an ItemReadClipboard.
func (s *surface) readClipboard(it *driver.MountItem) {
	pb := generalPasteboard()
	ev := driver.Event{Kind: driver.EventClipboard, Count: it.Count}
	switch it.Clipboard {
	case driver.ClipboardReadText:
		ev.Text = apple.GoString(ffi.GetIDOfID(pb, sel("stringForType:"), apple.NSString(pasteboardText)))
	case driver.ClipboardReadHasText:
		ev.Finished = availableType(pb, []string{pasteboardText}) != ""
	case driver.ClipboardReadImage:
		if read, ok := clipboardReadImages.Get(); ok && read(s, pb, it.Count) {
			return
		}
	case driver.ClipboardReadHasImage:
		ev.Finished = len(fileURLs(pb)) == 0 && availableType(pb, imageTypes) != ""
	case driver.ClipboardReadFiles:
		ev.URIs = fileURLs(pb)
	case driver.ClipboardReadItems:
		items, err := readClipboardItems(pb)
		ev.Data = driver.ClipboardResult{Items: items, Err: err}
	case driver.ClipboardReadChangeCount:
		ev.Data = driver.ClipboardResult{ChangeCount: pasteboardChangeCount(pb)}
	case driver.ClipboardReadFormats:
		formats, err := clipboardFormats(pb)
		ev.Data = driver.ClipboardResult{Formats: formats, Err: err}
	}
	s.engine.Dispatch(ev)
}

// notify carries out a notification's item through the notification center. The badge is the Dock tile's and never touches the center: it needs no permission until the app uses notifications (apple.NotificationsUsed), after which macOS shows it only while the user allows the app's badges.
func (s *surface) notify(it *driver.MountItem) {
	e, id := s.engine, it.Count
	switch it.Kind {
	case driver.ItemNotificationPermission:
		apple.NotificationPermission(it.On, func(p int) {
			e.Dispatch(driver.Event{Kind: driver.EventNotification, Count: id, Index: p})
		})
	case driver.ItemShowNotification:
		apple.ShowNotification(*it.Notification(), func(shown bool) {
			e.Dispatch(driver.Event{Kind: driver.EventNotification, Count: id, Finished: shown})
		})
	case driver.ItemCloseNotification:
		apple.CloseNotification(it.Value)
	case driver.ItemBadge:
		label := objc.ID(0)
		if it.Count > 0 {
			label = apple.NSString(strconv.FormatUint(uint64(it.Count), 10))
		}
		ffi.SendID(ffi.GetID(ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication")), sel("dockTile")), sel("setBadgeLabel:"), label)
	case driver.ItemTaskProgress:
		setDockProgress(*it.Progress())
	}
}

func (s *surface) readClipboardImage(pb objc.ID, id uint32) bool {
	if len(fileURLs(pb)) > 0 {
		return false // a file's icon is no image of the user's
	}
	t := availableType(pb, imageTypes)
	if t == "" {
		return false
	}
	data := apple.Bytes(ffi.GetIDOfID(pb, sel("dataForType:"), apple.NSString(t)))
	// Converting is slow for photos: off the main thread.
	go func() {
		ev := driver.Event{Kind: driver.EventClipboard, Count: id}
		ev.Data = driver.ReadClipboardImage(apple.PNG(data))
		s.engine.Dispatch(ev)
	}()
	return true
}

// authSession carries out an auth session's request: ASWebAuthenticationSession for a callback scheme, else the default browser and a loopback redirect.
func (s *surface) authSession(id uint32, r driver.AuthRequest) {
	if r.Command == driver.AuthStart && r.Scheme == "" || r.Command != driver.AuthStart && s.loopback.Has(id) {
		open := func(u string, answer func(bool)) { answer(openSystemURL(u)) }
		s.loopback.Handle(id, r, open, locales.In(s.language).AuthSessionDone(), s.engine.Dispatch)
		return
	}
	apple.HandleAuthSession(id, r, func() objc.ID { return ffi.GetID(s.native, sel("window")) }, s.engine.Dispatch)
}

// openURL opens u with the app the system picks and reports whether one took it.
func (s *surface) openURL(u string, id uint32) {
	s.engine.Dispatch(driver.Event{Kind: driver.EventOpenURL, Count: id, Finished: openSystemURL(u)})
}

// lookUp shows AppKit's dictionary panel for text, as a three-finger tap does, its highlight drawn over at, a box in the surface's flipped view: AppKit draws the string from a baseline point, which goes at the box's bottom left.
func (s *surface) lookUp(text string, at driver.Bounds) {
	if strings.TrimSpace(text) == "" || s.native == 0 {
		return
	}
	attributed := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSAttributedString")), selAlloc), sel("initWithString:"), apple.NSString(text))
	defer ffi.Send(attributed, selRelease)
	ffi.SendIDPoint(s.native, sel("showDefinitionForAttributedString:atPoint:"), attributed, apple.CGPoint{X: float64(at.Origin.X), Y: float64(at.Origin.Y + at.Size.Height)})
}

// openSystemURL opens u with the app the system picks, reporting whether one took it.
func openSystemURL(u string) bool {
	nsURL := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("URLWithString:"), apple.NSString(u))
	if nsURL == 0 {
		return false
	}
	ws := ffi.GetID(objc.ID(apple.Class("NSWorkspace")), sel("sharedWorkspace"))
	return ffi.GetBoolOfID(ws, sel("openURL:"), nsURL)
}

// openFile opens f in the app Launch Services associates with it, and
// reports whether one did: none when no app opens its type.
func (s *surface) openFile(f driver.SharedFile, id uint32) {
	u := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(f.Path))
	ws := ffi.GetID(objc.ID(apple.Class("NSWorkspace")), sel("sharedWorkspace"))
	ev := driver.Event{Kind: driver.EventFiles, Count: id}
	if ffi.GetIDOfID(ws, sel("URLForApplicationToOpenURL:"), u) != 0 {
		ev.Finished = ffi.GetBoolOfID(ws, sel("openURL:"), u)
		if !ev.Finished {
			ev.Text = "macOS could not open " + f.Path
		}
	}
	s.engine.Dispatch(ev)
}

func (s *surface) revealFile(f driver.SharedFile, id uint32) {
	u := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(f.Path))
	urls := ffi.GetIDOfID(objc.ID(apple.Class("NSArray")), sel("arrayWithObject:"), u)
	ws := ffi.GetID(objc.ID(apple.Class("NSWorkspace")), sel("sharedWorkspace"))
	// activateFileViewerSelectingURLs: returns void, so it reports no failure.
	ffi.SendID(ws, sel("activateFileViewerSelectingURLs:"), urls)
	s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Finished: true})
}

func (s *surface) trashFile(f driver.SharedFile, id uint32) {
	u := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(f.Path))
	fm := ffi.GetID(objc.ID(apple.Class("NSFileManager")), sel("defaultManager"))
	var result, err objc.ID
	ok := ffi.GetBoolOfIDPtrPtr(fm, sel("trashItemAtURL:resultingItemURL:error:"), u, unsafe.Pointer(&result), unsafe.Pointer(&err))
	ev := driver.Event{Kind: driver.EventFiles, Count: id, Finished: ok}
	const featureUnsupported = 3328 // NSFeatureUnsupportedError: the volume has no Trash
	if ok {
		if result != 0 {
			ev.Data = apple.GoString(ffi.GetID(result, sel("path")))
		}
	} else if err == 0 {
		ev.Text = "macOS could not move " + f.Path + " to the Trash"
	} else if apple.GoString(ffi.GetID(err, sel("domain"))) == "NSCocoaErrorDomain" && ffi.GetInt(err, sel("code")) == featureUnsupported {
		ev.Text = driver.NoTrash
	} else {
		ev.Text = apple.GoString(ffi.GetID(err, sel("localizedDescription")))
	}
	s.engine.Dispatch(ev)
}

// share shows NSSharingServicePicker for r's files, under their names,
// and text, pointing at r.From.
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
	if s.sharing != 0 {
		ffi.Send(s.sharing, selRelease)
	}
	s.sharing = ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSSharingServicePicker")), selAlloc), sel("initWithItems:"), items)
	from := r.From
	if from == (driver.Bounds{}) {
		b := ffi.GetRect(s.native, sel("bounds"))
		from.Origin = driver.Point{X: driver.Points(b.Size.Width / 2), Y: driver.Points(b.Size.Height / 2)}
	}
	const edgeMaxY = 3 // NSRectEdgeMaxY: below, the view being flipped
	ffi.SendRectIDInt(s.sharing, sel("showRelativeToRect:ofView:preferredEdge:"), apple.Rect(float64(from.Origin.X), float64(from.Origin.Y), float64(from.Size.Width), float64(from.Size.Height)), s.native, edgeMaxY)
	s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Finished: true})
}

// pickImages shows an open panel for the images r asks for, then prepares the ones chosen off the main thread.
func (s *surface) pickImages(r driver.PickRequest, id uint32) {
	if s.test != nil && s.test.options.PickImages != nil {
		s.test.options.PickImages(r, func(files []driver.PickedFile) {
			s.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: id, Data: driver.FinishPick(r, files, nil)})
		})
		return
	}
	panel := ffi.GetID(objc.ID(apple.Class("NSOpenPanel")), sel("openPanel"))
	ffi.SendBool(panel, sel("setCanChooseFiles:"), true)
	ffi.SendBool(panel, sel("setCanChooseDirectories:"), false)
	ffi.SendBool(panel, sel("setAllowsMultipleSelection:"), r.Limit > 1)
	types := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
	if r.Format == driver.PickCompatible {
		// HEIC and the others become JPEG, so any image will do.
		ffi.SendID(types, sel("addObject:"), apple.NSString("public.image"))
	} else {
		for _, ext := range r.DialogExtensions() {
			ffi.SendID(types, sel("addObject:"), apple.NSString(ext))
		}
	}
	ffi.SendID(panel, sel("setAllowedFileTypes:"), types)
	ffi.Send(panel, sel("retain"))
	s.beginFilePanel(panel, func(response int) {
		defer ffi.Send(panel, selRelease)
		var paths []string
		if response == 1 { // NSModalResponseOK
			apple.ForEach(ffi.GetID(panel, sel("URLs")), func(u objc.ID) {
				paths = append(paths, apple.GoString(ffi.GetID(u, sel("path"))))
			})
		}
		go func() {
			var files []driver.PickedFile
			for _, p := range paths {
				if len(files) >= max(r.Limit, 1) {
					break
				}
				f, ok := driver.ReadPickedFile(p)
				if ok {
					if f.TooLarge == 0 {
						f = apple.PreparePicked(r, f)
					}
					files = append(files, f)
				}
			}
			s.engine.Dispatch(driver.Event{Kind: driver.EventPick, Count: id, Data: driver.FinishPick(r, files, nil)})
		}()
	})
}

// pickFiles shows an open panel for the files r offers and answers with their paths.
func (s *surface) pickFiles(r driver.FilesRequest, id uint32) {
	if s.test != nil && s.test.options.PickFiles != nil {
		s.test.options.PickFiles(r, func(files []driver.File) {
			s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Data: files})
		})
		return
	}
	panel := ffi.GetID(objc.ID(apple.Class("NSOpenPanel")), sel("openPanel"))
	ffi.SendBool(panel, sel("setCanChooseFiles:"), true)
	ffi.SendBool(panel, sel("setCanChooseDirectories:"), false)
	ffi.SendBool(panel, sel("setAllowsMultipleSelection:"), r.Limit > 1)
	ffi.SendID(panel, sel("setAllowedContentTypes:"), apple.ContentTypes(r))
	configureFilePanel(panel, r.Title, r.Button, r.Start)
	ffi.Send(panel, sel("retain"))
	s.beginFilePanel(panel, func(response int) {
		defer ffi.Send(panel, selRelease)
		var files []driver.File
		if response == 1 { // NSModalResponseOK
			apple.ForEach(ffi.GetID(panel, sel("URLs")), func(u objc.ID) {
				files = append(files, driver.File{Path: apple.GoString(ffi.GetID(u, sel("path")))})
			})
		}
		s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Data: files})
	})
}

// pickDirectories shows an open panel for folders and answers with their paths.
func (s *surface) pickDirectories(r driver.DirectoriesRequest, id uint32) {
	if s.test != nil && s.test.options.PickDirectories != nil {
		s.test.options.PickDirectories(r, func(dirs []driver.Directory) {
			s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Data: dirs})
		})
		return
	}
	panel := ffi.GetID(objc.ID(apple.Class("NSOpenPanel")), sel("openPanel"))
	ffi.SendBool(panel, sel("setCanChooseFiles:"), false)
	ffi.SendBool(panel, sel("setCanChooseDirectories:"), true)
	ffi.SendBool(panel, sel("setCanCreateDirectories:"), true)
	ffi.SendBool(panel, sel("setAllowsMultipleSelection:"), r.Limit > 1)
	configureFilePanel(panel, r.Title, r.Button, r.Start)
	ffi.Send(panel, sel("retain"))
	s.beginFilePanel(panel, func(response int) {
		defer ffi.Send(panel, selRelease)
		var dirs []driver.Directory
		if response == 1 { // NSModalResponseOK
			apple.ForEach(ffi.GetID(panel, sel("URLs")), func(u objc.ID) {
				d := driver.Directory{Path: apple.GoString(ffi.GetID(u, sel("path")))}
				if r.Persist {
					if token, ok := apple.CreateDirectoryBookmark(u, true, r.Write); ok {
						d.Token = token
					}
				}
				dirs = append(dirs, d)
			})
		}
		s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Data: dirs})
	})
}

// configureFilePanel gives an open or save panel its message, prompt and starting folder, with AppKit's defaults for absent or unusable hints.
func configureFilePanel(panel objc.ID, title, button, start string) {
	if title != "" {
		ffi.SendID(panel, sel("setMessage:"), apple.NSString(title))
	}
	if button != "" {
		ffi.SendID(panel, sel("setPrompt:"), apple.NSString(button))
	}
	if start != "" {
		if info, err := os.Stat(start); err == nil && info.IsDir() {
			url := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(start))
			if url != 0 {
				ffi.SendID(panel, sel("setDirectoryURL:"), url)
			}
		}
	}
}

// savePanel makes the panel for the file the save request suggests.
func savePanel(r driver.SaveRequest) objc.ID {
	panel := ffi.GetID(objc.ID(apple.Class("NSSavePanel")), sel("savePanel"))
	ffi.SendID(panel, sel("setNameFieldStringValue:"), apple.NSString(r.Name))
	ffi.SendBool(panel, sel("setCanCreateDirectories:"), true)
	configureFilePanel(panel, "", "", r.Start)
	if t := apple.SaveType(r.Name); t != 0 {
		types := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
		ffi.SendID(types, sel("addObject:"), t)
		ffi.SendID(panel, sel("setAllowedContentTypes:"), types)
		ffi.SendBool(panel, sel("setAllowsOtherFileTypes:"), true)
	}
	return panel
}

// saveFile shows a save panel for the file r suggests, then saves it where the user chose off the main thread.
func (s *surface) saveFile(r driver.SaveRequest, id uint32) {
	if s.test != nil && s.test.options.AnswerSave(r, id, &s.saves, s.engine.Dispatch) {
		return
	}
	panel := savePanel(r)
	ffi.Send(panel, sel("retain"))
	var preflight *savePanelPreflight
	var delegate objc.ID
	if r.Preflight {
		preflight = &savePanelPreflight{s: s, id: id}
		delegate = preflight.delegate(panel)
	}
	s.beginFilePanel(panel, func(response int) {
		defer ffi.Send(panel, selRelease)
		if delegate != 0 {
			ffi.SendID(panel, selSetDelegate, objc.ID(0))
			delete(savePanelDelegates, delegate)
			ffi.Send(delegate, selRelease)
		}
		if response != 1 {
			ev := driver.Event{Kind: driver.EventFiles, Count: id}
			if preflight != nil && preflight.refusal.Data != nil {
				ev = preflight.refusal
			}
			s.engine.Dispatch(ev)
			return
		}
		path := apple.GoString(ffi.GetID(ffi.GetID(panel, sel("URL")), sel("path")))
		if preflight != nil && path != "" && path == preflight.approved {
			go func() { s.engine.Dispatch(driver.SaveResult(r, id, path)) }()
		} else {
			go s.saves.Save(r, id, path, s.engine.Dispatch)
		}
	})
}

// schedulePopup runs fn on the main run loop after the batch. It goes through apple.OnMain rather than a run loop block of its own: the run loop detaches its pending blocks while it calls one out, so OnMain work queued behind a block that tracks a menu would wait for the menu to close.
func schedulePopup(fn func()) { apple.OnMain(fn) }

// drainNextPopups schedules any popups queued while another menu was tracking.
func (s *surface) drainNextPopups() {
	next := s.nextPopups
	s.nextPopups = nil
	for _, fn := range next {
		schedulePopup(fn)
	}
}

// popupMenu shows entries as a context menu at p in the root's points.
// AppKit tracks it in a loop of its own, so it opens from the main run loop
// after the batch, which keeps applying batches and main-thread work meanwhile.
func (s *surface) popupMenu(entries []driver.MenuEntry, p driver.Point, id uint32) {
	s.ensureMenuTarget()
	menu := s.submenu("", entries)
	s.directMenu(menu)
	// One menu at a time: the one tracking closes first.
	s.closePopup()
	s.popup = menu
	schedulePopup(func() { s.showPopup(menu, p, id) })
}

// showPopup tracks menu unless another replaced it, once the menu
// tracking before it has returned, then reports it closed.
func (s *surface) showPopup(menu objc.ID, p driver.Point, id uint32) {
	if s.tracking {
		s.nextPopups = append(s.nextPopups, func() { s.showPopup(menu, p, id) })
		return
	}
	if s.popup == menu && !finished {
		s.tracking = true
		ffi.SendIDPointID(menu, sel("popUpMenuPositioningItem:atLocation:inView:"), objc.ID(0), apple.CGPoint{X: float64(p.X), Y: float64(p.Y)}, s.native)
		s.tracking = false
	}
	if s.popup == menu {
		s.popup = 0
	}
	ffi.Send(menu, selRelease)
	// The chosen item's action is sent before the menu returns.
	s.engine.Dispatch(driver.Event{Kind: driver.EventMenuClosed, Count: id})
	s.drainNextPopups()
}

// closePopup closes the context menu that tracks, if any.
func (s *surface) closePopup() {
	if s.popup != 0 {
		ffi.Send(s.popup, sel("cancelTrackingWithoutAnimation"))
		s.popup = 0
	}
}

// setAppearance shows the app, AppKit's own chrome and the views it
// hosts in a, or in the system's appearance.
func setAppearance(a driver.Appearance) { ffi.SendID(nsApp(), sel("setAppearance:"), nsAppearance(a)) }

// applyAppearance shows the surface in the appearance the app forces:
// the whole app when it runs alone, else its view, in the one the host
// sets where the app forces none.
func (s *surface) applyAppearance() {
	if !s.embedded {
		setAppearance(s.appearance)
		return
	}
	if s.kind == driver.SurfaceTrayIcon {
		return
	}
	a := s.appearance
	if a == driver.AppearanceSystem {
		a = s.host
	}
	app := nsAppearance(a)
	ffi.SendID(s.native, selSetAppearance, app)
	for _, p := range overlayPanels {
		if p.s == s && p.panel != 0 {
			ffi.SendID(p.panel, selSetAppearance, app)
		}
	}
}

// nsAppearance is AppKit's appearance of a, nil for the system's.
func nsAppearance(a driver.Appearance) objc.ID {
	switch a {
	case driver.AppearanceLight:
		return ffi.GetIDOfID(objc.ID(apple.Class("NSAppearance")), sel("appearanceNamed:"), apple.NSString("NSAppearanceNameAqua"))
	case driver.AppearanceDark:
		return ffi.GetIDOfID(objc.ID(apple.Class("NSAppearance")), sel("appearanceNamed:"), apple.NSString("NSAppearanceNameDarkAqua"))
	}
	return 0
}

func nsApp() objc.ID {
	return ffi.GetID(objc.ID(apple.Class("NSApplication")), sel("sharedApplication"))
}

// setWindowFrame moves and sizes the window. f's corner is from the main
// screen's top left, y down, and AppKit's frames from its bottom left, y
// up, so the top edge stays where it is unless f moves it.
func (s *surface) setWindowFrame(f driver.WindowFrame) {
	w := s.window
	frame := ffi.GetRect(w, sel("frame"))
	top := frame.Origin.Y + frame.Size.Height
	if f.Width > 0 {
		frame.Size.Width = float64(f.Width)
	}
	if f.Height > 0 {
		frame.Size.Height = float64(f.Height)
	}
	if s.kind != driver.SurfacePanel {
		// AppKit limits only the user's resizes.
		content := ffi.GetRectOfRect(w, sel("contentRectForFrameRect:"), frame).Size
		size := driver.Size{Width: driver.Points(content.Width), Height: driver.Points(content.Height)}
		fit := s.constraints.Clamp(size)
		frame.Size.Width += float64(fit.Width - size.Width)
		frame.Size.Height += float64(fit.Height - size.Height)
	}
	if f.Move {
		screens := ffi.GetID(objc.ID(apple.Class("NSScreen")), sel("screens"))
		if ffi.GetUint(screens, sel("count")) > 0 {
			main := ffi.GetRect(ffi.GetIDOfUint(screens, sel("objectAtIndex:"), uint(0)), sel("frame"))
			top = main.Origin.Y + main.Size.Height - float64(f.Y)
			frame.Origin.X = main.Origin.X + float64(f.X)
		}
	}
	frame.Origin.Y = top - frame.Size.Height
	if s.kind == driver.SurfacePanel {
		if f.Move {
			s.panelFramed = true
			s.anchor, s.anchorBounds, s.placement, s.align = 0, driver.Bounds{}, driver.WindowPlaceDefault, driver.WindowAlignCenter
		}
		s.setPanelFrame(frame, f.Animated, time.Now())
		return
	}
	ffi.SendRectBoolBool(w, sel("setFrame:display:animate:"), frame, true, f.Animated)
}

// windowFrame returns the window's frame from the main screen's top left,
// as setWindowFrame takes it.
func (s *surface) windowFrame() driver.WindowFrame {
	if s.embedded || s.window == 0 {
		return driver.WindowFrame{}
	}
	return screenWindowFrame(s.window)
}

// screenWindowFrame converts a native window's frame to the same desktop
// points as displays, including the status item's button window.
func screenWindowFrame(window objc.ID) driver.WindowFrame {
	if window == 0 {
		return driver.WindowFrame{}
	}
	frame := ffi.GetRect(window, sel("frame"))
	screens := screenFrames("frame")
	if len(screens) == 0 {
		return driver.WindowFrame{}
	}
	main := screens[0]
	return driver.WindowFrame{X: driver.Points(frame.Origin.X - main.Origin.X),
		Y: driver.Points(main.Origin.Y + main.Size.Height - frame.Origin.Y - frame.Size.Height), Move: true,
		Width: driver.Points(frame.Size.Width), Height: driver.Points(frame.Size.Height)}
}

// screenFrames returns each screen's rectangle named by selector, the
// main screen first, in AppKit's coordinates.
func screenFrames(selector string) []apple.CGRect {
	screens := ffi.GetID(objc.ID(apple.Class("NSScreen")), sel("screens"))
	frames := make([]apple.CGRect, ffi.GetUint(screens, sel("count")))
	for i := range frames {
		frames[i] = ffi.GetRect(ffi.GetIDOfUint(screens, sel("objectAtIndex:"), uint(i)), sel(selector))
	}
	return frames
}

// displays returns AppKit's screens in the coordinate space used by WindowFrame: the primary screen's top left, with y growing down. The primary screen is the first of screens, the one with the menu bar; mainScreen is the one with the key window, which moves.
func displays() []driver.DisplayInfo {
	infos, _ := displaySnapshot(0)
	return infos
}

func displaySnapshot(current objc.ID) ([]driver.DisplayInfo, string) {
	screens := ffi.GetID(objc.ID(apple.Class("NSScreen")), sel("screens"))
	count := ffi.GetUint(screens, sel("count"))
	if count == 0 {
		return nil, ""
	}
	primary := ffi.GetIDOfUint(screens, sel("objectAtIndex:"), uint(0))
	primaryFrame := ffi.GetRect(primary, sel("frame"))
	top := primaryFrame.Origin.Y + primaryFrame.Size.Height
	out := make([]driver.DisplayInfo, 0, count)
	currentID := ""
	currentNumber := screenNumber(current)
	for i := range count {
		screen := ffi.GetIDOfUint(screens, sel("objectAtIndex:"), i)
		frame := ffi.GetRect(screen, sel("frame"))
		visible := ffi.GetRect(screen, sel("visibleFrame"))
		number := screenNumber(screen)
		id := strconv.FormatUint(uint64(number), 10)
		if number == 0 {
			id = strconv.FormatUint(uint64(i), 10)
		}
		if screen == current || number != 0 && number == currentNumber {
			currentID = id
		}
		rate, maximum := displayRates(screen, number)
		hdr, hdrSupported, hdrHeadroom := screenHDR(screen)
		point := func(r apple.CGRect) driver.Bounds {
			return driver.Bounds{Origin: driver.Point{X: driver.Points(r.Origin.X - primaryFrame.Origin.X), Y: driver.Points(top - r.Origin.Y - r.Size.Height)}, Size: driver.Size{Width: driver.Points(r.Size.Width), Height: driver.Points(r.Size.Height)}}
		}
		out = append(out, driver.DisplayInfo{
			ID: id, Frame: point(frame), VisibleFrame: point(visible),
			Scale: float32(ffi.GetFloat(screen, sel("backingScaleFactor"))), Main: screen == primary,
			RefreshRate: rate, MaxRefreshRate: maximum,
			HDR: hdr, HDRSupported: hdrSupported, HDRHeadroom: hdrHeadroom,
		})
	}
	return out, currentID
}

func screenWideColor(screen objc.ID) bool {
	if screen == 0 {
		return false
	}
	const nsDisplayGamutP3 = 2
	if ffi.GetBoolOfSel(screen, sel("respondsToSelector:"), sel("canRepresentDisplayGamut:")) {
		return ffi.GetBoolOfInt(screen, sel("canRepresentDisplayGamut:"), int(nsDisplayGamutP3))
	}
	return false
}

func screenHDR(screen objc.ID) (hdr, supported bool, headroom float32) {
	if screen == 0 {
		return false, false, 0
	}
	var cur, pot float64
	if ffi.GetBoolOfSel(screen, sel("respondsToSelector:"), sel("maximumExtendedDynamicRangeColorComponentValue")) {
		cur = ffi.GetFloat(screen, sel("maximumExtendedDynamicRangeColorComponentValue"))
	}
	if ffi.GetBoolOfSel(screen, sel("respondsToSelector:"), sel("maximumPotentialExtendedDynamicRangeColorComponentValue")) {
		pot = ffi.GetFloat(screen, sel("maximumPotentialExtendedDynamicRangeColorComponentValue"))
	}
	if cur > 0 {
		headroom = float32(cur)
	}
	hdr = cur > 1.0
	supported = pot > 1.0 || hdr
	return hdr, supported, headroom
}

func screenNumber(screen objc.ID) uint32 {
	number := ffi.GetIDOfID(ffi.GetID(screen, sel("deviceDescription")), sel("objectForKey:"), apple.NSString("NSScreenNumber"))
	return uint32(ffi.GetUint(number, sel("unsignedIntValue")))
}

func screenDisplayID(screen objc.ID, index uint) string {
	description := ffi.GetID(screen, sel("deviceDescription"))
	number := ffi.GetIDOfID(description, sel("objectForKey:"), apple.NSString("NSScreenNumber"))
	if number == 0 {
		return strconv.FormatUint(uint64(index), 10)
	}
	return strconv.FormatUint(uint64(ffi.GetUint(number, sel("unsignedLongLongValue"))), 10)
}

// usableScreens returns what the screens leave windows, past the menu bar
// and the Dock, from the main screen's top left, y down.
func usableScreens() []driver.Bounds {
	frames := screenFrames("visibleFrame")
	screens := make([]driver.Bounds, len(frames))
	if len(frames) == 0 {
		return screens
	}
	main := screenFrames("frame")[0]
	top := main.Origin.Y + main.Size.Height
	for i, f := range frames {
		screens[i] = driver.Bounds{
			Origin: driver.Point{X: driver.Points(f.Origin.X - main.Origin.X), Y: driver.Points(top - f.Origin.Y - f.Size.Height)},
			Size:   driver.Size{Width: driver.Points(f.Size.Width), Height: driver.Points(f.Size.Height)},
		}
	}
	return screens
}

// The window levels and the collection behaviors of applySpaces.
const (
	levelNormal, levelFloating = 0, 3
	levelScreenSaver           = 1000 // NSScreenSaverWindowLevel, above NSPopUpMenuWindowLevel (101)
	desktopIconLevelKey        = 18   // kCGDesktopIconWindowLevelKey
	joinAllSpaces              = 1 << 0
	moveToActiveSpace          = 1 << 1
	stationary                 = 1 << 4
	ignoresCycle               = 1 << 6
)

var cgWindowLevelForKey func(key int32) int32

// setLevel puts the window at level, on the spaces applySpaces keeps it on.
func (s *surface) setLevel(level driver.WindowLevel) {
	w := s.window
	switch level {
	case driver.WindowLevelFloating:
		ffi.SendInt(w, sel("setLevel:"), levelFloating)
	case driver.WindowLevelScreenSaver:
		ffi.SendInt(w, sel("setLevel:"), levelScreenSaver)
	case driver.WindowLevelDesktop:
		if cgWindowLevelForKey == nil {
			cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW)
			if err != nil {
				return
			}
			purego.RegisterLibFunc(&cgWindowLevelForKey, cg, "CGWindowLevelForKey")
		}
		ffi.SendInt(w, sel("setLevel:"), int(cgWindowLevelForKey(desktopIconLevelKey)))
	default:
		ffi.SendInt(w, sel("setLevel:"), levelNormal)
	}
	s.level = level
	s.applySpaces()
}

// setWorkspaces puts the window on every space or on one (desktop.SetWindowWorkspaces).
func (s *surface) setWorkspaces(ws driver.WindowWorkspaces) {
	s.workspaces = ws
	s.applySpaces()
}

// applySpaces sets the window's collection behavior from its level, workspaces and constraints together, so that none undoes another. The desktop's level keeps it on every space, out of Mission Control and Cmd-`, as desktop widgets are. Every workspace puts a window at any other level on every space and over other apps' full screen spaces as an auxiliary window, out of Cmd-`. NoMaximize keeps any other window from full screen, which an auxiliary one never enters. Any other window of the app's own is marked fullScreenPrimary so it can enter full screen whether or not the app shows in the Dock.
func (s *surface) applySpaces() {
	w := s.window
	if w == 0 {
		return
	}
	behavior := ffi.GetUint(w, sel("collectionBehavior")) &^
		(joinAllSpaces | stationary | ignoresCycle | fullScreenAuxiliary | fullScreenNone)
	switch {
	case s.level == driver.WindowLevelDesktop:
		behavior |= joinAllSpaces | stationary | ignoresCycle
	case s.workspaces == driver.WindowWorkspacesAll:
		behavior |= joinAllSpaces | fullScreenAuxiliary | ignoresCycle
	}
	if behavior&joinAllSpaces != 0 {
		// AppKit refuses a window that both joins every space and moves to the active one.
		behavior &^= moveToActiveSpace
	}
	if s.constraints.NoMaximize && behavior&fullScreenAuxiliary == 0 {
		behavior |= fullScreenNone
	}
	if s.childAttached {
		behavior = behavior&^fullScreenNone | fullScreenAuxiliary
	}
	switch {
	case behavior&(joinAllSpaces|fullScreenAuxiliary|fullScreenNone) != 0:
		behavior &^= fullScreenPrimary
	case s.ownWindow():
		// AppKit only lets an accessory app's window enter full screen as an explicit primary; setting it on every eligible window keeps full screen working after HideDock or a runtime setDock(false).
		behavior |= fullScreenPrimary
	}
	if s.skipTaskbar {
		// SkipTaskbar keeps the window out of Cmd-` cycling too.
		behavior |= ignoresCycle
	}
	ffi.SendUint(w, sel("setCollectionBehavior:"), behavior)
}

// orderFront shows the window, restored when minimized or the app was
// hidden, at the front of its level, and activates the app.
func (s *surface) orderFront() {
	if !s.showChildWindow() {
		return
	}
	defer s.syncChildWindows()
	w := s.window
	if ffi.GetBool(w, sel("isMiniaturized")) {
		ffi.SendID(w, sel("deminiaturize:"), objc.ID(0))
	}
	if s.test != nil {
		// In front, as a user sees it, but without taking the keyboard from the app the user works in.
		ffi.Send(w, sel("orderFrontRegardless"))
		ffi.Send(w, sel("makeKeyWindow"))
		s.refresh()
		return
	}
	ffi.SendID(nsApp(), sel("unhide:"), objc.ID(0))
	activateApp()
	ffi.SendID(w, sel("makeKeyAndOrderFront:"), objc.ID(0))
}

// osVersion returns macOS's version.
func osVersion() driver.OSVersion { return apple.OSVersion() }

// pickScreenColor shows the system's color sampler, answering id.
func (s *surface) pickScreenColor(id uint32) {
	sampler := ffi.GetID(ffi.GetID(objc.ID(apple.Class("NSColorSampler")), sel("alloc")), sel("init"))
	done := objcblock.New(func(_ objc.Block, color objc.ID) {
		defer ffi.Send(sampler, selRelease)
		if color == 0 {
			s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id})
			return
		}
		srgb := ffi.GetID(objc.ID(apple.Class("NSColorSpace")), sel("sRGBColorSpace"))
		c := ffi.GetIDOfID(color, sel("colorUsingColorSpace:"), srgb)
		part := func(name string) uint32 {
			v := ffi.GetFloat(c, sel(name))
			return uint32(max(min(v, 1), 0)*255 + 0.5)
		}
		packed := part("redComponent")<<24 | part("greenComponent")<<16 | part("blueComponent")<<8 | part("alphaComponent")
		s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Finished: true, Data: driver.Color(packed)})
	})
	ffi.SendBlock(sampler, sel("showSamplerWithSelectionHandler:"), done)
	ffi.BlockRelease(done)
}

// cursorPoint maps AppKit's location to the same primary-screen coordinates
// as displays and the anchor accepted by Window.ShowAt.
func cursorPoint() (driver.Point, bool) {
	screens := ffi.GetID(objc.ID(apple.Class("NSScreen")), sel("screens"))
	if ffi.GetUint(screens, sel("count")) == 0 {
		return driver.Point{}, false
	}
	primary := ffi.GetRect(ffi.GetIDOfUint(screens, sel("objectAtIndex:"), uint(0)), sel("frame"))
	mouse := ffi.GetPoint(objc.ID(apple.Class("NSEvent")), sel("mouseLocation"))
	return driver.Point{
		X: driver.Points(mouse.X - primary.Origin.X),
		Y: driver.Points(primary.Origin.Y + primary.Size.Height - mouse.Y),
	}, true
}
