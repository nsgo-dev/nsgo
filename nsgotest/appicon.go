package nsgotest

import (
	"bytes"
	"errors"
	"io/fs"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// readAppIcon answers an ItemReadAppIcon in headless tests from App.AppIcon.
func (a *App) readAppIcon(count uint32, appID string) driver.Event {
	ev := driver.Event{Kind: driver.EventAppIcon, Count: count}
	if a.AppIcon == nil {
		ev.Text = driver.AppIconNotFound
		return ev
	}
	data, err := a.AppIcon(appID)
	switch {
	case err == nil:
		ev.Data = bytes.Clone(data)
	case errors.Is(err, errors.ErrUnsupported):
		ev.Text = driver.AppIconUnsupported
	case errors.Is(err, fs.ErrNotExist):
		ev.Text = driver.AppIconNotFound
	default:
		ev.Text = err.Error()
	}
	return ev
}
