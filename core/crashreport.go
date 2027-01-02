package core

import (
	"io"
	"time"

	"github.com/nsgo-dev/nsgo/internal/crashreport"
)

// CrashReport describes a diagnostic kept by an earlier process or launch.
type CrashReport struct {
	// Version and Build identify the app that crashed.
	Version, Build string
	// Platform is the operating system or host target, such as darwin, ios,
	// android, windows, web or miniprogram_wechat.
	Platform string
	// Kind is go, objective-c, java, seh or js.
	Kind string
	// Time is when the report was written.
	Time time.Time

	report crashreport.Report
	store  CrashReportStore
	id     string
}

// CrashReports lists the app's pending crash reports, oldest first. It
// returns an empty list on targets without a crash report store or logs
// directory.
func (cx *Scope) CrashReports() ([]CrashReport, error) {
	if store := cx.rt.crashReports; store != nil {
		reports, err := store.Pending()
		if err != nil || len(reports) == 0 {
			return nil, err
		}
		result := make([]CrashReport, 0, len(reports))
		for _, r := range reports {
			result = append(result, CrashReport{
				Version:  r.Version,
				Build:    r.Build,
				Platform: r.Platform,
				Kind:     r.Kind,
				Time:     r.Time,
				store:    store,
				id:       r.ID,
			})
		}
		return result, nil
	}
	reports, err := crashreport.Pending(cx.LogsDir())
	if err != nil || len(reports) == 0 {
		return nil, err
	}
	result := make([]CrashReport, 0, len(reports))
	for _, r := range reports {
		result = append(result, CrashReport{Version: r.Version, Build: r.Build, Platform: r.Platform, Kind: r.Kind, Time: r.Time, report: r})
	}
	return result, nil
}

// Open opens the diagnostic text. The caller closes the reader when done.
func (r CrashReport) Open() (io.ReadCloser, error) {
	if r.store != nil {
		return r.store.Open(r.id)
	}
	return r.report.Open()
}

// Acknowledge removes the report from persistent storage.
func (r CrashReport) Acknowledge() error {
	if r.store != nil {
		return r.store.Acknowledge(r.id)
	}
	return r.report.Acknowledge()
}
