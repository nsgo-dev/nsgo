//go:build ios

package ios

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func keyCommandMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("keyCommands"), Fn: responderKeyCommands},
		{Cmd: sel("nsgoKeyCommand:"), Fn: invokeKeyCommand},
	}
}

func responderKeyCommands(self objc.ID, cmd objc.SEL) objc.ID {
	inherited := apple.SuperGetID(self, cmd)
	s := pressSurface(self)
	if s == nil || onTV() {
		return inherited
	}
	keys := s.availableKeyCommands()
	if len(keys) == 0 {
		return inherited
	}
	commands := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
	if inherited != 0 {
		ffi.SendID(commands, sel("addObjectsFromArray:"), inherited)
	}
	for _, b := range keys {
		if command := makeKeyCommand(b); command != 0 {
			ffi.SendID(commands, sel("addObject:"), command)
		}
	}
	return commands
}

func (s *surface) availableKeyCommands() []driver.KeyBinding {
	return driver.KeyCommands(s.keys, s.focusKeyUse(), func(key string) []string {
		name, flags := commandParts(key)
		if keyInputNames[name] == "" && literalCommandInput(name) == "" {
			return nil
		}
		return apple.KeyNames(name, flags)
	})
}

func commandParts(key string) (name string, flags uint) {
	modifiers, name := driver.SplitKeyStroke(key)
	for _, mod := range modifiers {
		switch mod {
		case "shift":
			flags |= 1 << 17
		case "ctrl":
			flags |= 1 << 18
		case "alt":
			flags |= 1 << 19
		case "mod", "meta":
			flags |= 1 << 20
		}
	}
	return name, flags
}

var keyInputNames = map[string]string{
	"up": "UpArrow", "down": "DownArrow", "left": "LeftArrow", "right": "RightArrow",
	"escape": "Escape", "pageup": "PageUp", "pagedown": "PageDown", "home": "Home", "end": "End",
	"delete": "Delete", "f1": "F1", "f2": "F2", "f3": "F3", "f4": "F4", "f5": "F5", "f6": "F6",
	"f7": "F7", "f8": "F8", "f9": "F9", "f10": "F10", "f11": "F11", "f12": "F12",
}

func literalCommandInput(name string) string {
	switch name {
	case "enter":
		return "\r"
	case "tab":
		return "\t"
	case "space":
		return " "
	case "backspace":
		return "\b"
	default:
		if utf8.RuneCountInString(name) == 1 {
			return name
		}
		return ""
	}
}

// UIKit's special input strings are constant objects.
var keyInputs = map[string]objc.ID{}

func commandInput(name string) objc.ID {
	if symbol := keyInputNames[name]; symbol != "" {
		if input, ok := keyInputs[name]; ok {
			return input
		}
		input := apple.Global(uikitPath, "UIKeyInput"+symbol)
		keyInputs[name] = input
		return input
	}
	return apple.NSString(literalCommandInput(name))
}

func makeKeyCommand(b driver.KeyBinding) objc.ID {
	name, flags := commandParts(b.Key)
	title := apple.NSString(b.Title)
	input := commandInput(name)
	if input == 0 {
		return 0
	}
	id := ffi.GetIDOfUint(objc.ID(apple.Class("NSNumber")), sel("numberWithUnsignedInt:"), uint(b.ID))
	command := ffi.GetIDOfIDIDSelIDUintID(objc.ID(apple.Class("UIKeyCommand")), sel("commandWithTitle:image:action:input:modifierFlags:propertyList:"), title, objc.ID(0), sel("nsgoKeyCommand:"), input, flags, id)
	ffi.SendID(command, sel("setDiscoverabilityTitle:"), title)
	ffi.SendBool(command, sel("setWantsPriorityOverSystemBehavior:"), b.Priority)
	ffi.SendBool(command, sel("setAllowsAutomaticLocalization:"), false)
	ffi.SendBool(command, sel("setAllowsAutomaticMirroring:"), false)
	return command
}

// keyCommandID rechecks a UIKit command's binding in case a menu open
// during a batch still holds a command from the previous keymap.
func (s *surface) keyCommandID(command objc.ID) uint32 {
	if s == nil || s.engine == nil || command == 0 ||
		!ffi.GetBoolOfClass(command, sel("isKindOfClass:"), apple.Class("UIKeyCommand")) {
		return 0
	}
	id := uint32(ffi.GetUint(ffi.GetID(command, sel("propertyList")), sel("unsignedIntValue")))
	i := slices.IndexFunc(s.keys, func(b driver.KeyBinding) bool { return b.ID == id })
	if i < 0 || s.keys[i].Title == "" {
		return 0
	}
	name, flags := commandParts(s.keys[i].Key)
	if winner, _ := driver.FindKey(s.keys, apple.KeyNames(name, flags), s.focusKeyUse(), false); winner != id {
		return 0
	}
	return id
}

