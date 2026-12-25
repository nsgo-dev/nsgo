package locales_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base/terminal/locales"
)

func TestTraditionalChineseCatalogResolution(t *testing.T) {
	for _, tag := range []string{"zh-Hant", "zh-TW", "zh-HK"} {
		m := locales.In(tag)
		for _, c := range []struct {
			name, got, want string
		}{
			{"ProcessExited", m.ProcessExited(), "[程序已結束]"},
			{"ProcessExitedWithCode", m.ProcessExitedWithCode(1), "[程序已結束，結束代碼 1]"},
			{"Disconnected", m.Disconnected(), "[已中斷連線]"},
			{"Copy", m.Copy(), "複製"},
			{"Paste", m.Paste(), "貼上"},
			{"Clear", m.Clear(), "清除"},
		} {
			if c.got != c.want {
				t.Errorf("%s in %s = %q, want %q", c.name, tag, c.got, c.want)
			}
		}
	}
}
