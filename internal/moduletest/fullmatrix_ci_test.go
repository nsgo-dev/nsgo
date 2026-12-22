package moduletest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// matrixNeed matches a test's fullmatrix.Needs and its first target, the job's that covers it.
var matrixNeed = regexp.MustCompile(`fullmatrix\.Needs\(\w+, ("[^"]+"|fullmatrix\.\w+)`)

// Each test that builds for another target, tag set or module runs in CI: some workflow step runs its package with NSGO_FULL_MATRIX_ONLY naming its first target and NSGO_FULL_MATRIX building it, as every package's default run builds its own system alone.
func TestCrossTargetTestsRunInCI(t *testing.T) {
	owners := map[string][]string{} // package ("./cmd/nsgo") to first targets, "*" for fullmatrix.Builds
	err := filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") && path != moduleRoot) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, "_test.go") || strings.Contains(path, "internal/fullmatrix") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(moduleRoot, filepath.Dir(path))
		pkg := "./" + filepath.ToSlash(rel)
		for _, m := range matrixNeed.FindAllStringSubmatch(string(data), -1) {
			owner := strings.Trim(m[1], `"`)
			owner = strings.ToLower(strings.TrimPrefix(owner, "fullmatrix."))
			owners[pkg] = append(owners[pkg], owner)
		}
		if strings.Contains(string(data), "fullmatrix.Builds(") {
			owners[pkg] = append(owners[pkg], "*")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(owners) == 0 {
		t.Fatal("found no test that uses fullmatrix.Needs or fullmatrix.Builds")
	}

	type step struct {
		file, name   string
		only, matrix []string
		packages     []string
	}
	var steps []step
	workflows, _ := filepath.Glob(filepath.Join(moduleRoot, ".github", "workflows", "*.yml"))
	for _, path := range workflows {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var wf struct {
			Jobs map[string]struct {
				Steps []struct {
					Name string            `yaml:"name"`
					Env  map[string]string `yaml:"env"`
					Run  string            `yaml:"run"`
				} `yaml:"steps"`
			} `yaml:"jobs"`
		}
		if err := yaml.Unmarshal(data, &wf); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for _, job := range wf.Jobs {
			for _, s := range job.Steps {
				only, ok := s.Env["NSGO_FULL_MATRIX_ONLY"]
				if !ok {
					continue
				}
				var pkgs []string
				for _, field := range strings.FieldsFunc(s.Run, func(r rune) bool { return r == ' ' || r == '\n' || r == '\'' || r == '"' }) {
					if strings.HasPrefix(field, "./") {
						pkgs = append(pkgs, strings.TrimSuffix(field, "/..."))
					}
				}
				matrix := matrixList(s.Env["NSGO_FULL_MATRIX"])
				if strings.Contains(s.Run, ".github/scripts/scoped.sh matrix") {
					// It builds whatever the change can affect, everything for a change to shared code.
					matrix = []string{"1"}
				}
				steps = append(steps, step{
					file: filepath.Base(path), name: s.Name,
					only:     matrixList(only),
					matrix:   matrix,
					packages: pkgs,
				})
			}
		}
	}

	for pkg, firsts := range owners {
		slices.Sort(firsts)
		for _, owner := range slices.Compact(firsts) {
			covered := slices.ContainsFunc(steps, func(s step) bool {
				if !slices.Contains(s.packages, pkg) {
					return false
				}
				if owner == "*" {
					return matrixNames(s.only, "1")
				}
				return matrixNames(s.only, owner) && matrixNames(s.matrix, owner)
			})
			if !covered {
				t.Errorf("no workflow step runs %s's tests that build %s: give one NSGO_FULL_MATRIX_ONLY and NSGO_FULL_MATRIX naming it, as the platform job that covers it", pkg, owner)
			}
		}
	}
}

// matrixList returns the entries of an NSGO_FULL_MATRIX value, or of every quoted value in a workflow expression choosing one.
func matrixList(v string) []string {
	if !strings.Contains(v, "${{") {
		return strings.Split(v, ",")
	}
	var entries []string
	for _, m := range regexp.MustCompile(`'([^']*)'`).FindAllStringSubmatch(v, -1) {
		entries = append(entries, strings.Split(m[1], ",")...)
	}
	return entries
}

// matrixNames reports whether entries name target as fullmatrix reads them: 1 or all for everything, a GOOS for its every GOARCH.
func matrixNames(entries []string, target string) bool {
	goos, _, pair := strings.Cut(target, "/")
	for _, e := range entries {
		if e == "1" || e == "all" || e == target || pair && e == goos {
			return true
		}
	}
	return false
}

// The device end-to-end tests of cmd/nsgo build for the device's system and declare no targets, as an environment variable opts into them, so a step that runs them names the system in NSGO_FULL_MATRIX or the guard refuses their builds. Pull requests skip those jobs.
func TestDeviceEndToEndStepsNameTheirTarget(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(moduleRoot, ".github", "workflows", "test.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var wf struct {
		Jobs map[string]struct {
			Steps []struct {
				Name string            `yaml:"name"`
				Env  map[string]string `yaml:"env"`
				With map[string]string `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	var android, ios int
	for _, job := range wf.Jobs {
		for _, s := range job.Steps {
			if s.Env["NSGO_SIMULATOR_E2E"] != "" {
				ios++
				if !matrixNames(matrixList(s.Env["NSGO_FULL_MATRIX"]), "ios") {
					t.Errorf("step %q runs simulator end-to-end tests without ios in NSGO_FULL_MATRIX", s.Name)
				}
			}
			for line := range strings.Lines(s.With["script"]) {
				if strings.Contains(line, "NSGO_ANDROID_E2E=1") {
					android++
					if !strings.Contains(line, "NSGO_FULL_MATRIX=android ") {
						t.Errorf("step %q runs an Android end-to-end test without NSGO_FULL_MATRIX=android: %s", s.Name, strings.TrimSpace(line))
					}
				}
			}
		}
	}
	if android == 0 || ios == 0 {
		t.Fatalf("found %d Android and %d simulator end-to-end commands in test.yml, want some of each", android, ios)
	}
}
