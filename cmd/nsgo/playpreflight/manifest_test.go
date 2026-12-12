package playpreflight

import "testing"

func TestAttrSDKKeepsFallbackPastInt32(t *testing.T) {
	attr := func(v string) []xmlAttr {
		return []xmlAttr{{name: "minSdkVersion", value: v, hasValue: true}}
	}
	for _, c := range []struct {
		value string
		want  int
	}{
		{"24", 24},
		{"0x24", 0x24},
		{"4294967296", 7},
		{"-4294967296", 7},
	} {
		if got := attrSDK(attr(c.value), "minSdkVersion", 7); got != c.want {
			t.Errorf("attrSDK(%q) = %d, want %d", c.value, got, c.want)
		}
	}
	if got := attrSDK(nil, "minSdkVersion", 7); got != 7 {
		t.Errorf("attrSDK(missing) = %d, want 7", got)
	}
}
