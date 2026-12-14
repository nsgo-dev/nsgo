package locales_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/devtools/locales"
)

func TestTraditionalChineseCatalogResolution(t *testing.T) {
	for _, tag := range []string{"zh-Hant", "zh-TW", "zh-HK"} {
		m := locales.In(tag)
		for _, c := range []struct {
			name, got, want string
		}{
			{"ButtonLabel", m.ButtonLabel(), "除錯"},
			{"Refresh", m.Refresh(), "重新整理"},
			{"Apply", m.Apply(), "套用"},
			{"TabProfiler", m.TabProfiler(), "效能"},
			{"WindowLabel", m.WindowLabel(2), "視窗 2"},
			{"SourceLabel", m.SourceLabel(), "原始碼"},
			{"CausalUnavailable", m.CausalUnavailable(), "因果鏈追蹤需要 dev 或 nsgodevtools 建置版本。"},
		} {
			if c.got != c.want {
				t.Errorf("%s in %s = %q, want %q", c.name, tag, c.got, c.want)
			}
		}
	}
}
