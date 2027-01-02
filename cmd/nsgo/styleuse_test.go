package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// stylePackage writes files into a package and returns it as go list does.
func stylePackage(t *testing.T, importPath string, depOnly bool, imports []string, files ...string) licensePackage {
	t.Helper()
	pkg := licensePackage{ImportPath: importPath, Dir: t.TempDir(), DepOnly: depOnly, Imports: imports}
	for i, src := range files {
		name := string(rune('a'+i)) + ".go"
		if err := os.WriteFile(filepath.Join(pkg.Dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		pkg.GoFiles = append(pkg.GoFiles, name)
	}
	return pkg
}

// TestStyleUseIgnoresLookalikes checks that a game keeps neither Tailwind nor glass for words that only look like theirs: names holding them, comments, strings and NSGo's own gamepad package.
func TestStyleUseIgnoresLookalikes(t *testing.T) {
	gamepadDir, err := filepath.Abs(filepath.Join("..", "..", "gamepad"))
	if err != nil {
		t.Fatal(err)
	}
	gamepad := licensePackage{ImportPath: nsgoModule + "/gamepad", Dir: gamepadDir, DepOnly: true, Imports: []string{"sync"}}
	entries, err := os.ReadDir(gamepadDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".go") && !strings.HasSuffix(e.Name(), "_test.go") {
			gamepad.GoFiles = append(gamepad.GoFiles, e.Name())
		}
	}
	sound := stylePackage(t, "github.com/nsgo-dev/nsgo-game/pkg/sound", true, []string{nsgoModule + "/audio"}, `package sound
import "github.com/nsgo-dev/nsgo/audio"
type Material int
const AcousticMaterialGlass Material = 1
type Analyzer struct{ Toasts, Classic int }
func (a Analyzer) Classify() Material { a.Toasts++; return AcousticMaterialGlass }
var _ = Analyzer{Toasts: 1, Classic: 2}.Classify()
var _ audio.Voice
`)
	app := stylePackage(t, "example.com/game", false, []string{corePath, gamepad.ImportPath, sound.ImportPath, nsgoModule + "/icons/lucide"}, `package main
import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo-game/pkg/sound"
)
// Class, Glass and Toast in a comment are no use of them.
var _ = core.Text{Content: "Class Glass Toast"}
var _ = lucide.GlassWater
var _ = sound.AcousticMaterialGlass
var _ gamepad.Button
`)
	if got := listedPackagesCoreFeatures([]licensePackage{gamepad, sound, app}, nil); got.tailwind || got.glass {
		t.Errorf("tailwind = %v and glass = %v, want neither", got.tailwind, got.glass)
	}
}

func TestStyleUseFound(t *testing.T) {
	const imports = `import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/ui/chat"
)
`
	for _, tc := range []struct {
		name, src       string
		tailwind, glass bool
	}{
		{"class field", imports + `var _ = core.View{Class: "p-4"}`, true, false},
		{"class assigned", imports + `func f(v *core.View) { v.Class = "p-4" }`, true, false},
		{"class function", imports + `var _ = core.View{ClassFunc: nil}`, true, false},
		{"part's class", imports + `var _ = base.Select{PopupClass: "p-4"}`, true, false},
		{"element's class", imports + `var _ = (*core.Element).SetClassList`, true, false},
		{"tailwind theme", imports + `var _ = core.Theme{Tailwind: nil}`, true, false},
		{"form section", imports + `var _ = ui.FormSection{}`, true, false},
		{"settings", imports + `var _ = ui.Settings{}`, true, false},
		{"type alias", imports + `type box = core.View
var _ = box{Class: "p-4"}`, true, false},
		{"import alias", `import kit "github.com/nsgo-dev/nsgo/ui"
var _ = kit.Toasts{}`, false, true},
		{"dot import", `import . "github.com/nsgo-dev/nsgo/core"
var _ = View{Class: "p-4", Style: Style{GlassEffect: GlassRegular}}`, true, true},
		{"dot import of toasts", `import . "github.com/nsgo-dev/nsgo/ui"
var _ = NewToaster`, false, true},
		{"glass effect", imports + `var _ = core.Style{GlassEffect: 1}`, false, true},
		{"glass value", imports + `var _ = core.GlassClear`, false, true},
		{"composer's glass", imports + `var _ = chat.Composer{Glass: true}`, false, true},
		{"finish", imports + `func f(cx *core.Scope) { _ = ui.FinOf(cx).Glass() }`, false, true},
		{"glass panel", imports + `var _ = chat.GlassPanel{}`, false, true},
		{"floating conversation", imports + `var _ = chat.FloatingConversation{}`, false, true},
		{"scroll view", imports + `var _ = ui.ScrollView{}`, false, true},
		{"split view", imports + `var _ = ui.SplitView{}`, false, true},
		{"toast", imports + `var _ = ui.ToastError`, false, true},
		{"file that does not parse", imports + `var _ = core.View{Class: Glass`, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pkg := stylePackage(t, "example.com/app", false, []string{corePath}, "package main\n"+tc.src+"\n")
			got := listedPackagesCoreFeatures([]licensePackage{pkg}, nil)
			if got.tailwind != tc.tailwind || got.glass != tc.glass {
				t.Errorf("tailwind = %v and glass = %v, want %v and %v", got.tailwind, got.glass, tc.tailwind, tc.glass)
			}
		})
	}
}

