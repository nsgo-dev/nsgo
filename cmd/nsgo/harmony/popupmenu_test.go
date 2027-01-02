package harmony_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestHostShowsPopupMenus checks the ArkTS host's wiring for ItemPopupMenu, which only the SDK's Previewer or a device runs: the page mounts PopupMenuView, answers the names surface.event reads, renders icons (startIcon / asset PixelMap with template tinting), shortcuts (labelInfo) and subtitles (customItem), and keeps the menu's builder on the component itself, as a global one has no this once a submenu builds from it.
func TestHostShowsPopupMenus(t *testing.T) {
	pages := filepath.Join("templates", "entry", "src", "main", "ets", "pages")
	index := read(t, filepath.Join(pages, "Index.ets"))
	for _, want := range []string{
		"PopupMenuView({",
		"json: this.popupMenu,",
		"this.send('menu', id, 0, 0, '')",
		"this.send('menuclosed', id, 0, 0, '')",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("Index.ets no longer has %q", want)
		}
	}
	menu := read(t, filepath.Join(pages, "PopupMenu.ets"))
	for _, want := range []string{
		"sub?: string;",
		"ic?: string;",
		"t?: boolean;",
		"sc?: string;",
		"opts.startIcon = icon;",
		"opts.labelInfo = e.sc;",
		"startIcon: this.startIconOf(e),",
		"builder: () => { this.items(e.s ?? []) }",
		"MenuItem(() => { this.customItem(e) })",
		".renderMode(ImageRenderMode.Template)",
		".fillColor($r('sys.color.icon_primary'))",
		".fontColor($r('sys.color.font_secondary'))",
		"getRawFileContentSync('web/resources/' + rel)",
		"this.releaseIcons();",
		".bindMenu(this.shown, this.items(this.spec.s), {",
		"onDisappear: () => { this.gone(); }",
	} {
		if !strings.Contains(menu, want) {
			t.Errorf("PopupMenu.ets no longer has %q", want)
		}
	}
	if strings.Contains(menu, "@Builder\nfunction") {
		t.Error("PopupMenu.ets has a global @Builder: a submenu built from one has no this")
	}
}
