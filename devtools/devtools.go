// Package devtools embeds a Devframe-style plugin hub and in-app debug panel
// inside a running NSGo application.
//
// Experimental: package devtools is experimental and its API may change.
//
// Importing this package for its side effect automatically mounts a floating
// dock pill and keyboard shortcuts (Mod+Alt+Shift+D to toggle the panel,
// Mod+Alt+Shift+K to open the command palette) over every surface of the app,
// without requiring a connection to an nsgo dev server:
//
//	import _ "github.com/nsgo-dev/nsgo/devtools"
//
// Apps and libraries can register modular plugins with Use, adding custom
// docks (grouped by category with optional live badges and localized titles),
// hierarchical commands in the command palette, toast messages, and shared
// state across plugins through a scoped Context.
//
// In release builds produced by nsgo build (the nsgo_release build tag without
// nsgodev or nsgodevtools), the panel UI is omitted and every function in this
// package is a no-op so debug tools never ship to end users by accident. Build
// with nsgo build -panel (or -tags nsgodevtools) to include the panel in
// standalone test or beta packages.
package devtools

import (
	"slices"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
)

// Default shortcuts for toggling the in-app debug panel and command palette.
const (
	DefaultShortcut        = "mod+alt+shift+d"
	DefaultPaletteShortcut = "mod+alt+shift+k"
)

// Visibility controls how the floating dock pill is revealed when the panel
// is closed.
type Visibility uint8

const (
	// VisibilityNormal shows the floating dock pill immediately on launch.
	VisibilityNormal Visibility = iota
	// VisibilityHidden keeps the floating dock pill hidden until the user
	// presses the panel shortcut or calls Open / Toggle.
	VisibilityHidden
)

// Option configures the in-app DevTools hub passed to Install.
type Option func(*config)

type config struct {
	shortcut        string
	paletteShortcut string
	startOpen       bool
	visibility      Visibility
}

func defaultConfig() config {
	return config{
		shortcut:        DefaultShortcut,
		paletteShortcut: DefaultPaletteShortcut,
		visibility:      VisibilityNormal,
	}
}

// Shortcut sets the keyboard shortcut that toggles the debug panel.
// Pass an empty string to disable the shortcut binding.
func Shortcut(shortcut string) Option {
	return func(c *config) { c.shortcut = shortcut }
}

// PaletteShortcut sets the keyboard shortcut that opens the command palette.
// Pass an empty string to disable the shortcut binding.
func PaletteShortcut(shortcut string) Option {
	return func(c *config) { c.paletteShortcut = shortcut }
}

// StartOpen opens the debug panel immediately when the app starts.
func StartOpen() Option {
	return func(c *config) { c.startOpen = true }
}

// WithVisibility controls whether the floating dock pill is visible on launch
// or revealed only after the panel is opened.
func WithVisibility(v Visibility) Option {
	return func(c *config) { c.visibility = v }
}

// Install enables and configures the in-app DevTools hub across every surface
// of the app. Calling Install multiple times updates the options.
func Install(opts ...Option) { installImpl(opts...) }

// Open opens the in-app debug panel.
func Open() { setOpenImpl(true) }

// Close hides the in-app debug panel and command palette.
func Close() { setOpenImpl(false) }

// Toggle switches the in-app debug panel between open and closed.
func Toggle() { toggleImpl() }

// IsOpen reports whether the in-app debug panel is currently open.
func IsOpen() bool { return isOpenImpl() }

// ActivateDock switches the active dock panel to id and opens the debug panel.
func ActivateDock(id string) { activateDockImpl(id) }

// OpenCommandPalette opens the DevTools panel directly to the command palette.
func OpenCommandPalette() { openPaletteImpl() }

// DockCategory groups dock entries in the hub's navigation rail.
type DockCategory string

const (
	CategoryInspect DockCategory = "inspect"
	CategoryDebug   DockCategory = "debug"
	CategoryApp     DockCategory = "app"
	CategoryCustom  DockCategory = "custom"
)

