package harmony

import (
	"strings"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

// TestHostDrawsTheFontsOwnForms checks that the host turns off locl for a text whose Han forms are its font's own, wherever ArkUI takes a font feature, and draws a placeholder in the field's font.
func TestHostDrawsTheFontsOwnForms(t *testing.T) {
	bridge, err := templates.ReadFile("templates/entry/src/main/ets/pages/HostBridge.ets")
	if err != nil {
		t.Fatal(err)
	}
	code := api.Transform(string(bridge), api.TransformOptions{Loader: api.LoaderTS, Format: api.FormatIIFE, GlobalName: "bridge"})
	if len(code.Errors) > 0 {
		t.Fatal(code.Errors)
	}
	vm := jsvm.New()
	if _, err := vm.RunString(string(code.Code)); err != nil {
		t.Fatal(err)
	}
	ok, err := vm.RunString(`bridge.fontFeatureOf(true) === '"locl" 0' && bridge.fontFeatureOf(false) === '"locl" 1'`)
	if err != nil || !ok.ToBoolean() {
		t.Errorf("fontFeatureOf: %v, %v", ok, err)
	}

	page, err := templates.ReadFile("templates/entry/src/main/ets/pages/Index.ets")
	if err != nil {
		t.Fatal(err)
	}
	for want, n := range map[string]int{
		".fontFeature(fontFeatureOf(v.ownForms))":                                   3, // plain text, TextInput, and document TextArea
		".fontFeature(fontFeatureOf(this.runs.some((r: TextRun) => r.l === true)))": 1,
		".placeholderFont({ size: v.fs, weight: v.fw, family: v.family, style: ":    2, // TextInput and document TextArea
		"v.ownForms = o.length > 16 && o[16] as boolean;":                           1,
		"v.ownForms = o.length > 26 && o[26] as boolean;":                           1,
	} {
		if got := strings.Count(string(page), want); got != n {
			t.Errorf("Index.ets has %q %d times, want %d", want, got, n)
		}
	}
}
