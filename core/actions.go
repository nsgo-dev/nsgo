package core

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core/internal/parse"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Named actions and the keymap: an app binds keys to actions, commands named
// namespace::Name, in the key contexts views turn on while the keyboard focus
// is in them (View.KeyContext), and handles each action with OnAction, which
// leaves the key to the keymap, so a user's YAML keymap (Keymap.Load) rebinds
// it without touching the code that does the work. Each handler takes part in
// its surface's table of bindings (OnKey's) with one binding per key the
// keymap gives its action, active while the key resolves to the action where
// the focus is, so every backend matches action keys as it matches OnKey's.

// Action is a command named namespace::Name ("editor::Rename"), with the
// arguments a binding gives it, if any.
type Action struct {
	// Name is a namespace and a name joined by "::", each of ASCII letters,
	// digits and "_", the name starting with a capital letter.
	Name string
	// Args are the binding's arguments, as YAML reads them (map[string]any,
	// []any, string, int, float64, bool), nil for none.
	Args any
}

// ActionEvent is what an action's handler (OnAction) gets.
type ActionEvent struct {
	// Action is the action and the arguments the binding that ran it gives.
	Action Action
	// Key is the key that ran it, normalized as OnKey writes it, with "mod"
	// resolved to "meta" where the platform modifier is Command and "ctrl"
	// elsewhere ("meta+k", "ctrl+k ctrl+c").
	Key string
}

// ErrKeymap wraps what Keymap.Bind and Keymap.Load refuse: an action name
// that is not namespace::Name, a key OnKey cannot read, a context predicate
// that does not parse, or a keymap file that is not a list of sections.
var ErrKeymap = errors.New("nsgo: invalid keymap")

func keymapError(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrKeymap, fmt.Sprintf(format, args...))
}

// checkActionName reports whether name is namespace::Name.
func checkActionName(name string) error {
	ns, rest, ok := strings.Cut(name, "::")
	if !ok || !isActionPart(ns) || !isActionPart(rest) || rest[0] < 'A' || rest[0] > 'Z' {
		return keymapError("%q is not an action name: write it as namespace::Name, such as \"editor::Rename\"", name)
	}
	return nil
}

func isActionPart(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_')
	})
}

// Keymap is the app's table of action bindings, shared by its surfaces: what
// Bind and Load added, oldest first. A key's binding in the innermost key
// context of the focus that has one decides, the newest at one depth, and
// bindings without a context come after every context.
type Keymap struct {
	rt       *runtime
	bindings []actionBinding
}

// actionBinding is one binding of the keymap: key, as OnKey normalizes it ("mod" kept), in context, nil for the root, running action, or nothing when unbind.
type actionBinding struct {
	key     string
	context *contextPredicate
	action  Action
	unbind  bool
}

// Keymap returns the app's keymap, which every surface of the app shares.
func (cx *Scope) Keymap() *Keymap {
	rt := cx.rt
	if rt.keymap == nil {
		rt.keymap = &Keymap{rt: rt}
	}
	return rt.keymap
}

// Bind binds key, as OnKey writes it ("mod+k", "ctrl+k ctrl+c"), to action in
// context, a predicate over the key contexts of the focus (View.KeyContext),
// or at the root for "": over every binding of the key in the same context
// made before. An Action with no Name unbinds the key there, so a press of it
// runs no action where that context is the innermost one binding it.
func (k *Keymap) Bind(context, key string, action Action) error {
	b, err := newActionBinding(context, key, action)
	if err != nil {
		return err
	}
	k.add([]actionBinding{b})
	return nil
}

func newActionBinding(context, key string, action Action) (actionBinding, error) {
	b := actionBinding{action: action, unbind: action.Name == ""}
	if !b.unbind {
		if err := checkActionName(action.Name); err != nil {
			return b, err
		}
	}
	strokes := driver.NormalizeKeySequence(key)
	if len(strokes) == 0 || slices.Contains(strokes, "") || NormalizeShortcut(key, false) == "" {
		return b, keymapError("%q is not a key", key)
	}
	b.key = strings.Join(strokes, " ")
	if strings.TrimSpace(context) != "" {
		p, err := parseContextPredicate(context)
		if err != nil {
			return b, err
		}
		b.context = p
	}
	return b, nil
}