// DockEntry describes one panel registered in the DevTools hub's dock rail.
type DockEntry struct {
	// ID uniquely identifies the dock; registering the same ID replaces the
	// previous dock in place.
	ID string
	// Title is the default label shown in the dock rail.
	Title string
	// TitleLocales holds optional localized titles keyed by BCP 47 tag
	// (for example "zh-Hans", "ja", "zh-CN"). When omitted or unmatched,
	// Title is used.
	TitleLocales map[string]string
	// Category groups the dock in the rail (defaults to CategoryCustom).
	Category DockCategory
	// Badge returns an optional short badge string (such as a count) shown
	// beside the dock title; nil or an empty return value hides the badge.
	Badge func() string
	// Render builds the dock's content when active.
	Render func(cx *core.Scope) core.Node
}

// Command describes one executable entry in the DevTools command palette.
// Commands may nest arbitrarily deep through Children.
type Command struct {
	// ID uniquely identifies the command; registering the same ID replaces the
	// previous command in place.
	ID string
	// Title is the default label shown in the command palette.
	Title string
	// TitleLocales holds optional localized titles keyed by BCP 47 tag.
	TitleLocales map[string]string
	// Description is an optional short line shown beside the title.
	Description string
	// Shortcut optionally binds a global shortcut for this command while the
	// DevTools panel is installed and displays it as a hint in the palette.
	Shortcut string
	// Children defines nested sub-commands searchable in the palette.
	Children []Command
	// Run is invoked when the command is executed from the palette or ExecuteCommand.
	Run func()
}

// LogLevel classifies the severity of a log entry or hub message.
type LogLevel int

const (
	LogDebug LogLevel = iota
	LogInfo
	LogWarn
	LogError
)

// Message is a notification banner shown in the DevTools hub's message feed.
type Message struct {
	Level LogLevel
	Title string
	Text  string
}

// Plugin packages one or more docks, commands and state hooks that mount into
// the DevTools hub together and dispose cleanly as a unit.
type Plugin struct {
	ID          string
	Name        string
	Description string
	Setup       func(ctx *Context)
}

// Context is handed to a Plugin's Setup function to register docks, commands,
// messages, shared state and cleanups with optional namespace scoping.
type Context struct {
	namespace string
	root      *Context
	mu        sync.Mutex
	cleanups  []func()
	disposed  bool
}

func newContext(namespace string) *Context {
	c := &Context{namespace: namespace}
	c.root = c
	return c
}

// Scope returns a child Context that automatically prefixes dock, command and
// shared-state IDs with namespace (separated by ":"). Cleanups registered on
// the child run when the owning plugin is unregistered.
func (c *Context) Scope(namespace string) *Context {
	ns := strings.Trim(namespace, ":")
	if c.namespace != "" && ns != "" {
		ns = c.namespace + ":" + ns
	} else if c.namespace != "" {
		ns = c.namespace
	}
	return &Context{namespace: ns, root: c.root}
}

func (c *Context) qualify(id string) string {
	if c == nil || c.namespace == "" || id == "" {
		return id
	}
	if strings.HasPrefix(id, c.namespace+":") {
		return id
	}
	return c.namespace + ":" + id
}

func (c *Context) track(fn func()) {
	if c == nil || fn == nil {
		return
	}
	r := c.root
	r.mu.Lock()
	if r.disposed {
		r.mu.Unlock()
		fn()
		return
	}
	r.cleanups = append(r.cleanups, fn)
	r.mu.Unlock()
}

func (c *Context) dispose() {
	if c == nil {
		return
	}
	r := c.root
	r.mu.Lock()
	if r.disposed {
		r.mu.Unlock()
		return
	}
	r.disposed = true
	list := r.cleanups
	r.cleanups = nil
	r.mu.Unlock()
	for _, fn := range slices.Backward(list) {
		fn()
	}
}

// OnCleanup registers fn to run when this plugin is unregistered.
func (c *Context) OnCleanup(fn func()) { c.track(fn) }

