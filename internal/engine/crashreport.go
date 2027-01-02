package engine

import (
	"io"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

type crashReportStoreAdapter struct {
	store driver.CrashReportStore
}

func (a crashReportStoreAdapter) Pending() ([]core.StoredCrashReport, error) {
	reports, err := a.store.Pending()
	if err != nil || len(reports) == 0 {
		return nil, err
	}
	out := make([]core.StoredCrashReport, 0, len(reports))
	for _, r := range reports {
		out = append(out, core.StoredCrashReport{
			ID:       r.ID,
			Platform: r.Platform,
			Version:  r.Version,
			Build:    r.Build,
			Kind:     r.Kind,
			Time:     r.Time,
		})
	}
	return out, nil
}

func (a crashReportStoreAdapter) Open(id string) (io.ReadCloser, error) {
	return a.store.Open(id)
}

func (a crashReportStoreAdapter) Acknowledge(id string) error {
	return a.store.Acknowledge(id)
}

// WrapCrashReportStore adapts a driver.CrashReportStore to core.CrashReportStore.
func WrapCrashReportStore(store driver.CrashReportStore) core.CrashReportStore {
	if store == nil {
		return nil
	}
	return crashReportStoreAdapter{store: store}
}
