package core

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"io/fs"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// SetAppIcon sends a PNG that decodes, and an empty image for the packaged icon, to the app's surface; an image that does not decode, or a platform that cannot change the icon, returns an error and sends nothing.
func TestSetAppIcon(t *testing.T) {
	var app *Scope
	w := newWindows(t, func(cx *Scope) { app = cx })
	icon := testPNG(t, 4, 4)
	if err := app.SetAppIcon(icon); !errors.Is(err, ErrAppIconUnsupported) {
		t.Fatalf("without the capability: %v", err)
	}
	w.app.SetEnvironment(Environment{CanSetAppIcon: true})
	w.commit()
	if !app.Env().CanSetAppIcon() {
		t.Fatal("the environment's capability did not reach Env")
	}
	if err := app.SetAppIcon(icon); err != nil {
		t.Fatal(err)
	}
	icon[len(icon)-1] ^= 0xff // the caller's slice is the caller's
	for _, bad := range [][]byte{[]byte("not a png"), testPNG(t, 4, 4)[:40]} {
		if err := app.SetAppIcon(bad); err == nil {
			t.Errorf("SetAppIcon(%q) took an image that does not decode", bad)
		}
	}
	if err := app.SetAppIcon(nil); err != nil {
		t.Fatal(err)
	}
	w.commit()
	items := w.take(0, driver.ItemAppIcon)
	if len(items) != 2 {
		t.Fatalf("sent %d app icons, want the image and the reset", len(items))
	}
	if sent, _ := items[0].Data().([]byte); !bytes.Equal(sent, testPNG(t, 4, 4)) {
		t.Error("the image sent is not the one set")
	}
	if sent, ok := items[1].Data().([]byte); !ok || len(sent) != 0 {
		t.Errorf("reset sent %v, want an empty image", items[1].Data())
	}
	if err := driver.ValidateItem(items[0]); err != nil {
		t.Error(err)
	}
}

type appIconEnablerText struct {
	ApproxTextEngine
	enabled int
}

func (e *appIconEnablerText) EnableAppIconRead() { e.enabled++ }

func TestReadAppIcon(t *testing.T) {
	enabler := &appIconEnablerText{}
	root := NewRoot(RootOptions{Post: func(fn func()) { fn() }})
	defer root.Dispose()
	tree := NewTree(root, enabler)
	var cx *Scope
	tree.Mount(func(c *Scope) Node {
		cx = c
		return View{}
	})
	tree.SetEnvironment(Environment{OS: OSMacOS, Idiom: IdiomDesktop})
	tree.Commit()

	// Empty app ID fails locally without emitting an item.
	var emptyErr error
	cx.AppIcon("   ", func(data []byte, err error) {
		if len(data) != 0 {
			t.Errorf("empty appID returned %d bytes", len(data))
		}
		emptyErr = err
	})
	if emptyErr == nil {
		t.Fatal("empty appID returned nil error")
	}
	if b := tree.Commit(); b != nil {
		for _, it := range b.Items {
			if it.Kind == driver.ItemReadAppIcon {
				t.Fatal("empty appID emitted ItemReadAppIcon")
			}
		}
	}

	// Success round-trip enables the service and returns PNG bytes.
	wantPNG := testPNG(t, 8, 8)
	var gotPNG []byte
	var gotErr error
	cx.AppIcon("com.apple.finder", func(data []byte, err error) {
		gotPNG, gotErr = data, err
	})
	if enabler.enabled != 1 {
		t.Fatalf("EnableAppIconRead called %d times, want 1", enabler.enabled)
	}
	b := tree.Commit()
	if b == nil {
		t.Fatal("no batch emitted for ItemReadAppIcon")
	}
	var reqID uint32
	for _, it := range b.Items {
		if it.Kind == driver.ItemReadAppIcon {
			if err := driver.ValidateItem(it); err != nil {
				t.Errorf("ValidateItem: %v", err)
			}
			if it.Value != "com.apple.finder" {
				t.Errorf("item.Value = %q, want com.apple.finder", it.Value)
			}
			reqID = it.Count
		}
	}
	if reqID == 0 {
		t.Fatal("batch missing ItemReadAppIcon")
	}
	tree.Dispatch(driver.Event{Kind: driver.EventAppIcon, Count: reqID, Data: wantPNG})
	if gotErr != nil || !bytes.Equal(gotPNG, wantPNG) {
		t.Fatalf("AppIcon answer = (%d bytes, %v), want (%d bytes, nil)", len(gotPNG), gotErr, len(wantPNG))
	}

	// Not found maps to fs.ErrNotExist / CodeNotFound.
	cx.AppIcon("com.example.missing", func(data []byte, err error) {
		gotPNG, gotErr = data, err
	})
	b = tree.Commit()
	reqID = 0
	for _, it := range b.Items {
		if it.Kind == driver.ItemReadAppIcon {
			reqID = it.Count
		}
	}
	tree.Dispatch(driver.Event{Kind: driver.EventAppIcon, Count: reqID, Text: driver.AppIconNotFound})
	if !errors.Is(gotErr, fs.ErrNotExist) || ErrorCode(gotErr) != CodeNotFound || len(gotPNG) != 0 {
		t.Fatalf("not found = (%d bytes, %v, code=%q), want fs.ErrNotExist/CodeNotFound", len(gotPNG), gotErr, ErrorCode(gotErr))
	}

	// Unsupported platform (iOS or simulated desktop) fails locally with ErrUnsupported.
	for _, env := range []Environment{
		{OS: OSIOS, Idiom: IdiomPhone},
		{OS: OSWeb, Idiom: IdiomDesktop},
		{OS: OSMacOS, Idiom: IdiomDesktop, Simulated: true},
	} {
		tree.SetEnvironment(env)
		tree.Commit()
		var err error
		cx.AppIcon("com.apple.finder", func(_ []byte, e error) { err = e })
		if !errors.Is(err, errors.ErrUnsupported) || ErrorCode(err) != CodeUnavailable {
			t.Errorf("env %+v: err = %v (code=%q), want ErrUnsupported/CodeUnavailable", env, err, ErrorCode(err))
		}
	}
}

func testPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
