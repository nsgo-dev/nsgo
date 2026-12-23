package locales_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/mobile/locales"
)

func TestTraditionalChineseCatalogResolution(t *testing.T) {
	for _, tag := range []string{"zh-Hant", "zh-TW", "zh-HK"} {
		m := locales.In(tag)
		for _, c := range []struct {
			name, got, want string
		}{
			{"TabBadgeNew", m.TabBadgeNew(), "有新內容"},
			{"HeaderBadgeNew", m.HeaderBadgeNew(), "有新項目"},
			{"ShareSaved", m.ShareSaved("Clips"), "已儲存。開啟Clips以繼續。"},
			{"ShareFailed", m.ShareFailed("Clips"), "Clips無法接收此內容，請再分享一次。"},
			{"ShareTooLarge", m.ShareTooLarge(), "一次分享的內容過多。請分享較少或較小的項目。"},
			{"ShareDone", m.ShareDone(), "完成"},
			{"ShareCancel", m.ShareCancel(), "取消"},
		} {
			if c.got != c.want {
				t.Errorf("%s in %s = %q, want %q", c.name, tag, c.got, c.want)
			}
		}
	}
}
