//go:build i18ndate

package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/i18n"
)

func init() {
	formats = append(formats, func() string {
		return i18n.FormatDate("de", time.Now(), i18n.DateOptions{Date: i18n.MediumStyle})
	})
}
