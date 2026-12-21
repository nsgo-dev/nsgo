//go:build darwin && !nsgowatch

package gameservices

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"

	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

const (
	gameKitPath          = "/System/Library/Frameworks/GameKit.framework/GameKit"
	nsUTF8StringEncoding = 4

	// GKErrorCode values from GameKit's GKError.h.
	gkErrorCancelled        = 2
	gkErrorNotAuthenticated = 6

	// GKGameCenterViewControllerState values.
	gkVCStateLeaderboards = 0
	gkVCStateAchievements = 1

	// GKLeaderboardPlayerScope values.
	gkPlayerScopeGlobal  = 0
	gkPlayerScopeFriends = 1

	// GKLeaderboardTimeScope values.
	gkTimeScopeToday   = 0
	gkTimeScopeWeek    = 1
	gkTimeScopeAllTime = 2
)

type nsRange = ffi.NSRange

func sel(name string) objc.SEL { return ffi.RegisterName(name) }

func responds(obj objc.ID, s objc.SEL) bool {
	return obj != 0 && ffi.GetBoolOfSel(obj, sel("respondsToSelector:"), s)
}

var loadGameKit = sync.OnceValue(func() bool {
	if _, err := purego.Dlopen(gameKitPath, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		return false
	}
	return ffi.GetClass("GKLocalPlayer") != 0
})

var (
	mainOnce  sync.Once
	mainMu    sync.Mutex
	mainFuncs []func()
	mainQueue objc.ID
	mainWork  objc.Block
)

// initMainDispatch finds the main operation queue, which runs a block on
// the main thread in the run loop's common modes, as the main dispatch
// queue does, and the one block that runs what onMain queued.
func initMainDispatch() {
	cls := ffi.GetClass("NSOperationQueue")
	if cls == 0 {
		return
	}
	mainQueue = ffi.GetID(objc.ID(cls), sel("mainQueue"))
	mainWork = objcblock.New(func(objc.Block) {
		mainMu.Lock()
		fns := mainFuncs
		mainFuncs = nil
		mainMu.Unlock()
		for _, fn := range fns {
			fn()
		}
	})
}

func onMain(fn func()) {
	mainOnce.Do(initMainDispatch)
	if mainQueue == 0 {
		fn()
		return
	}
	mainMu.Lock()
	mainFuncs = append(mainFuncs, fn)
	first := len(mainFuncs) == 1
	mainMu.Unlock()
	if first {
		ffi.SendBlock(mainQueue, sel("addOperationWithBlock:"), mainWork)
	}
}

// newNSString returns a retained NSString containing s. Callers release it.
func newNSString(s string) objc.ID {
	cls := ffi.GetClass("NSString")
	if cls == 0 {
		return 0
	}
	alloc := ffi.GetID(objc.ID(cls), sel("alloc"))
	if len(s) == 0 {
		return ffi.GetID(alloc, sel("init"))
	}
	b := []byte(s)
	return ffi.GetIDOfPtrUintUint(alloc, sel("initWithBytes:length:encoding:"), unsafe.Pointer(unsafe.SliceData(b)), uint(len(b)), uint(nsUTF8StringEncoding))
}

