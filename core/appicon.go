package core

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// ErrAppIconUnsupported is SetAppIcon's error where the platform cannot change the running app's icon (Env.CanSetAppIcon).
var ErrAppIconUnsupported = fmt.Errorf("nsgo: changing the app icon is unsupported on this platform or display: %w", errors.ErrUnsupported)

// AppIcon is the core's part of desktop.AppIcon, which apps use: it
// asynchronously extracts the icon of the application identified by appID
// (FrontmostAppInfo.ID) as PNG bytes and calls done on the engine goroutine.
//
// On unsupported targets (phones, the web, mini programs and simulated desktop
// builds) done receives an Unavailable error wrapping errors.ErrUnsupported.
// Code whose Access refuses AccessFrontmostApp receives AccessDenied. When no
// application or icon matches appID, done receives an error wrapping
// fs.ErrNotExist (CodeNotFound).
func (cx *Scope) AppIcon(appID string, done func(png []byte, err error)) {
	if done == nil {
		return
	}
	if cx == nil || cx.rt == nil {
		done(nil, Unavailable("reading application icons is not supported on this platform"))
		return
	}
	if err := cx.gate(serviceFrontmostApp, appID); err != nil {
		done(nil, err)
		return
	}
	t := cx.rt.tree
	if t == nil || t.reported.Simulated {
		done(nil, Unavailable("reading application icons is not supported on this platform"))
		return
	}
	switch t.reported.OS {
	case OSMacOS, OSWindows, OSLinux:
	default:
		done(nil, Unavailable("reading application icons is not supported on this platform"))
		return
	}
	if strings.TrimSpace(appID) == "" {
		done(nil, errors.New("nsgo: app icon: empty app ID"))
		return
	}
	enableService(t, driver.AppIconReadEnabler.EnableAppIconRead)
	t.request(cx, driver.MountItem{Kind: driver.ItemReadAppIcon, Value: appID}, func(ev driver.Event) {
		switch ev.Text {
		case "":
			data, _ := ev.Data.([]byte)
			if len(data) == 0 {
				done(nil, fmt.Errorf("nsgo: app icon %q: %w", appID, fs.ErrNotExist))
				return
			}
			done(data, nil)
		case driver.AppIconNotFound:
			done(nil, fmt.Errorf("nsgo: app icon %q: %w", appID, fs.ErrNotExist))
		case driver.AppIconUnsupported:
			done(nil, Unavailable("reading application icons is not supported on this platform"))
		default:
			done(nil, errors.New(ev.Text))
		}
	})
}

// SetAppIcon is the core's part of desktop.SetAppIcon, which apps use: it
// shows the PNG image as the running app's icon, and an empty one the
// packaged icon again. An image that does not decode returns an error and
// leaves the icon as it was, as does a platform that cannot change it.
func (cx *Scope) SetAppIcon(image []byte) error {
	if cx.rt.windows == nil || !cx.Env().CanSetAppIcon() {
		return ErrAppIconUnsupported
	}
	if len(image) > 0 {
		if err := checkAppIcon(image); err != nil {
			return err
		}
		image = bytes.Clone(image)
	}
	enableService(cx.rt.tree, driver.AppIconEnabler.EnableAppIcon)
	cx.rt.app(driver.NewAppIconItem(image))
	return nil
}