func invokeKeyCommand(self objc.ID, _ objc.SEL, command objc.ID) {
	s := pressSurface(self)
	if id := s.keyCommandID(command); id != 0 {
		s.keyMatcher.Reset()
		if !apple.Modifiers(ffi.GetUint(command, sel("modifierFlags"))).HoldsShortcut(false) {
			s.engine.InputModality(driver.ModalityKeyboard)
		}
		s.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: id})
	}
}

func (s *surface) dispatchKeyChord(names []string) bool {
	id, consumed := s.keyMatcher.Match(names, s.focusKeyUse(), false, time.Now())
	if id != 0 {
		s.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: id})
	}
	return consumed
}

// refreshKeyCommands runs after a keymap or focus update on the main
// thread. UIKit reads the responder's current commands and rebuilds any
// groups in the menu bar.
func (s *surface) refreshKeyCommands() {
	if onTV() || s.embedded || (len(s.commandMenuKeys) == 0 && !slices.ContainsFunc(s.keys, func(b driver.KeyBinding) bool { return b.Title != "" })) {
		return
	}
	next := s.availableKeyCommands()
	if !slices.Equal(next, s.commandMenuKeys) {
		s.commandMenuKeys = next
		ffi.Send(ffi.GetID(objc.ID(apple.Class("UIMenuSystem")), sel("mainSystem")), sel("setNeedsRebuild"))
	}
}

// UIKit builds its main menu through the application delegate, separate
// from the responder chain that owns the key commands.
func buildKeyMenus(self objc.ID, cmd objc.SEL, builder objc.ID) {
	apple.SuperID(self, cmd, builder)
	s := keyMenuSurface()
	if s == nil || onTV() || s.env.Idiom != driver.IdiomTablet || s.env.OSVersion.Major < 26 ||
		ffi.GetID(builder, sel("system")) != ffi.GetID(objc.ID(apple.Class("UIMenuSystem")), sel("mainSystem")) {
		return
	}
	menus := s.keyCommandMenus()
	if len(menus) == 0 {
		return
	}
	root := apple.Global(uikitPath, "UIMenuRoot")
	for _, menu := range menus {
		ffi.SendIDID(builder, sel("insertChildMenu:atEndOfMenuForIdentifier:"), menu, root)
	}
}

// keyMenuSurface is the surface whose window receives input: the main menu shows the commands of the scene the user is in, and each scene's tree numbers its bindings on its own.
func keyMenuSurface() *surface {
	if w := activeKeyboardWindow(); w != 0 {
		for _, s := range scenes {
			if s.window == w {
				return s
			}
		}
	}
	return runner
}

// rebuildKeyMenus has UIKit build the main menu again when another scene becomes active, so its groups follow that scene's keymap.
func rebuildKeyMenus(objc.ID, objc.SEL, objc.ID) {
	if onTV() || !slices.ContainsFunc(scenes, func(s *surface) bool { return len(s.commandMenuKeys) > 0 }) {
		return
	}
	ffi.Send(ffi.GetID(objc.ID(apple.Class("UIMenuSystem")), sel("mainSystem")), sel("setNeedsRebuild"))
}

func (s *surface) keyCommandMenus() []objc.ID {
	var groups []string
	children := make(map[string]objc.ID)
	for _, b := range s.availableKeyCommands() {
		if b.Group == "" {
			continue
		}
		commands := children[b.Group]
		if commands == 0 {
			commands = ffi.GetID(objc.ID(apple.Class("NSMutableArray")), sel("array"))
			children[b.Group] = commands
			groups = append(groups, b.Group)
		}
		if command := makeKeyCommand(b); command != 0 {
			ffi.SendID(commands, sel("addObject:"), command)
		}
	}
	var menus []objc.ID
	for i, group := range groups {
		id := apple.NSString(fmt.Sprintf("dev.oneo.nsgo.keyCommands.%d", i))
		menu := ffi.GetIDOfIDIDIDUintID(objc.ID(apple.Class("UIMenu")), sel("menuWithTitle:image:identifier:options:children:"), apple.NSString(group), objc.ID(0), id, uint(0), children[group])
		menus = append(menus, menu)
	}
	return menus
}