// RegisterDock registers a dock entry scoped to this Context.
func (c *Context) RegisterDock(entry DockEntry) func() {
	entry.ID = c.qualify(entry.ID)
	unreg := RegisterDock(entry)
	c.track(unreg)
	return unreg
}

// ActivateDock switches the active dock in the hub to id and opens the panel.
func (c *Context) ActivateDock(id string) {
	ActivateDock(c.qualify(id))
}

// RegisterCommand registers a command (and any nested children) scoped to this Context.
func (c *Context) RegisterCommand(cmd Command) func() {
	cmd = qualifyCommand(c, cmd)
	unreg := RegisterCommand(cmd)
	c.track(unreg)
	return unreg
}

func qualifyCommand(c *Context, cmd Command) Command {
	cmd.ID = c.qualify(cmd.ID)
	if len(cmd.Children) > 0 {
		children := make([]Command, len(cmd.Children))
		for i, ch := range cmd.Children {
			children[i] = qualifyCommand(c, ch)
		}
		cmd.Children = children
	}
	return cmd
}

// ExecuteCommand executes a command by ID (checking scoped ID first, then bare ID).
func (c *Context) ExecuteCommand(id string) bool {
	if q := c.qualify(id); q != id && ExecuteCommand(q) {
		return true
	}
	return ExecuteCommand(id)
}

// PushMessage adds a message banner to the hub's message feed.
func (c *Context) PushMessage(msg Message) { PushMessage(msg) }

// ClearMessages removes all messages from the hub's message feed.
func (c *Context) ClearMessages() { ClearMessages() }

// SetState writes a shared-state slot scoped to this Context.
func (c *Context) SetState(key string, value any) { SetState(c.qualify(key), value) }

// GetState reads a shared-state slot scoped to this Context.
func (c *Context) GetState(key string) (any, bool) { return GetState(c.qualify(key)) }

// SubscribeState listens for updates to a shared-state slot scoped to this Context.
func (c *Context) SubscribeState(key string, fn func(value any)) func() {
	unsub := SubscribeState(c.qualify(key), fn)
	c.track(unsub)
	return unsub
}

// Use mounts a Plugin into the DevTools hub and returns an idempotent function
// that unregisters everything the plugin installed.
func Use(plugin Plugin) (unregister func()) { return usePluginImpl(plugin) }

// RegisterDock registers a custom dock panel directly in the shared hub and
// returns an idempotent removal function.
func RegisterDock(entry DockEntry) (unregister func()) { return registerDockImpl(entry) }

// RegisterCommand registers a command directly in the hub's command palette
// and returns an idempotent removal function.
func RegisterCommand(cmd Command) (unregister func()) { return registerCommandImpl(cmd) }

// ExecuteCommand runs the registered command with the given ID, reporting
// whether one was found and executed.
func ExecuteCommand(id string) bool { return executeCommandImpl(id) }

// PushMessage appends a notification banner to the hub's message feed.
func PushMessage(msg Message) { pushMessageImpl(msg) }

// ClearMessages removes all notification banners from the hub.
func ClearMessages() { clearMessagesImpl() }

// SetState sets a shared-state value in the hub and notifies subscribers.
func SetState(key string, value any) { setStateImpl(key, value) }

// GetState returns the current value stored under key in the hub's shared state.
func GetState(key string) (any, bool) { return getStateImpl(key) }

// SubscribeState registers fn to be called whenever key changes in the hub's
// shared state and returns an idempotent unsubscribe function.
func SubscribeState(key string, fn func(value any)) (unsubscribe func()) {
	return subscribeStateImpl(key, fn)
}

// Log appends an entry to the in-app debug panel's Logs dock. Diagnostics
// emitted through NSGo's internal logger are captured automatically.
func Log(level LogLevel, message string) { logImpl(level, message) }

// ClearLogs removes all buffered entries from the Logs dock.
func ClearLogs() { clearLogsImpl() }
