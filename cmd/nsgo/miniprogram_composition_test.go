package main

import (
	"strings"
	"testing"
)

// TestMiniProgramCompositionEvents verifies that both WeChat/QQ/Douyin and
// Alipay nsgo-node components wire IME composition events on <input> and
// <textarea>, report compose start/update/end, ignore read-only fields, and end
// an active composition before blur.
func TestMiniProgramCompositionEvents(t *testing.T) {
	for _, host := range []string{"wechat", "alipay"} {
		t.Run(host, func(t *testing.T) {
			vm := runNodeComponent(t, host, `{ id: 4, v: 'a', fd: {} }`, false)
			got, err := vm.RunString(`
				self.onCompositionStart({ detail: { data: 'n' } })
				self.onCompositionUpdate({ detail: { data: 'ni' } })
				self.onCompositionEnd({ detail: { data: '你' } })
				self.onCompositionStart({ detail: { value: 'hao' } })
				self.onBlur()
				JSON.stringify(sent)
			`)
			if err != nil {
				t.Fatal(err)
			}
			want := `[["compose",4,true,"n"],["compose",4,true,"ni"],["compose",4,false,""],["compose",4,true,"hao"],["compose",4,false,""],["blur",4]]`
			if got.String() != want {
				t.Fatalf("%s composition events = %s, want %s", host, got.String(), want)
			}

			ro := runNodeComponent(t, host, `{ id: 4, v: 'ro', fd: { ro: true } }`, false)
			got, err = ro.RunString(`
				self.onCompositionStart({ detail: { data: 'n' } })
				self.onCompositionUpdate({ detail: { data: 'ni' } })
				self.onCompositionEnd({})
				JSON.stringify(sent)
			`)
			if err != nil {
				t.Fatal(err)
			}
			if got.String() != `[]` {
				t.Fatalf("%s read-only composition sent %s, want []", host, got.String())
			}
		})
	}

	for _, tc := range []struct {
		file  string
		attrs []string
	}{
		{
			"miniprogram/wechat/components/nsgo-node/index.wxml",
			[]string{
				`bindkeyboardcompositionstart="onCompositionStart"`,
				`bindkeyboardcompositionupdate="onCompositionUpdate"`,
				`bindkeyboardcompositionend="onCompositionEnd"`,
			},
		},
		{
			"miniprogram/alipay/components/nsgo-node/index.axml",
			[]string{
				`onCompositionStart="onCompositionStart"`,
				`onCompositionUpdate="onCompositionUpdate"`,
				`onCompositionEnd="onCompositionEnd"`,
			},
		},
	} {
		data, err := miniprogramRuntime.ReadFile(tc.file)
		if err != nil {
			t.Fatal(err)
		}
		markup := string(data)
		for _, attr := range tc.attrs {
			if n := strings.Count(markup, attr); n != 2 {
				t.Errorf("%s has %d occurrences of %s, want 2 (textarea and input)", tc.file, n, attr)
			}
		}
	}
}