func goString(ns objc.ID) string {
	if ns == 0 || !responds(ns, sel("UTF8String")) {
		return ""
	}
	p := (*byte)(ffi.GetPtr(ns, sel("UTF8String")))
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func goBytes(data objc.ID) []byte {
	if data == 0 || !responds(data, sel("length")) || !responds(data, sel("bytes")) {
		return nil
	}
	n := ffi.GetUint(data, sel("length"))
	if n == 0 {
		return nil
	}
	p := (*byte)(ffi.GetPtr(data, sel("bytes")))
	if p == nil {
		return nil
	}
	out := make([]byte, n)
	copy(out, unsafe.Slice(p, n))
	return out
}

func nsURLString(u objc.ID) string {
	if u == 0 || !responds(u, sel("absoluteString")) {
		return ""
	}
	return goString(ffi.GetID(u, sel("absoluteString")))
}

func mainBundleID() string {
	cls := ffi.GetClass("NSBundle")
	if cls == 0 || !responds(objc.ID(cls), sel("mainBundle")) {
		return ""
	}
	bundle := ffi.GetID(objc.ID(cls), sel("mainBundle"))
	if bundle == 0 || !responds(bundle, sel("bundleIdentifier")) {
		return ""
	}
	return goString(ffi.GetID(bundle, sel("bundleIdentifier")))
}

func readTeamPlayerID(p objc.ID) string {
	if p == 0 {
		return ""
	}
	if responds(p, sel("teamPlayerID")) {
		if id := goString(ffi.GetID(p, sel("teamPlayerID"))); id != "" {
			return id
		}
	}
	if responds(p, sel("playerID")) {
		return goString(ffi.GetID(p, sel("playerID")))
	}
	return ""
}

func nsError(err objc.ID) error {
	if err == 0 {
		return nil
	}
	code := 0
	if responds(err, sel("code")) {
		code = ffi.GetInt(err, sel("code"))
	}
	desc := ""
	if responds(err, sel("localizedDescription")) {
		desc = goString(ffi.GetID(err, sel("localizedDescription")))
	}
	switch code {
	case gkErrorCancelled:
		return ErrCancelled
	case gkErrorNotAuthenticated:
		return ErrUnauthenticated
	}
	if desc != "" {
		return fmt.Errorf("%w: %s", ErrUnavailable, desc)
	}
	return ErrUnavailable
}

func localPlayer() objc.ID {
	cls := ffi.GetClass("GKLocalPlayer")
	if cls == 0 || !responds(objc.ID(cls), sel("localPlayer")) {
		return 0
	}
	return ffi.GetID(objc.ID(cls), sel("localPlayer"))
}

func isAuthenticated(lp objc.ID) bool {
	return lp != 0 && responds(lp, sel("isAuthenticated")) && ffi.GetBool(lp, sel("isAuthenticated"))
}

func readPlayer(p objc.ID) Player {
	if p == 0 {
		return Player{}
	}
	var id string
	switch {
	case responds(p, sel("gamePlayerID")):
		id = goString(ffi.GetID(p, sel("gamePlayerID")))
	case responds(p, sel("teamPlayerID")):
		id = goString(ffi.GetID(p, sel("teamPlayerID")))
	case responds(p, sel("playerID")):
		id = goString(ffi.GetID(p, sel("playerID")))
	}
	var name string
	switch {
	case responds(p, sel("displayName")):
		name = goString(ffi.GetID(p, sel("displayName")))
	case responds(p, sel("alias")):
		name = goString(ffi.GetID(p, sel("alias")))
	}
	return Player{
		ID:            id,
		DisplayName:   name,
		Authenticated: isAuthenticated(p),
	}
}

func gkPlayerScope(scope PlayerScope) int {
	if scope == Friends {
		return gkPlayerScopeFriends
	}
	return gkPlayerScopeGlobal
}

func gkTimeScope(scope TimeScope) int {
	switch scope {
	case Today:
		return gkTimeScopeToday
	case Week:
		return gkTimeScopeWeek
	}
	return gkTimeScopeAllTime
}

var gameCenterDelegate = sync.OnceValue(func() objc.ID {
	var protocols []*objc.Protocol
	if p := ffi.GetProtocol("GKGameCenterControllerDelegate"); p != nil {
		protocols = append(protocols, p)
	}
	cls, err := objcblock.RegisterClass("NsgoGameCenterDelegate", ffi.GetClass("NSObject"), protocols, []objc.MethodDef{
		{
			Cmd: sel("gameCenterViewControllerDidFinish:"),
			Fn: func(_ objc.ID, _ objc.SEL, vc objc.ID) {
				dismissGameCenterVC(vc)
			},
		},
	})
	if err != nil {
		cls = ffi.GetClass("NsgoGameCenterDelegate")
	}
	if cls == 0 {
		return 0
	}
	return ffi.GetID(objc.ID(cls), sel("new"))
})

// appleAuthCoordinator coalesces concurrent Game Center Authenticate calls so
// a second call while the first is still pending appends its waiter instead of
// replacing GKLocalPlayer.authenticateHandler and abandoning the first caller.
type appleAuthCoordinator struct {
	mu      sync.Mutex
	pending bool
	gen     uint64
	waiters []func(Player, error)
}

func (c *appleAuthCoordinator) authenticate(
	done func(Player, error),
	authenticated func() (Player, bool),
	install func(finish func(Player, error)) bool,
) {
	if p, ok := authenticated(); ok {
		if done != nil {
			done(p, nil)
		}
		return
	}
	c.mu.Lock()
	if done != nil {
		c.waiters = append(c.waiters, done)
	}
	if c.pending {
		c.mu.Unlock()
		return
	}
	c.pending = true
	c.gen++
	gen := c.gen
	c.mu.Unlock()

	var once sync.Once
	finish := func(p Player, err error) {
		once.Do(func() { c.settle(gen, p, err) })
	}
	if !install(finish) {
		finish(Player{}, ErrUnavailable)
	}
}

func (c *appleAuthCoordinator) settle(gen uint64, p Player, err error) {
	c.mu.Lock()
	if !c.pending || c.gen != gen {
		c.mu.Unlock()
		return
	}
	waiters := c.waiters
	c.waiters = nil
	c.pending = false
	c.mu.Unlock()
	for _, fn := range waiters {
		fn(p, err)
	}
}

var appleAuth appleAuthCoordinator

func authenticateLocalPlayer(c *appleAuthCoordinator, lp objc.ID, done func(Player, error), presentVC func(objc.ID)) {
	if lp == 0 {
		if done != nil {
			done(Player{}, ErrUnavailable)
		}
		return
	}
	c.authenticate(
		done,
		func() (Player, bool) {
			if isAuthenticated(lp) {
				return readPlayer(lp), true
			}
			return Player{}, false
		},
		func(finish func(Player, error)) bool {
			if !responds(lp, sel("setAuthenticateHandler:")) {
				return false
			}
			block := objcblock.New(func(_ objc.Block, vc, err objc.ID) {
				if vc != 0 {
					if presentVC != nil {
						presentVC(vc)
					}
					return
				}
				if isAuthenticated(lp) {
					finish(readPlayer(lp), nil)
					return
				}
				if err != 0 {
					finish(Player{}, nsError(err))
					return
				}
				finish(Player{}, ErrUnauthenticated)
			})
			ffi.SendBlock(lp, sel("setAuthenticateHandler:"), block)
			ffi.BlockRelease(block)
			return true
		},
	)
}

func platformAuthenticate(done func(Player, error)) {
	onMain(func() {
		if !loadGameKit() {
			if done != nil {
				done(Player{}, ErrUnavailable)
			}
			return
		}
		authenticateLocalPlayer(&appleAuth, localPlayer(), done, func(vc objc.ID) {
			onMain(func() { presentGameCenterVC(vc) })
		})
	})
}

func platformIdentityProof(done func(Proof, error)) {
	onMain(func() {
		if !loadGameKit() {
			done(Proof{}, ErrUnavailable)
			return
		}
		lp := localPlayer()
		if !isAuthenticated(lp) {
			done(Proof{}, ErrUnauthenticated)
			return
		}
		var method objc.SEL
		switch {
		case responds(lp, sel("fetchItemsForIdentityVerificationSignature:")):
			method = sel("fetchItemsForIdentityVerificationSignature:")
		case responds(lp, sel("generateIdentityVerificationSignatureWithCompletionHandler:")):
			method = sel("generateIdentityVerificationSignatureWithCompletionHandler:")
		default:
			done(Proof{}, ErrUnavailable)
			return
		}
		teamID := readTeamPlayerID(lp)
		bundleID := mainBundleID()
		block := objcblock.New(func(_ objc.Block, publicKeyURL, signature, salt objc.ID, timestamp uint64, err objc.ID) {
			if err != 0 {
				done(Proof{}, nsError(err))
				return
			}
			proof := Proof{
				PublicKeyURL: nsURLString(publicKeyURL),
				Signature:    goBytes(signature),
				Salt:         goBytes(salt),
				Timestamp:    timestamp,
				TeamPlayerID: teamID,
				BundleID:     bundleID,
			}
			if proof.PublicKeyURL == "" || len(proof.Signature) == 0 || len(proof.Salt) == 0 {
				done(Proof{}, ErrUnavailable)
				return
			}
			done(proof, nil)
		})
		ffi.SendBlock(lp, method, block)
		ffi.BlockRelease(block)
	})
}

func platformReportAchievement(id string, percent float64, done func(error)) {
	onMain(func() {
		if !loadGameKit() {
			done(ErrUnavailable)
			return
		}
		lp := localPlayer()
		if !isAuthenticated(lp) {
			done(ErrUnauthenticated)
			return
		}
		achCls := ffi.GetClass("GKAchievement")
		if achCls == 0 || !responds(objc.ID(achCls), sel("reportAchievements:withCompletionHandler:")) {
			done(ErrUnavailable)
			return
		}
		alloc := ffi.GetID(objc.ID(achCls), sel("alloc"))
		if !responds(alloc, sel("initWithIdentifier:")) {
			ffi.Send(alloc, sel("release"))
			done(ErrUnavailable)
			return
		}
		nsID := newNSString(id)
		defer ffi.Send(nsID, sel("release"))
		ach := ffi.GetIDOfID(alloc, sel("initWithIdentifier:"), nsID)
		if ach == 0 {
			done(ErrUnavailable)
			return
		}
		if responds(ach, sel("setPercentComplete:")) {
			ffi.SendFloat(ach, sel("setPercentComplete:"), percent)
		}
		if percent >= 100 && responds(ach, sel("setShowsCompletionBanner:")) {
			ffi.SendBool(ach, sel("setShowsCompletionBanner:"), true)
		}
		arr := ffi.GetIDOfID(objc.ID(ffi.GetClass("NSArray")), sel("arrayWithObject:"), ach)
		block := objcblock.New(func(_ objc.Block, err objc.ID) {
			onMain(func() { ffi.Send(ach, sel("release")) })
			if err != 0 {
				done(nsError(err))
				return
			}
			done(nil)
		})
		ffi.SendIDBlock(objc.ID(achCls), sel("reportAchievements:withCompletionHandler:"), arr, block)
		ffi.BlockRelease(block)
	})
}

func platformSubmitScore(leaderboardID string, score int64, done func(error)) {
	onMain(func() {
		if !loadGameKit() {
			done(ErrUnavailable)
			return
		}
		lp := localPlayer()
		if !isAuthenticated(lp) {
			done(ErrUnauthenticated)
			return
		}
		nsID := newNSString(leaderboardID)
		defer ffi.Send(nsID, sel("release"))

		// Prefer the modern iOS 14 / macOS 11 GKLeaderboard submission API.
		if lbCls := ffi.GetClass("GKLeaderboard"); lbCls != 0 &&
			responds(objc.ID(lbCls), sel("submitScore:context:player:leaderboardIDs:completionHandler:")) {
			ids := ffi.GetIDOfID(objc.ID(ffi.GetClass("NSArray")), sel("arrayWithObject:"), nsID)
			block := objcblock.New(func(_ objc.Block, err objc.ID) {
				if err != 0 {
					done(nsError(err))
					return
				}
				done(nil)
			})
			ffi.SendIntUintIDIDBlock(objc.ID(lbCls), sel("submitScore:context:player:leaderboardIDs:completionHandler:"), int(score), uint(0), lp, ids, block)
			ffi.BlockRelease(block)
			return
		}

		// Legacy GKScore fallback for older OS versions.
		scoreCls := ffi.GetClass("GKScore")
		if scoreCls == 0 || !responds(objc.ID(scoreCls), sel("reportScores:withCompletionHandler:")) {
			done(ErrUnavailable)
			return
		}
		alloc := ffi.GetID(objc.ID(scoreCls), sel("alloc"))
		if !responds(alloc, sel("initWithLeaderboardIdentifier:")) {
			ffi.Send(alloc, sel("release"))
			done(ErrUnavailable)
			return
		}
		gkScore := ffi.GetIDOfID(alloc, sel("initWithLeaderboardIdentifier:"), nsID)
		if gkScore == 0 {
			done(ErrUnavailable)
			return
		}
		if responds(gkScore, sel("setValue:")) {
			ffi.SendInt(gkScore, sel("setValue:"), int(score))
		}
		arr := ffi.GetIDOfID(objc.ID(ffi.GetClass("NSArray")), sel("arrayWithObject:"), gkScore)
		block := objcblock.New(func(_ objc.Block, err objc.ID) {
			onMain(func() { ffi.Send(gkScore, sel("release")) })
			if err != 0 {
				done(nsError(err))
				return
			}
			done(nil)
		})
		ffi.SendIDBlock(objc.ID(scoreCls), sel("reportScores:withCompletionHandler:"), arr, block)
		ffi.BlockRelease(block)
	})
}

func platformShowAchievements() {
	onMain(func() {
		if !loadGameKit() || !isAuthenticated(localPlayer()) {
			return
		}
		vcCls := ffi.GetClass("GKGameCenterViewController")
		if vcCls == 0 {
			return
		}
		alloc := ffi.GetID(objc.ID(vcCls), sel("alloc"))
		var vc objc.ID
		switch {
		case responds(alloc, sel("initWithState:")):
			vc = ffi.GetIDOfInt(alloc, sel("initWithState:"), int(gkVCStateAchievements))
		case responds(alloc, sel("init")):
			vc = ffi.GetID(alloc, sel("init"))
			if responds(vc, sel("setViewState:")) {
				ffi.SendInt(vc, sel("setViewState:"), int(gkVCStateAchievements))
			}
		default:
			ffi.Send(alloc, sel("release"))
			return
		}
		if vc == 0 {
			return
		}
		if d := gameCenterDelegate(); d != 0 && responds(vc, sel("setGameCenterDelegate:")) {
			ffi.SendID(vc, sel("setGameCenterDelegate:"), d)
		}
		presentGameCenterVC(vc)
		ffi.Send(vc, sel("release"))
	})
}

func platformShowLeaderboard(leaderboardID string) {
	onMain(func() {
		if !loadGameKit() || !isAuthenticated(localPlayer()) {
			return
		}
		vcCls := ffi.GetClass("GKGameCenterViewController")
		if vcCls == 0 {
			return
		}
		nsID := newNSString(leaderboardID)
		defer ffi.Send(nsID, sel("release"))
		alloc := ffi.GetID(objc.ID(vcCls), sel("alloc"))
		var vc objc.ID
		switch {
		case responds(alloc, sel("initWithLeaderboardID:playerScope:timeScope:")):
			vc = ffi.GetIDOfIDIntInt(alloc, sel("initWithLeaderboardID:playerScope:timeScope:"), nsID, int(gkPlayerScopeGlobal), int(gkTimeScopeAllTime))
		case responds(alloc, sel("init")):
			vc = ffi.GetID(alloc, sel("init"))
			if responds(vc, sel("setViewState:")) {
				ffi.SendInt(vc, sel("setViewState:"), int(gkVCStateLeaderboards))
			}
			if responds(vc, sel("setLeaderboardIdentifier:")) {
				ffi.SendID(vc, sel("setLeaderboardIdentifier:"), nsID)
			}
		default:
			ffi.Send(alloc, sel("release"))
			return
		}
		if vc == 0 {
			return
		}
		if d := gameCenterDelegate(); d != 0 && responds(vc, sel("setGameCenterDelegate:")) {
			ffi.SendID(vc, sel("setGameCenterDelegate:"), d)
		}
		presentGameCenterVC(vc)
		ffi.Send(vc, sel("release"))
	})
}

func platformLoadScores(leaderboardID string, scope PlayerScope, timeScope TimeScope, limit int, done func([]ScoreEntry, error)) {
	onMain(func() {
		if !loadGameKit() {
			done(nil, ErrUnavailable)
			return
		}
		if !isAuthenticated(localPlayer()) {
			done(nil, ErrUnauthenticated)
			return
		}
		lbCls := ffi.GetClass("GKLeaderboard")
		if lbCls == 0 || !responds(objc.ID(lbCls), sel("loadLeaderboardsWithIDs:completionHandler:")) {
			done(nil, ErrUnavailable)
			return
		}
		nsID := newNSString(leaderboardID)
		defer ffi.Send(nsID, sel("release"))
		ids := ffi.GetIDOfID(objc.ID(ffi.GetClass("NSArray")), sel("arrayWithObject:"), nsID)
		loadBlock := objcblock.New(func(_ objc.Block, boards, err objc.ID) {
			if err != 0 {
				done(nil, nsError(err))
				return
			}
			if boards == 0 || !responds(boards, sel("count")) || ffi.GetUint(boards, sel("count")) == 0 {
				done(nil, nil)
				return
			}
			lb := ffi.GetIDOfUint(boards, sel("objectAtIndex:"), uint(0))
			if !responds(lb, sel("loadEntriesForPlayerScope:timeScope:range:completionHandler:")) {
				done(nil, ErrUnavailable)
				return
			}
			entriesBlock := objcblock.New(func(_ objc.Block, _ objc.ID, entries objc.ID, _ int, err objc.ID) {
				if err != 0 {
					done(nil, nsError(err))
					return
				}
				if entries == 0 || !responds(entries, sel("count")) {
					done(nil, nil)
					return
				}
				n := ffi.GetUint(entries, sel("count"))
				out := make([]ScoreEntry, 0, n)
				for i := range n {
					e := ffi.GetIDOfUint(entries, sel("objectAtIndex:"), i)
					if e == 0 {
						continue
					}
					entry := ScoreEntry{LeaderboardID: leaderboardID}
					if responds(e, sel("score")) {
						entry.Score = int64(ffi.GetInt(e, sel("score")))
					}
					if responds(e, sel("rank")) {
						entry.Rank = ffi.GetInt(e, sel("rank"))
					}
					if responds(e, sel("player")) {
						p := readPlayer(ffi.GetID(e, sel("player")))
						entry.PlayerID = p.ID
						entry.DisplayName = p.DisplayName
					}
					out = append(out, entry)
				}
				done(out, nil)
			})
			ffi.SendIntIntRangeBlock(lb, sel("loadEntriesForPlayerScope:timeScope:range:completionHandler:"), gkPlayerScope(scope), gkTimeScope(timeScope), nsRange{Location: 1, Length: uint(limit)}, entriesBlock)
			ffi.BlockRelease(entriesBlock)
		})
		ffi.SendIDBlock(objc.ID(lbCls), sel("loadLeaderboardsWithIDs:completionHandler:"), ids, loadBlock)
		ffi.BlockRelease(loadBlock)
	})
}
