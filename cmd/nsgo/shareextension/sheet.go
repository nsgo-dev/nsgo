//go:build ios

package shareextension

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
	"github.com/nsgo-dev/nsgo/internal/platform/shareinbox"
)

const uikitPath = "/System/Library/Frameworks/UIKit.framework/UIKit"

var uikit = sync.OnceValue(func() uintptr {
	lib, err := purego.Dlopen(uikitPath, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		panic(err)
	}
	if !ffi.LoadUIKit() {
		panic(errors.New("shareextension: cannot load UIKit"))
	}
	return lib
})

// symbol is the value of UIKit's global variable name, as a font's text style, which is a pointer the size of T.
func symbol[T any](name string) T {
	addr, err := purego.Dlsym(uikit(), name)
	if err != nil {
		panic(err)
	}
	return **(**T)(unsafe.Pointer(&addr))
}

// localized is the extension's word key in the language UIKit picked for its bundle from the user's, which nsgo build writes into each .lproj's Localizable.strings from mobile/locales and the app's catalogs.
func localized(key string) objc.ID {
	return ffi.GetIDOfIDIDID(ffi.GetID(objc.ID(ffi.GetClass("NSBundle")), sel("mainBundle")), sel("localizedStringForKey:value:table:"), ns(key), objc.ID(0), objc.ID(0))
}

// sheet is what the extension shows while it receives a share: the app's icon and name over a spinner, then whether the share was saved, with a button that closes it.
type sheet struct {
	spinner, message, button objc.ID
}

