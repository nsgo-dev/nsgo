//go:build i18ncollate

package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/i18n"
)

func init() {
	formats = append(formats, func() string {
		return fmt.Sprint(i18n.NewCollator("sv", i18n.CollateOptions{}).Compare("å", "z"))
	})
}