// TestStyleUseThroughAliasedPackage checks an app that sets NSGo's fields through another package's aliases, importing no NSGo package itself.
func TestStyleUseThroughAliasedPackage(t *testing.T) {
	kit := stylePackage(t, "example.com/kit", true, []string{corePath}, `package kit
import "github.com/nsgo-dev/nsgo/core"
type (
	View  = core.View
	Style = core.Style
	Image = core.Image
)
`)
	page := stylePackage(t, "example.com/page", true, []string{kit.ImportPath}, `package page
import "example.com/kit"
var _ = kit.View{Class: "p-4", Style: kit.Style{GlassInteractive: true}}
`)
	got := listedPackagesCoreFeatures([]licensePackage{kit, page}, nil)
	if !got.tailwind || !got.glass {
		t.Errorf("tailwind = %v and glass = %v, want both", got.tailwind, got.glass)
	}
}

// TestStyleUseNamesTracked guards the names styleuse.go looks for: the framework's packages are not scanned, so a component that sets classes or glass of its own must be named there.
func TestStyleUseNamesTracked(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	ownClass := regexp.MustCompile(`\b\w*Class: *"`)
	ownGlass := regexp.MustCompile(`\bGlassEffect: *core\.`)
	var classes, glass []string
	for _, root := range []string{"base", "ui", "desktop", "mobile", "icons", "updater"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, root), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(repoRoot, path)
			if err != nil {
				return err
			}
			if ownClass.Match(data) {
				classes = append(classes, filepath.ToSlash(rel))
			}
			if ownGlass.Match(data) {
				glass = append(glass, filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"ui/formsection.go"}; !slices.Equal(classes, want) {
		t.Errorf("framework files with classes of their own = %v, want %v; name a new component in tailwindComponents", classes, want)
	}
	if want := []string{"ui/chat/conversation.go", "ui/splitview.go"}; !slices.Equal(glass, want) {
		t.Errorf("framework files with glass of their own = %v, want %v; name a new component in glassWords", glass, want)
	}
	for name, want := range map[string]bool{
		"Class": true, "ClassFunc": true, "PopupClass": true, "SetClassList": true, "LabelLineClassOf": true, "JoinClasses": true, "UnknownClasses": true,
		"Classic": false, "Classify": false, "Subclassed": false, "TransportClassic": false, "ClassicClass": true,
	} {
		if got := hasWord(name, tailwindWords); got != want {
			t.Errorf("hasWord(%q) = %v, want %v", name, got, want)
		}
	}
}