// newSheet lays the sheet out in the controller's view: a card in the middle of a clear view, so the host's share sheet shows around it rather than a page of the extension's own.
func newSheet(controller objc.ID) *sheet {
	view := ffi.GetID(controller, sel("view"))
	ffi.SendID(view, sel("setBackgroundColor:"), ffi.GetID(objc.ID(ffi.GetClass("UIColor")), sel("clearColor")))
	card := ffi.GetID(objc.ID(ffi.GetClass("UIView")), sel("new"))
	ffi.SendID(card, sel("setBackgroundColor:"), ffi.GetID(objc.ID(ffi.GetClass("UIColor")), sel("secondarySystemGroupedBackgroundColor")))
	ffi.SendFloat(ffi.GetID(card, sel("layer")), sel("setCornerRadius:"), float64(20))
	ffi.SendID(ffi.GetID(card, sel("layer")), sel("setCornerCurve:"), ns("continuous"))
	ffi.SendBool(card, sel("setTranslatesAutoresizingMaskIntoConstraints:"), false)
	ffi.SendID(view, sel("addSubview:"), card)
	ffi.Send(card, sel("release"))

	stack := ffi.GetID(objc.ID(ffi.GetClass("UIStackView")), sel("new"))
	ffi.SendInt(stack, sel("setAxis:"), int(1))      // UILayoutConstraintAxisVertical
	ffi.SendInt(stack, sel("setAlignment:"), int(3)) // UIStackViewAlignmentCenter
	ffi.SendFloat(stack, sel("setSpacing:"), float64(12))
	ffi.SendBool(stack, sel("setTranslatesAutoresizingMaskIntoConstraints:"), false)
	ffi.SendID(card, sel("addSubview:"), stack)
	ffi.Send(stack, sel("release"))

	if image := appIcon(); image != 0 {
		icon := ffi.GetIDOfID(ffi.GetID(objc.ID(ffi.GetClass("UIImageView")), sel("alloc")), sel("initWithImage:"), image)
		ffi.SendBool(icon, sel("setTranslatesAutoresizingMaskIntoConstraints:"), false)
		ffi.SendFloat(ffi.GetID(icon, sel("layer")), sel("setCornerRadius:"), float64(14))
		ffi.SendID(ffi.GetID(icon, sel("layer")), sel("setCornerCurve:"), ns("continuous"))
		ffi.SendBool(icon, sel("setClipsToBounds:"), true)
		for _, anchor := range []string{"widthAnchor", "heightAnchor"} {
			ffi.SendBool(ffi.GetIDOfFloat(ffi.GetID(icon, sel(anchor)), sel("constraintEqualToConstant:"), float64(64)), sel("setActive:"), true)
		}
		ffi.SendID(stack, sel("addArrangedSubview:"), icon)
		ffi.Send(icon, sel("release"))
	}
	name := label("UIFontTextStyleHeadline", "labelColor")
	ffi.SendID(name, sel("setText:"), localized("appName"))
	ffi.SendUint(name, sel("setAccessibilityTraits:"), uint(symbol[uint64]("UIAccessibilityTraitHeader")))
	ffi.SendID(stack, sel("addArrangedSubview:"), name)
	ffi.Send(name, sel("release"))

	s := &sheet{}
	s.spinner = ffi.GetIDOfInt(ffi.GetID(objc.ID(ffi.GetClass("UIActivityIndicatorView")), sel("alloc")), sel("initWithActivityIndicatorStyle:"), int(100)) // UIActivityIndicatorViewStyleMedium
	ffi.Send(s.spinner, sel("startAnimating"))
	ffi.SendID(stack, sel("addArrangedSubview:"), s.spinner)
	ffi.Send(s.spinner, sel("release"))
	s.message = label("UIFontTextStyleSubheadline", "secondaryLabelColor")
	ffi.SendBool(s.message, sel("setHidden:"), true)
	ffi.SendID(stack, sel("addArrangedSubview:"), s.message)
	ffi.Send(s.message, sel("release"))
	s.button = ffi.GetIDOfInt(objc.ID(ffi.GetClass("UIButton")), sel("buttonWithType:"), int(1)) // UIButtonTypeSystem
	ffi.SendIDUint(s.button, sel("setTitle:forState:"), localized("shareCancel"), uint(0))
	ffi.SendID(ffi.GetID(s.button, sel("titleLabel")), sel("setFont:"), ffi.GetIDOfID(objc.ID(ffi.GetClass("UIFont")), sel("preferredFontForTextStyle:"), symbol[objc.ID]("UIFontTextStyleBody")))
	ffi.SendBool(ffi.GetID(s.button, sel("titleLabel")), sel("setAdjustsFontForContentSizeCategory:"), true)
	ffi.SendIDSelUint(s.button, sel("addTarget:action:forControlEvents:"), controller, sel("nsgoClose:"), uint(1<<6)) // UIControlEventTouchUpInside
	ffi.SendID(stack, sel("addArrangedSubview:"), s.button)

	margins := ffi.GetID(view, sel("layoutMarginsGuide"))
	width := ffi.GetIDOfFloat(ffi.GetID(card, sel("widthAnchor")), sel("constraintEqualToConstant:"), float64(320))
	ffi.SendFloat32(width, sel("setPriority:"), float32(750)) // UILayoutPriorityDefaultHigh: narrower on a narrow screen
	for _, c := range []objc.ID{
		ffi.GetIDOfID(ffi.GetID(card, sel("centerXAnchor")), sel("constraintEqualToAnchor:"), ffi.GetID(view, sel("centerXAnchor"))),
		ffi.GetIDOfID(ffi.GetID(card, sel("centerYAnchor")), sel("constraintEqualToAnchor:"), ffi.GetID(view, sel("centerYAnchor"))),
		ffi.GetIDOfID(ffi.GetID(card, sel("leadingAnchor")), sel("constraintGreaterThanOrEqualToAnchor:"), ffi.GetID(margins, sel("leadingAnchor"))),
		ffi.GetIDOfID(ffi.GetID(card, sel("topAnchor")), sel("constraintGreaterThanOrEqualToAnchor:"), ffi.GetID(margins, sel("topAnchor"))),
		width,
		ffi.GetIDOfIDFloat(ffi.GetID(stack, sel("topAnchor")), sel("constraintEqualToAnchor:constant:"), ffi.GetID(card, sel("topAnchor")), float64(24)),
		ffi.GetIDOfIDFloat(ffi.GetID(stack, sel("bottomAnchor")), sel("constraintEqualToAnchor:constant:"), ffi.GetID(card, sel("bottomAnchor")), float64(-16)),
		ffi.GetIDOfIDFloat(ffi.GetID(stack, sel("leadingAnchor")), sel("constraintEqualToAnchor:constant:"), ffi.GetID(card, sel("leadingAnchor")), float64(20)),
		ffi.GetIDOfIDFloat(ffi.GetID(stack, sel("trailingAnchor")), sel("constraintEqualToAnchor:constant:"), ffi.GetID(card, sel("trailingAnchor")), float64(-20)),
		ffi.GetIDOfID(ffi.GetID(s.message, sel("widthAnchor")), sel("constraintEqualToAnchor:"), ffi.GetID(stack, sel("widthAnchor"))),
		ffi.GetIDOfID(ffi.GetID(name, sel("widthAnchor")), sel("constraintEqualToAnchor:"), ffi.GetID(stack, sel("widthAnchor"))),
	} {
		ffi.SendBool(c, sel("setActive:"), true)
	}
	return s
}

