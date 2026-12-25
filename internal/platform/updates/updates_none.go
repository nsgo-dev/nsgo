//go:build nsgo_noupdates

package updates

import (
	"context"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Answer dispatches find's result synchronously for nsgo_noupdates builds,
// where update checks resolve immediately to the disabled channel state without
// linking encoding/json, encoding/xml, golang.org/x/net/html or imageload.
func Answer(id uint32, find func(context.Context) driver.Update, dispatch func(driver.Event)) {
	u := find(context.Background())
	dispatch(driver.Event{Kind: driver.EventUpdate, Count: id, Data: &u})
}

func Find(_ context.Context, c Config, _ driver.UpdateRequest) driver.Update {
	return c.Reply(false)
}

func FindInAppStore(_ context.Context, c Config, _ string) driver.Update {
	return c.Reply(true)
}

func FindInMacAppStore(_ context.Context, c Config, _ string) driver.Update {
	return c.Reply(true)
}

func ChannelFeed(feed, _ string) string { return feed }
