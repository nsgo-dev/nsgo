//go:build i18nlist

package main

import "github.com/nsgo-dev/nsgo/i18n"

func init() {
	formats = append(formats, func() string {
		return i18n.FormatList("de", []string{"a", "b", "c"}, i18n.Conjunction, i18n.LongWidth)
	})
}
