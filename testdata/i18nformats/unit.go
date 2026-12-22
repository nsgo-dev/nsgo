//go:build i18nunit

package main

import "github.com/nsgo-dev/nsgo/i18n"

func init() {
	formats = append(formats, func() string { return i18n.FormatUnit("de", 3, "hour", i18n.LongWidth) })
}
