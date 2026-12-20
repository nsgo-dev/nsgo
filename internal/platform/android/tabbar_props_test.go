//go:build android || nsgoandroidhost

package android

import "testing"

func TestTabBarViewPropsLabelVisibility(t *testing.T) {
	var bar tabBar
	for _, v := range []string{"visible", "hidden"} {
		props := bar.ViewProps("labelVisibility", v)
		if len(props) != 1 || props[0].Name != "labelVisibility" || props[0].Value != v {
			t.Fatalf("ViewProps(labelVisibility, %q) = %+v", v, props)
		}
	}
}
