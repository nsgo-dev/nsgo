package nsgotest

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// BackgroundTimeHold is background time the app holds: the ID that tells it from the app's others, and the reason it gave.
type BackgroundTimeHold struct {
	ID     uint32
	Reason string
}

// ExpireBackgroundTime takes back the time of every hold in BackgroundTimeHolds, as iOS does once the app used up its time in the background, so each one's expired function runs, and settles. It fails the test when the app holds none.
func (a *App) ExpireBackgroundTime() {
	a.t.Helper()
	a.step("expireBackgroundTime()")
	if len(a.BackgroundTimeHolds) == 0 {
		a.t.Fatal("nsgotest: the app holds no background time to expire")
	}
	for _, hold := range slices.Clone(a.BackgroundTimeHolds) {
		a.dispatch(driver.Event{Kind: driver.EventBackgroundTimeExpired, Count: hold.ID})
	}
}
