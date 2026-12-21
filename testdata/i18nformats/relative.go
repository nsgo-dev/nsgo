//go:build i18nrelative

package main

import "github.com/nsgo-dev/nsgo/i18n"

func init() {
	formats = append(formats, func() string {
		return i18n.FormatRelativeTime("de", -1, i18n.Days, i18n.RelativeOptions{Named: true})
	})
}
