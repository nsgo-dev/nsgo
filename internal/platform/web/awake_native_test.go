//go:build js && wasm && nsgotest

package web

import (
	"syscall/js"
	"testing"
)

func TestScreenAwakeRetriesAfterUserActivation(t *testing.T) {
	g := js.Global()
	navigator := g.Get("navigator")
	api := navigator.Get("wakeLock")
	if !api.Truthy() || g.Get("nsgoTest").Type() != js.TypeFunction {
		t.Skip("requires the browser test host and Screen Wake Lock API")
	}
	// Reproduce a browser requiring activation before the first grant.
	original := api.Get("request")
	requests := 0
	request := js.FuncOf(func(_ js.Value, args []js.Value) any {
		requests++
		if requests == 1 || !navigator.Get("userActivation").Get("isActive").Bool() {
			return g.Get("Promise").Call("reject", g.Get("DOMException").New("Permission was denied", "NotAllowedError"))
		}
		return original.Call("call", api, args[0])
	})
	g.Get("Object").Call("defineProperty", api, "request", map[string]any{"value": request, "configurable": true})
	defer func() {
		g.Get("Reflect").Call("deleteProperty", api, "request")
		request.Release()
	}()
	s := &surface{doc: g.Get("document")}
	defer s.clearDisplayHolds()
	s.keepDisplayAwake(1)
	waitForScreenWakeLock(t, "the first refusal", func() bool { return requests == 1 && !screenAwake.pending })
	if err := new(testSurface).do(map[string]any{"op": "press", "x": 10, "y": 10, "hold": 0}); err != nil {
		t.Fatal(err)
	}
	waitForScreenWakeLock(t, "a native grant after trusted input", func() bool {
		return screenAwake.lock.Truthy() && !screenAwake.lock.Get("released").Bool()
	})
	if requests != 2 {
		t.Fatalf("requests = %d, want one retry", requests)
	}
}

func TestScreenAwakeSkipsDocumentsThePolicyDenies(t *testing.T) {
	g := js.Global()
	doc := g.Get("document")
	api := g.Get("navigator").Get("wakeLock")
	if !api.Truthy() || g.Get("nsgoTest").Type() != js.TypeFunction {
		t.Skip("requires the browser test host and Screen Wake Lock API")
	}
	requests := 0
	request := js.FuncOf(func(js.Value, []js.Value) any {
		requests++
		return g.Get("Promise").Call("reject", g.Get("DOMException").New("Access to the feature \"screen-wake-lock\" is disallowed by permissions policy.", "NotAllowedError"))
	})
	g.Get("Object").Call("defineProperty", api, "request", map[string]any{"value": request, "configurable": true})
	asked := 0
	allowsFeature := js.FuncOf(func(_ js.Value, args []js.Value) any {
		asked++
		return args[0].String() != "screen-wake-lock"
	})
	defer func() {
		for _, name := range []string{"permissionsPolicy", "featurePolicy"} {
			g.Get("Reflect").Call("deleteProperty", doc, name)
		}
		g.Get("Reflect").Call("deleteProperty", api, "request")
		request.Release()
		allowsFeature.Release()
	}()
	denying := map[string]any{"allowsFeature": allowsFeature}
	for _, c := range []struct{ name, permissionsPolicy, featurePolicy any }{
		{"permissionsPolicy", denying, js.Undefined()},
		{"featurePolicy", js.Undefined(), denying},
	} {
		// An embedder that does not delegate the feature, as a game portal's iframe does.
		g.Get("Object").Call("defineProperty", doc, "permissionsPolicy", map[string]any{"value": c.permissionsPolicy, "configurable": true})
		g.Get("Object").Call("defineProperty", doc, "featurePolicy", map[string]any{"value": c.featurePolicy, "configurable": true})
		requests, asked = 0, 0
		s := &surface{doc: doc}
		s.keepDisplayAwake(1)
		for range 2 {
			if err := new(testSurface).do(map[string]any{"op": "press", "x": 10, "y": 10, "hold": 0}); err != nil {
				t.Fatal(err)
			}
		}
		s.clearDisplayHolds()
		if requests != 0 || screenAwake.pending || screenAwake.lock.Truthy() {
			t.Fatalf("%s: requests = %d after start and input, want none", c.name, requests)
		}
		if asked == 0 {
			t.Fatalf("%s: the policy was never consulted", c.name)
		}
	}
}