// Load loads a keymap file over the keymap, a user's rebinding of the app's
// keys: a YAML list of sections, each with an optional context and its
// bindings, mapping a key to an action's name, to its name and arguments, or
// to null to unbind the key in that context. The file is checked whole before
// any of it is kept, so one it refuses changes nothing.
//
//   - bindings:
//     mod+k: workspace::Search
//   - context: Editor && !read_only
//     bindings:
//     mod+shift+r: editor::Rename
//     "mod+]": [editor::Indent, {levels: 1}]
//     mod+shift+z: null
//
// Within one section the keys are unordered, as YAML's mappings are.
func (k *Keymap) Load(file []byte) error {
	doc, err := parse.YAML(file)
	if err != nil {
		return keymapError("the keymap is not valid YAML: %v", err)
	}
	if doc == nil {
		return nil
	}
	sections, ok := doc.([]any)
	if !ok {
		return keymapError("the keymap must be a list of sections")
	}
	var added []actionBinding
	for _, s := range sections {
		section, ok := s.(map[string]any)
		if !ok {
			return keymapError("each keymap section must be a mapping with bindings")
		}
		var context string
		switch c := section["context"].(type) {
		case nil:
		case string:
			context = c
		default:
			return keymapError("a section's context must be a string")
		}
		bindings, ok := section["bindings"].(map[string]any)
		if !ok {
			return keymapError("each keymap section needs a bindings mapping")
		}
		for _, key := range slices.Sorted(func(yield func(string) bool) {
			for key := range bindings {
				if !yield(key) {
					return
				}
			}
		}) {
			var action Action
			switch v := bindings[key].(type) {
			case nil:
			case string:
				action.Name = v
			case []any:
				name, ok := "", len(v) == 2
				if ok {
					name, ok = v[0].(string)
				}
				if !ok {
					return keymapError("the action of %q must be a name, [name, args] or null", key)
				}
				action = Action{Name: name, Args: v[1]}
			default:
				return keymapError("the action of %q must be a name, [name, args] or null", key)
			}
			b, err := newActionBinding(context, key, action)
			if err != nil {
				return err
			}
			added = append(added, b)
		}
	}
	k.add(added)
	return nil
}

// add keeps bindings as the newest and gives the handlers the keys their actions now have.
func (k *Keymap) add(bindings []actionBinding) {
	if len(bindings) == 0 {
		return
	}
	k.bindings = append(k.bindings, bindings...)
	for _, h := range k.rt.actions {
		h.rebind()
	}
}

// Empty reports whether the keymap has no bindings at all: one of any key, a
// typed character such as "?" included, or one that unbinds a key, makes it
// not empty.
func (k *Keymap) Empty() bool { return len(k.bindings) == 0 }

// Keys returns the keys that run the named action where the focus has the key
// contexts given, the innermost first, each written as View.KeyContext
// writes it ("Editor mode=single_line"), or at the root for none: in the
// order they were bound, as ActionEvent.Key writes them, for a menu's or a
// hint's label (Scope.KeyLabel). It returns none when no key runs it there.
func (k *Keymap) Keys(action string, contexts ...string) []string {
	chain := make([]*keyContext, 0, len(contexts))
	for _, c := range contexts {
		kc, err := parseKeyContext(c)
		if err != nil {
			return nil
		}
		chain = append(chain, kc)
	}
	apple := k.apple()
	var out []string
	for _, b := range k.bindings {
		key := NormalizeShortcut(b.key, apple)
		if slices.Contains(out, key) {
			continue
		}
		if a, _, ok := k.resolve(key, chain, apple); ok && a.Name == action {
			out = append(out, key)
		}
	}
	return out
}

// apple reports whether "mod" is Command (Env.AppleKeys).
func (k *Keymap) apple() bool {
	if t := k.rt.tree; t != nil && t.root != nil {
		return t.root.Env().appleKeys.GetUntracked()
	}
	return false
}

// resolve finds the action key, with "mod" resolved for apple, runs with the focus's chain of key contexts, the innermost first: the innermost context with a binding of the key decides, the newest at one depth, then the root's bindings. ok is false where none binds it or the deciding binding unbinds it; inContext says whether a context's binding decided.
func (k *Keymap) resolve(key string, chain []*keyContext, apple bool) (a Action, inContext, ok bool) {
	find := func(match func(*actionBinding) bool) (*actionBinding, bool) {
		for i := len(k.bindings) - 1; i >= 0; i-- {
			b := &k.bindings[i]
			if match(b) && NormalizeShortcut(b.key, apple) == key {
				return b, true
			}
		}
		return nil, false
	}
	for _, c := range chain {
		if b, found := find(func(b *actionBinding) bool { return b.context != nil && b.context.eval(c) }); found {
			return b.action, true, !b.unbind
		}
	}
	if b, found := find(func(b *actionBinding) bool { return b.context == nil }); found {
		return b.action, false, !b.unbind
	}
	return Action{}, false, false
}

