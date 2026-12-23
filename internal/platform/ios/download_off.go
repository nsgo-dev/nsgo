//go:build ios && (tvos || nsgo_nodownloads)

package ios

import "github.com/ebitengine/purego/objc"

func configureDownloads() {}

func handleDownloadEvents(objc.ID, objc.ID) bool { return false }