func label(style, color string) objc.ID {
	l := ffi.GetID(objc.ID(ffi.GetClass("UILabel")), sel("new"))
	ffi.SendID(l, sel("setFont:"), ffi.GetIDOfID(objc.ID(ffi.GetClass("UIFont")), sel("preferredFontForTextStyle:"), symbol[objc.ID](style)))
	ffi.SendBool(l, sel("setAdjustsFontForContentSizeCategory:"), true)
	ffi.SendID(l, sel("setTextColor:"), ffi.GetID(objc.ID(ffi.GetClass("UIColor")), sel(color)))
	ffi.SendInt(l, sel("setTextAlignment:"), int(1)) // NSTextAlignmentCenter
	ffi.SendInt(l, sel("setNumberOfLines:"), int(0))
	return l
}

// appIcon is the containing app's icon, which its bundle two directories up names in CFBundleIcons, or 0.
func appIcon() objc.ID {
	url := ffi.GetID(ffi.GetID(ffi.GetID(ffi.GetID(objc.ID(ffi.GetClass("NSBundle")), sel("mainBundle")), sel("bundleURL")), sel("URLByDeletingLastPathComponent")), sel("URLByDeletingLastPathComponent"))
	app := ffi.GetIDOfID(objc.ID(ffi.GetClass("NSBundle")), sel("bundleWithURL:"), url)
	if app == 0 {
		return 0
	}
	primary := ffi.GetIDOfID(ffi.GetIDOfID(app, sel("objectForInfoDictionaryKey:"), ns("CFBundleIcons")), sel("objectForKey:"), ns("CFBundlePrimaryIcon"))
	if primary == 0 {
		return 0
	}
	var names []objc.ID
	if files := ffi.GetIDOfID(primary, sel("objectForKey:"), ns("CFBundleIconFiles")); files != 0 {
		// The last file is the largest.
		for i := ffi.GetUint(files, sel("count")); i > 0; i-- {
			names = append(names, ffi.GetIDOfUint(files, sel("objectAtIndex:"), i-1))
		}
	}
	if name := ffi.GetIDOfID(primary, sel("objectForKey:"), ns("CFBundleIconName")); name != 0 {
		names = append(names, name)
	}
	for _, name := range names {
		if image := ffi.GetIDOfIDIDID(objc.ID(ffi.GetClass("UIImage")), sel("imageNamed:inBundle:compatibleWithTraitCollection:"), name, app, objc.ID(0)); image != 0 {
			return image
		}
	}
	return 0
}

// show replaces the spinner with the import's result and the Cancel button with Done, and says the result to VoiceOver.
func (s *sheet) show(err error) {
	key := "shareSaved"
	switch {
	case err == nil:
	case errors.Is(err, shareinbox.ErrTooLarge):
		key = "shareTooLarge"
	default:
		key = "shareFailed"
	}
	onMain(func() {
		text := localized(key)
		ffi.Send(s.spinner, sel("stopAnimating"))
		ffi.SendBool(s.spinner, sel("setHidden:"), true)
		ffi.SendID(s.message, sel("setText:"), text)
		ffi.SendBool(s.message, sel("setHidden:"), false)
		ffi.SendIDUint(s.button, sel("setTitle:forState:"), localized("shareDone"), uint(0))
		ffi.UIAccessibilityPostNotification(symbol[uint32]("UIAccessibilityAnnouncementNotification"), text)
	})
}

// onMain runs fn on UIKit's main operation queue.
func onMain(fn func()) {
	block := objcblock.New(func(objc.Block) { fn() })
	ffi.SendBlock(ffi.GetID(objc.ID(ffi.GetClass("NSOperationQueue")), sel("mainQueue")), sel("addOperationWithBlock:"), block)
	ffi.BlockRelease(block)
}
