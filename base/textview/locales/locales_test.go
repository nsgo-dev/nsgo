package locales_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base/textview/locales"
)

func TestTraditionalChineseCatalogResolution(t *testing.T) {
	for _, tag := range []string{"zh-Hant", "zh-TW", "zh-HK"} {
		m := locales.In(tag)
		for _, c := range []struct {
			name, got, want string
		}{
			{"AlertNote", m.AlertNote(), "備註"},
			{"AlertTip", m.AlertTip(), "提示"},
			{"AlertImportant", m.AlertImportant(), "重要"},
			{"AlertWarning", m.AlertWarning(), "警告"},
			{"AlertCaution", m.AlertCaution(), "注意"},
		} {
			if c.got != c.want {
				t.Errorf("%s in %s = %q, want %q", c.name, tag, c.got, c.want)
			}
		}
	}
}