// actionHandler is an OnAction handler: the bindings it has in its tree's table, one per key its action has in the keymap.
type actionHandler struct {
	owner    *Scope
	t        *Tree
	name     string
	fn       func(ActionEvent)
	bindings []*keyBinding
	removed  bool
}

// OnAction runs fn when a key the app's keymap binds to the named action is
// pressed where it runs the action: in the innermost key context of the focus
// that binds the key, or at the root when none does. It fires while the
// current owner lives and the user can see what it shows, as OnKey does, and
// of several handlers of the action, the newest wins. A key the root binds
// fires as OnKey's does, not while the focused control uses it; one a
// context binds fires over a focused text input or control too, as the
// context says where it applies.
func (cx *Scope) OnAction(name string, fn func(ActionEvent)) {
	owner := cx.current()
	t := owner.tree()
	if t == nil || fn == nil {
		return
	}
	if err := checkActionName(name); err != nil {
		panic(err)
	}
	k := cx.Keymap()
	h := &actionHandler{owner: owner, t: t, name: name, fn: fn}
	k.rt.actions = append(k.rt.actions, h)
	h.rebind()
	owner.addCleanup(func() {
		h.removed = true
		k.rt.actions = slices.DeleteFunc(k.rt.actions, func(o *actionHandler) bool { return o == h })
		for _, b := range h.bindings {
			t.removeKeyBinding(b)
		}
		h.bindings = nil
	})
}

// rebind gives the handler one binding of each key its action has in the keymap, in any context, as the newest of its tree.
func (h *actionHandler) rebind() {
	if h.removed {
		return
	}
	t := h.t
	for _, b := range h.bindings {
		t.removeKeyBinding(b)
	}
	h.bindings = h.bindings[:0]
	k := h.owner.rt.keymap
	apple := k.apple()
	var keys []string
	for _, b := range k.bindings {
		if b.unbind || b.action.Name != h.name {
			continue
		}
		key := NormalizeShortcut(b.key, apple)
		if slices.Contains(keys, key) {
			continue
		}
		keys = append(keys, key)
		first := driver.KeyFirstStroke(key)
		fire := func() {
			if a, _, ok := k.resolve(key, t.keyContexts(), apple); ok && a.Name == h.name {
				h.fn(ActionEvent{Action: a, Key: key})
			}
		}
		kb := t.addKeyBinding(h.owner, key, !EditsText(first), driver.KeyUsedBy(first), KeyOptions{}, fire, nil)
		kb.action = h
		h.bindings = append(h.bindings, kb)
	}
}

// actionKey reports whether b, a binding of an action handler, runs its action where the focus is, and whether a key context's binding decides it, which then fires over the focused control.
func (t *Tree) actionKey(b *keyBinding) (runs, inContext bool) {
	k := b.action.owner.rt.keymap
	a, inContext, ok := k.resolve(b.Key, t.keyContexts(), k.apple())
	return ok && a.Name == b.action.name, inContext
}

// keyContexts are the key contexts of the views around the keyboard focus, the innermost first.
func (t *Tree) keyContexts() []*keyContext {
	var chain []*keyContext
	for n := t.effectiveFocus(); n != nil; n = n.parent {
		if c := n.nodeExtra.keyContext; c != nil {
			chain = append(chain, c)
		}
	}
	return chain
}

// keyContext is what View.KeyContext says of the view: names and key=value pairs.
type keyContext struct {
	names  []string
	values [][2]string
}

// parseKeyContext reads "Editor mode=single_line read_only": names and key=value pairs separated by spaces.
func parseKeyContext(text string) (*keyContext, error) {
	c := &keyContext{}
	for part := range strings.FieldsSeq(text) {
		key, value, pair := strings.Cut(part, "=")
		switch {
		case pair && isContextIdent(key) && isContextIdent(value):
			c.values = append(c.values, [2]string{key, value})
		case !pair && isContextIdent(part):
			c.names = append(c.names, part)
		default:
			return nil, keymapError("%q is not a key context: %q is neither a name nor key=value", text, part)
		}
	}
	return c, nil
}

