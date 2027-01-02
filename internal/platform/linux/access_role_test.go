//go:build linux && !android

package linux

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPrepareRolesHandlesAccessibilityLabel(t *testing.T) {
	prevEnums := enums
	t.Cleanup(func() { enums = prevEnums })
	enums = map[string]map[string]int32{
		"role": {
			"generic": 15,
			"group":   18,
			"img":     20,
			"button":  3,
		},
	}

	w := &window{}
	w.prepareRoles(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindImage},
		{Kind: driver.ItemAccessibilityLabel, ID: 1, Value: "Logo"},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindView},
		{Kind: driver.ItemAccessibilityLabel, ID: 2, Value: "Banner"},
		{Kind: driver.ItemCreate, ID: 3, View: driver.KindImage},
		{Kind: driver.ItemViewProps, ID: 3, ViewProps: &driver.ViewProps{Label: "Initial"}},
		{Kind: driver.ItemAccessibilityLabel, ID: 3, Value: ""},
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindShader},
		{Kind: driver.ItemViewProps, ID: 4, ViewProps: &driver.ViewProps{Role: driver.RoleImage, Label: "Wave"}},
		{Kind: driver.ItemCreate, ID: 5, View: driver.KindShader},
		{Kind: driver.ItemViewProps, ID: 5, ViewProps: &driver.ViewProps{}},
	}})

	if got := w.roles[1]; got != 20 {
		t.Errorf("KindImage with ItemAccessibilityLabel role = %d, want 20 (img)", got)
	}
	if got := w.roles[2]; got != 18 {
		t.Errorf("KindView with ItemAccessibilityLabel role = %d, want 18 (group)", got)
	}
	if _, ok := w.roles[3]; ok {
		t.Errorf("KindImage cleared by ItemAccessibilityLabel got role %d, want generic (unset)", w.roles[3])
	}
	if got := w.roles[4]; got != 20 {
		t.Errorf("labelled KindShader role = %d, want 20 (img)", got)
	}
	if _, ok := w.roles[5]; ok {
		t.Errorf("unlabelled KindShader got role %d, want generic (unset)", w.roles[5])
	}
}

func TestRoleNickForIllustrationsAndOverrides(t *testing.T) {
	cases := []struct {
		name      string
		kind      driver.ViewKind
		props     driver.ViewProps
		pressable bool
		want      string
	}{
		{"unlabelled icon canvas", driver.KindCanvas, driver.ViewProps{}, false, "generic"},
		{"labelled icon canvas", driver.KindCanvas, driver.ViewProps{Role: driver.RoleImage, Label: "Search"}, false, "img"},
		{"unlabelled shader", driver.KindShader, driver.ViewProps{}, false, "generic"},
		{"labelled shader", driver.KindShader, driver.ViewProps{Role: driver.RoleImage, Label: "Glow"}, false, "img"},
		{"pressable unlabelled shader", driver.KindShader, driver.ViewProps{}, true, "button"},
		{"pressable labelled shader", driver.KindShader, driver.ViewProps{Role: driver.RoleImage, Label: "Glow"}, true, "img"},
		{"unlabelled raw image", driver.KindImage, driver.ViewProps{}, false, "generic"},
		{"labelled raw image", driver.KindImage, driver.ViewProps{Label: "Photo"}, false, "img"},
		{"explicit role override on unlabelled view", driver.KindView, driver.ViewProps{Role: driver.RoleButton}, false, "button"},
		{"explicit role override on labelled view", driver.KindView, driver.ViewProps{Role: driver.RoleButton, Label: "Save"}, false, "button"},
		{"plain unlabelled view", driver.KindView, driver.ViewProps{}, false, "generic"},
		{"plain labelled view", driver.KindView, driver.ViewProps{Label: "Status"}, false, "group"},
	}
	for _, tc := range cases {
		if got := roleNick(tc.kind, &tc.props, tc.pressable); got != tc.want {
			t.Errorf("%s: roleNick = %q, want %q", tc.name, got, tc.want)
		}
	}
}
