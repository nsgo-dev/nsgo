//go:build !nsgo_steam

package updater

import (
	"errors"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/updater/locales"
)

// updateWindowKey names the single update window an app has: opening a
// prompt while one is open replaces its content instead of opening another.
const updateWindowKey = "nsgo.updater"

var (
	promptsMu sync.Mutex
	// prompts holds the open update prompt of each app, keyed by the window
	// or scope that asks for checks.
	prompts = map[any]*prompt{}
)

// prompt is the update window of one app: its window, view signals and the
// update it currently offers. Everything on it runs on the app's graph
// goroutine.
type prompt struct {
	cx      *core.Scope
	msgs    locales.Messages
	win     *core.Window
	scope   *core.Scope
	key     any
	os      core.OS
	u       Update
	view    *core.Signal[promptView]
	checked *core.Signal[bool]
	width   core.Points
	height  core.Points
	// chromeW and chromeH are the window's title bar and borders around
	// its content, learned from a reported frame when there is one.
	chromeW, chromeH core.Points
	canceled         bool
	disposed         bool
}

// promptKey names the app the scope belongs to, by its main window or the
// window showing it, falling back to the scope itself in windowless apps.
func promptKey(cx *core.Scope) any {
	if w := cx.MainWindow(); w != nil {
		return w
	}
	if w := cx.CurrentWindow(); w != nil {
		return w
	}
	return cx
}

func currentPrompt(key any) *prompt {
	promptsMu.Lock()
	defer promptsMu.Unlock()
	return prompts[key]
}

func setPrompt(p *prompt) {
	promptsMu.Lock()
	prompts[p.key] = p
	promptsMu.Unlock()
}

func forgetPrompt(p *prompt) {
	promptsMu.Lock()
	if prompts[p.key] == p {
		delete(prompts, p.key)
	}
	promptsMu.Unlock()
}

// promptWindowClosed marks the prompt showing win as closed by the user or
// the system.
func promptWindowClosed(key any, win *core.Window) {
	promptsMu.Lock()
	p := prompts[key]
	if p == nil || p.win != win {
		promptsMu.Unlock()
		return
	}
	delete(prompts, key)
	promptsMu.Unlock()
	p.canceled = true
	p.disposeScope()
}

// openCheckingPrompt opens the update window in its checking state for a
// check the user asked for, or nil where the app has no windows to show it.
func openCheckingPrompt(cx *core.Scope) *prompt {
	msgs := locales.For(cx)
	v := checkingView(msgs)
	p := openPrompt(cx, msgs, v, Update{})
	if p != nil {
		p.show(true)
	}
	return p
}

// openPrompt opens or reuses the app's update window showing v, hidden
// until its caller shows it. It returns nil where no window can open.
func openPrompt(cx *core.Scope, msgs locales.Messages, v promptView, u Update) *prompt {
	key := promptKey(cx)
	scope := cx.Child()
	p := &prompt{cx: cx, msgs: msgs, key: key, u: u, os: cx.Env().OS(), scope: scope}
	p.view = core.NewSignal(scope, v)
	p.checked = core.NewSignal(scope, false)
	scope.Cleanup(func() { forgetPrompt(p) })
	p.width, p.height = promptSize(v)

	if old := currentPrompt(key); old != nil && old.win != nil && !old.win.Closed() {
		p.win = old.win
		p.width, p.height = old.width, old.height
		p.chromeW, p.chromeH = old.chromeW, old.chromeH
		old.canceled = true
		forgetPrompt(old)
		old.disposeScope()
		setPrompt(p)
		p.win.Mount(p.content)
		p.fit(v)
		return p
	}

	win := desktop.OpenWindow(cx, desktop.WindowOptions{
		Title:  msgs.WindowTitle(),
		Width:  p.width,
		Height: p.height,
		Key:    updateWindowKey,
		Hidden: true,
		Constraints: core.WindowConstraints{
			NoResize:   true,
			NoMinimize: true,
			NoMaximize: true,
		},
	}, p.content)
	if win == nil {
		forgetPrompt(p)
		p.disposeScope()
		return nil
	}
	p.win = win
	// OpenWindow may hand back a window an earlier prompt opened without
	// this prompt knowing it, focusing it on the way; retire that prompt.
	adoptWindow(p)
	win.OnClose(cx, func() { promptWindowClosed(key, win) })
	setPrompt(p)
	return p
}

// adoptWindow retires any prompt already using p.win other than p.
func adoptWindow(p *prompt) {
	var stale []*prompt
	promptsMu.Lock()
	for key, old := range prompts {
		if old != p && old.win == p.win {
			delete(prompts, key)
			old.canceled = true
			stale = append(stale, old)
		}
	}
	promptsMu.Unlock()
	for _, old := range stale {
		old.disposeScope()
	}
}

func (p *prompt) disposeScope() {
	if p.disposed {
		return
	}
	p.disposed = true
	p.scope.Dispose()
}

// content mounts in the update window, binding the keys the current view
// takes.
func (p *prompt) content(wcx *core.Scope) core.Node {
	desktop.SetTitle(wcx, p.msgs.WindowTitle())
	wcx.OnKey("escape", p.escape)
	wcx.OnKey("enter", p.defaultAction)
	wcx.Cleanup(func() { p.canceled = true })
	return p.render(wcx)
}

// pose shows v and its size, focusing the window when focus is true.
func (p *prompt) pose(v promptView, focus bool) {
	if p.canceled || p.win == nil || p.win.Closed() {
		return
	}
	p.view.Set(v)
	p.checked.Set(Status(p.cx).AutomaticDownloads)
	p.fit(v)
	p.show(focus)
}