func (c *keyContext) has(name string) bool {
	return slices.Contains(c.names, name) || slices.ContainsFunc(c.values, func(v [2]string) bool { return v[0] == name })
}

func (c *keyContext) value(key string) (string, bool) {
	for _, v := range slices.Backward(c.values) {
		if v[0] == key {
			return v[1], true
		}
	}
	return "", false
}

func isContextIdent(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-')
	})
}

// contextPredicate is a binding's context: a name, key == value, key != value, !, && and ||, tested against one key context of the focus.
type contextPredicate struct {
	op          byte // 'n' name, '=' equal, '!' not equal, '~' not, '&' and, '|' or
	name, value string
	a, b        *contextPredicate
}

func (p *contextPredicate) eval(c *keyContext) bool {
	switch p.op {
	case 'n':
		return c.has(p.name)
	case '=':
		v, ok := c.value(p.name)
		return ok && v == p.value
	case '!':
		v, ok := c.value(p.name)
		return !ok || v != p.value
	case '~':
		return !p.a.eval(c)
	case '&':
		return p.a.eval(c) && p.b.eval(c)
	default:
		return p.a.eval(c) || p.b.eval(c)
	}
}

// parseContextPredicate reads a predicate: || binds loosest, then &&, then !, with parentheses.
func parseContextPredicate(text string) (*contextPredicate, error) {
	var tokens []string
	for i := 0; i < len(text); {
		c := text[i]
		switch {
		case c == ' ' || c == '\t':
			i++
		case c == '(' || c == ')':
			tokens = append(tokens, text[i:i+1])
			i++
		case strings.HasPrefix(text[i:], "&&"), strings.HasPrefix(text[i:], "||"), strings.HasPrefix(text[i:], "=="), strings.HasPrefix(text[i:], "!="):
			tokens = append(tokens, text[i:i+2])
			i += 2
		case c == '!':
			tokens = append(tokens, "!")
			i++
		case isContextIdent(text[i : i+1]):
			j := i + 1
			for j < len(text) && isContextIdent(text[j:j+1]) {
				j++
			}
			tokens = append(tokens, text[i:j])
			i = j
		default:
			return nil, keymapError("%q is not a context predicate: unexpected %q", text, string(c))
		}
	}
	p := &predicateParser{text: text, tokens: tokens}
	out, err := p.or()
	if err == nil && p.at != len(tokens) {
		err = p.fail("unexpected text after the predicate")
	}
	return out, err
}

type predicateParser struct {
	text   string
	tokens []string
	at     int
}

func (p *predicateParser) fail(why string) error {
	return keymapError("%q is not a context predicate: %s", p.text, why)
}

func (p *predicateParser) eat(tok string) bool {
	if p.at < len(p.tokens) && p.tokens[p.at] == tok {
		p.at++
		return true
	}
	return false
}

func (p *predicateParser) ident() (string, bool) {
	if p.at < len(p.tokens) && isContextIdent(p.tokens[p.at]) {
		p.at++
		return p.tokens[p.at-1], true
	}
	return "", false
}

func (p *predicateParser) or() (*contextPredicate, error) {
	left, err := p.and()
	for err == nil && p.eat("||") {
		var right *contextPredicate
		if right, err = p.and(); err == nil {
			left = &contextPredicate{op: '|', a: left, b: right}
		}
	}
	return left, err
}

func (p *predicateParser) and() (*contextPredicate, error) {
	left, err := p.unary()
	for err == nil && p.eat("&&") {
		var right *contextPredicate
		if right, err = p.unary(); err == nil {
			left = &contextPredicate{op: '&', a: left, b: right}
		}
	}
	return left, err
}

func (p *predicateParser) unary() (*contextPredicate, error) {
	if p.eat("!") {
		inner, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &contextPredicate{op: '~', a: inner}, nil
	}
	if p.eat("(") {
		inner, err := p.or()
		if err != nil {
			return nil, err
		}
		if !p.eat(")") {
			return nil, p.fail("missing )")
		}
		return inner, nil
	}
	name, ok := p.ident()
	if !ok {
		return nil, p.fail("expected a name")
	}
	op := byte('n')
	switch {
	case p.eat("=="):
		op = '='
	case p.eat("!="):
		op = '!'
	default:
		return &contextPredicate{op: op, name: name}, nil
	}
	value, ok := p.ident()
	if !ok {
		return nil, p.fail("expected a value after == or !=")
	}
	return &contextPredicate{op: op, name: name, value: value}, nil
}
