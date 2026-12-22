package moduletest

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// check.yml's required check Build and vet stands for the vets that run in parallel jobs: it runs even when one fails, as GitHub counts a skipped check as passed, and passes only when each passed or was skipped for a change that cannot affect it.
func TestBuildAndVetRequiresEveryVet(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(moduleRoot, ".github", "workflows", "check.yml"))
	if err != nil {
		t.Fatal(err)
	}
	type job struct {
		Name  string            `yaml:"name"`
		If    string            `yaml:"if"`
		Needs any               `yaml:"needs"`
		Env   map[string]string `yaml:"env"`
		Steps []struct {
			Env map[string]string `yaml:"env"`
			Run string            `yaml:"run"`
		} `yaml:"steps"`
	}
	var wf struct {
		Jobs map[string]job `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	gate := wf.Jobs["check"]
	if !strings.HasSuffix(gate.Name, "|| 'Build and vet' }}") {
		t.Errorf("job check is named %q, want the required check Build and vet", gate.Name)
	}
	if !strings.Contains(gate.If, "always()") {
		t.Errorf("Build and vet runs if %q, want always(): a failed vet would skip it, which counts as passed", gate.If)
	}
	if len(gate.Steps) != 1 {
		t.Fatalf("Build and vet has %d steps, want one", len(gate.Steps))
	}
	env := gate.Steps[0].Env
	needs, _ := gate.Needs.([]any)
	answer := regexp.MustCompile(`needs\.changes\.outputs\.(\w+)`)
	platforms := func(expr string) []string {
		var names []string
		for _, m := range answer.FindAllStringSubmatch(expr, -1) {
			names = append(names, m[1])
		}
		slices.Sort(names)
		return names
	}
	for id, j := range wf.Jobs {
		// The formatting and Apple's vet are required checks of their own.
		if id == "check" || id == "format" || id == "apple" {
			continue
		}
		key := strings.ToUpper(id)
		if !slices.Contains(needs, any(id)) || env[key] != "${{ needs."+id+".result }}" {
			t.Errorf("Build and vet does not check the result of job %s", id)
		}
		if unaffected := env[key+"_UNAFFECTED"]; !slices.Equal(platforms(j.If), platforms(unaffected)) {
			t.Errorf("job %s runs if %q, but Build and vet accepts its skip if %q", id, j.If, unaffected)
		}
		for _, name := range platforms(j.If) {
			if j.Env["NSGO_CHANGES_"+strings.ToUpper(name)] == "" {
				t.Errorf("job %s does not pass scoped.sh the answer for %s", id, name)
			}
		}
	}

	if runtime.GOOS == "windows" {
		t.Skip("the step runs under bash on Linux")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	for _, tc := range []struct {
		name                                   string
		changes, primary, secondary, tagsets   string
		secondaryUnaffected, tagsetsUnaffected string
		pass                                   bool
	}{
		{"every vet passed", "success", "success", "success", "success", "false", "false", true},
		{"docs only", "success", "success", "skipped", "skipped", "true", "true", true},
		{"Android only", "success", "success", "skipped", "success", "true", "false", true},
		{"primary failed", "success", "failure", "success", "success", "false", "false", false},
		{"primary skipped", "success", "skipped", "success", "success", "false", "false", false},
		{"secondary failed", "success", "success", "failure", "success", "false", "false", false},
		{"tag sets failed", "success", "success", "success", "failure", "false", "false", false},
		{"tag sets cancelled", "success", "success", "success", "cancelled", "false", "false", false},
		{"skipped though affected", "success", "success", "skipped", "success", "false", "false", false},
		{"changes failed", "failure", "success", "skipped", "skipped", "false", "false", false},
	} {
		cmd := exec.Command("bash", "-c", gate.Steps[0].Run)
		cmd.Env = append(os.Environ(), "CHANGES="+tc.changes, "PRIMARY="+tc.primary, "SECONDARY="+tc.secondary, "TAGSETS="+tc.tagsets,
			"SECONDARY_UNAFFECTED="+tc.secondaryUnaffected, "TAGSETS_UNAFFECTED="+tc.tagsetsUnaffected)
		out, err := cmd.CombinedOutput()
		if (err == nil) != tc.pass {
			t.Errorf("%s: Build and vet passes = %v, want %v\n%s", tc.name, err == nil, tc.pass, out)
		}
	}
}