func (p *prompt) show(focus bool) {
	if p.win == nil || p.win.Closed() {
		return
	}
	if focus {
		p.win.Show()
		p.win.Focus()
		return
	}
	if !p.win.Visible() {
		p.win.Show()
	}
}

// fit sizes the window to v's content size, keeping the center of the
// window it was and leaving placement to the platform where it reports no
// position.
func (p *prompt) fit(v promptView) {
	if p.win == nil || p.win.Closed() {
		return
	}
	w, h := promptSize(v)
	if w == p.width && h == p.height {
		return
	}
	f := p.win.Frame()
	chromeW, chromeH := p.chromeW, p.chromeH
	if f.Width > p.width && f.Height > p.height {
		chromeW, chromeH = f.Width-p.width, f.Height-p.height
		p.chromeW, p.chromeH = chromeW, chromeH
	} else if chromeW <= 0 && chromeH <= 0 {
		chromeH = p.titleBarHeight()
	}
	frame := core.WindowFrame{Width: w + chromeW, Height: h + chromeH}
	if f.Move {
		frame.Move = true
		frame.X = f.X + (f.Width-frame.Width)/2
		frame.Y = f.Y + (f.Height-frame.Height)/2
	}
	p.width, p.height = w, h
	p.win.SetFrame(frame)
}

// titleBarHeight is the usual height of a window's title bar, used when the
// platform has not reported the window's frame yet.
func (p *prompt) titleBarHeight() core.Points {
	switch p.os {
	case core.OSMacOS:
		return 28
	case core.OSWindows:
		return 32
	default:
		return 38
	}
}

// dismiss closes the window because its view is done, whether the user
// answered it or the update moved on.
func (p *prompt) dismiss() {
	if p.canceled && p.disposed {
		return
	}
	p.canceled = true
	forgetPrompt(p)
	if p.win != nil && !p.win.Closed() {
		p.win.Close()
	}
	p.disposeScope()
}

// escape closes the window on Escape, except while an update is
// installing.
func (p *prompt) escape() {
	if p.canceled || p.view.Get().kind == promptInstalling {
		return
	}
	p.dismiss()
}

// defaultAction presses the view's primary button on Enter.
func (p *prompt) defaultAction() {
	if p.canceled {
		return
	}
	switch p.view.Get().kind {
	case promptUpToDate, promptUnavailable, promptError:
		p.dismiss()
	case promptAvailable:
		p.install()
	case promptReady:
		p.relaunch()
	case promptInstallError:
		p.openPage()
	}
}

// install starts downloading the offered update, then installs it once
// downloaded and shows the Ready view, whose Relaunch restarts the app.
func (p *prompt) install() {
	if p.canceled {
		return
	}
	v := p.view.Get()
	if v.kind != promptAvailable {
		return
	}
	u := p.u
	if u.Size <= 0 {
		p.openPage()
		return
	}
	if p.cx.UpdateActive() {
		logging.Warnf("updater: an update is already downloading or installing")
		return
	}
	p.pose(downloadingView(p.msgs), true)
	download(p.cx, u, func(app *core.Scope, err error) {
		if p.canceled {
			if err == nil {
				discardStaged(app)
			}
			return
		}
		if errors.Is(err, ErrGone) {
			findAgainWith(app, false, u, p)
			return
		}
		if err != nil {
			p.pose(installErrorView(p.msgs, u), true)
			return
		}
		p.pose(installingView(p.msgs), true)
		installStaged(app, func(app *core.Scope, _ core.UpdateCheck, _ string, err error) {
			if p.canceled {
				return
			}
			if err != nil {
				p.pose(installErrorView(p.msgs, u), true)
				return
			}
			p.pose(readyView(p.msgs, u), true)
		})
	})
}

// relaunch closes the window and asks the app to restart, running the
// staged update as it quits.
func (p *prompt) relaunch() {
	if p.canceled || p.view.Get().kind != promptReady {
		return
	}
	p.dismiss()
	p.cx.RequestRestart()
}

// openPage closes the window and opens the release's page.
func (p *prompt) openPage() {
	if p.canceled {
		return
	}
	if k := p.view.Get().kind; k != promptAvailable && k != promptInstallError {
		return
	}
	page := p.u.Page
	p.cx.OpenURL(page, nil)
	p.dismiss()
}

// skip remembers the offered version as skipped, so background checks do
// not offer it again while checks the user asks for still do, and closes
// the window.
func (p *prompt) skip() {
	if p.canceled {
		return
	}
	v := p.view.Get()
	if v.kind != promptAvailable || v.version == "" {
		return
	}
	skipVersion(p.cx, v.version)
	core.ClearUpdaterAvailable(p.cx)
	p.dismiss()
}

// setAutomaticDownloads saves the checkbox's choice and shows what was
// saved.
func (p *prompt) setAutomaticDownloads(on bool) {
	if p.canceled {
		return
	}
	SetAutomaticDownloads(p.cx, on)
	p.checked.Set(Status(p.cx).AutomaticDownloads)
}

// joinNotes joins the releases' notes into one Markdown document, newest
// first, with each version as a heading only when more than one release
// has notes.
func joinNotes(releases []Release, notes []string) string {
	var texts []string
	for _, markdown := range notes {
		if text := strings.TrimSpace(markdown); text != "" {
			texts = append(texts, text)
		}
	}
	if len(texts) <= 1 {
		return strings.Join(texts, "")
	}
	parts := make([]string, 0, len(texts))
	for i, markdown := range notes {
		text := strings.TrimSpace(markdown)
		if text == "" {
			continue
		}
		if i < len(releases) && releases[i].Version != "" {
			text = "## " + releases[i].Version + "\n\n" + text
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "\n\n")
}
