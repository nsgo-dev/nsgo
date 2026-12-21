package main

import (
	"context"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDevAndBuildPanelOverlayInjection(t *testing.T) {
	// The app picks its encoding/json, so a release's build lists no packages for it, which this module-less fixture could not.
	t.Setenv("GOEXPERIMENT", "jsonv2")
	dir := t.TempDir()
	yamlText := "name: PanelApp\nid: dev.example.panel\ndev:\n  panel: true\n"
	if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(yamlText), 0o644); err != nil {
		t.Fatal(err)
	}
	mainGo := "package main\n\nimport (\n\t\"github.com/nsgo-dev/nsgo\"\n\t\"github.com/nsgo-dev/nsgo/core\"\n)\n\nfunc main() { nsgo.Run(func(*core.Scope) core.Node { return core.Text{Content: \"ok\"} }) }\n"
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(mainGo), 0o644); err != nil {
		t.Fatal(err)
	}

	readOverlay := func(t *testing.T, args []string) (hasTag bool, panelSrc string) {
		t.Helper()
		for i := range args {
			if args[i] == "-tags" && i+1 < len(args) {
				if slices.Contains(strings.Split(args[i+1], ","), "nsgodevtools") {
					hasTag = true
				}
			}
			if args[i] == "-overlay" && i+1 < len(args) {
				raw, err := os.ReadFile(args[i+1])
				if err != nil {
					t.Fatalf("read overlay: %v", err)
				}
				var ov struct {
					Replace map[string]string `json:"Replace"`
				}
				if err := json.Unmarshal(raw, &ov); err != nil {
					t.Fatalf("unmarshal overlay: %v", err)
				}
				for dst, src := range ov.Replace {
					if filepath.Base(dst) == "zz_nsgo_devpanel.go" {
						b, err := os.ReadFile(src)
						if err != nil {
							t.Fatalf("read devpanel overlay file: %v", err)
						}
						panelSrc = string(b)
					}
				}
			}
		}
		return hasTag, panelSrc
	}

	t.Run("nsgo.yaml dev.panel injects into dev build", func(t *testing.T) {
		p, err := load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if !p.Dev.Panel {
			t.Fatal("load did not read dev.panel: true")
		}
		p.devClient = true
		cmd, done, err := goBuildCommand(context.Background(), p, filepath.Join(dir, "out"), nil, buildExtra{})
		if err != nil {
			t.Fatal(err)
		}
		defer done()
		hasTag, src := readOverlay(t, cmd.Args)
		if !hasTag || !strings.Contains(src, `import _ "github.com/nsgo-dev/nsgo/devtools"`) {
			t.Fatalf("dev.panel build: hasTag=%v, src=%q", hasTag, src)
		}
	})

	t.Run("dev -panel=false overrides nsgo.yaml dev.panel", func(t *testing.T) {
		p, err := load(dir)
		if err != nil {
			t.Fatal(err)
		}
		fs := flag.NewFlagSet("dev", flag.ContinueOnError)
		f := bindDevFlags(fs)
		if err := fs.Parse([]string{"-panel=false"}); err != nil {
			t.Fatal(err)
		}
		f.apply(p)
		p.devClient = true
		cmd, done, err := goBuildCommand(context.Background(), p, filepath.Join(dir, "out"), nil, buildExtra{})
		if err != nil {
			t.Fatal(err)
		}
		defer done()
		hasTag, src := readOverlay(t, cmd.Args)
		if hasTag || src != "" {
			t.Fatalf("dev -panel=false should omit panel: hasTag=%v, src=%q", hasTag, src)
		}
	})

	t.Run("dev -release omits panel even when dev.panel is true", func(t *testing.T) {
		p, err := load(dir)
		if err != nil {
			t.Fatal(err)
		}
		p.devClient = true
		p.Release = true
		cmd, done, err := goBuildCommand(context.Background(), p, filepath.Join(dir, "out"), nil, buildExtra{})
		if err != nil {
			t.Fatal(err)
		}
		defer done()
		hasTag, src := readOverlay(t, cmd.Args)
		if hasTag || src != "" {
			t.Fatalf("dev -release should omit panel: hasTag=%v, src=%q", hasTag, src)
		}
	})

	t.Run("build omits panel by default even when dev.panel is true", func(t *testing.T) {
		p, err := load(dir)
		if err != nil {
			t.Fatal(err)
		}
		p.Release = true
		cmd, done, err := goBuildCommand(context.Background(), p, filepath.Join(dir, "out"), nil, buildExtra{})
		if err != nil {
			t.Fatal(err)
		}
		defer done()
		hasTag, src := readOverlay(t, cmd.Args)
		if hasTag || src != "" {
			t.Fatalf("default build should omit panel: hasTag=%v, src=%q", hasTag, src)
		}
	})

	t.Run("build -panel embeds panel and nsgodevtools tag", func(t *testing.T) {
		p, err := load(dir)
		if err != nil {
			t.Fatal(err)
		}
		fs := flag.NewFlagSet("build", flag.ContinueOnError)
		f := bindBuildFlags(fs)
		if err := fs.Parse([]string{"-panel"}); err != nil {
			t.Fatal(err)
		}
		f.apply(p)
		p.Release = true
		cmd, done, err := goBuildCommand(context.Background(), p, filepath.Join(dir, "out"), nil, buildExtra{})
		if err != nil {
			t.Fatal(err)
		}
		defer done()
		hasTag, src := readOverlay(t, cmd.Args)
		if !hasTag || !strings.Contains(src, `import _ "github.com/nsgo-dev/nsgo/devtools"`) {
			t.Fatalf("build -panel: hasTag=%v, src=%q", hasTag, src)
		}
	})
}
