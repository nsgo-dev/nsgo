package main

import (
	"os"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// check.yml splits -target all between a Linux job and a Mac one, as Apple's targets need Xcode, so a target added to targets must join one of its lists or no workflow vets it. The Linux job also names the experimental HarmonyOS target, which all leaves out, so its nsgoharmony backend is vetted too, and vets the primary terminal target and, for the platforms a pull request can affect, the remaining terminal targets.
func TestCheckWorkflowVetsEveryTargetOnce(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/check.yml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				Run string
				Env map[string]string
			}
		}
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, job := range workflow.Jobs {
		for _, step := range job.Steps {
			// A step with its own GOFLAGS vets extra build tags, such as Android host development, on top of the default lists.
			if step.Env["GOFLAGS"] != "" {
				continue
			}
			if list, ok := checkStepTargets(step.Run); ok {
				// A group such as tui stands for its targets, as nsgo check expands it; each name expands on its own so a target listed twice still shows twice.
				for name := range strings.SplitSeq(strings.TrimSpace(list), ",") {
					expanded, err := expandTargets([]string{name})
					if err != nil {
						t.Fatal(err)
					}
					got = append(got, expanded...)
				}
			}
		}
	}
	slices.Sort(got)
	want := append(goAndXcodeTargets(), "harmonyos")
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("check.yml vets %v, want each required target %v once", got, want)
	}
}

// Test binaries never build with nsgo_noupdates (noUpdatesBuild), so the updater's _none.go files and the tests constrained to !nsgo_noupdates are vetted only by a check.yml step whose GOFLAGS sets the tag, for each platform that has them.
func TestCheckWorkflowVetsNoUpdatesBuild(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/check.yml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				Run string
				Env map[string]string
			}
		}
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	vetted := map[string]bool{}
	for _, job := range workflow.Jobs {
		for _, step := range job.Steps {
			if !slices.Contains(goFlagTags(step.Env["GOFLAGS"]), noUpdatesBuildTag) {
				continue
			}
			if list, ok := checkStepTargets(step.Run); ok {
				for name := range strings.SplitSeq(strings.TrimSpace(list), ",") {
					vetted[name] = true
				}
			}
		}
	}
	for _, name := range []string{"macos_arm64", "linux_x64", "windows_x64", "android_arm64"} {
		if !vetted[name] {
			t.Errorf("no check.yml step vets %s with GOFLAGS -tags=%s; vetted %v", name, noUpdatesBuildTag, vetted)
		}
	}
}

// checkStepTargets returns the targets a check.yml step vets: the list of its go tool nsgo check -target, or the list it narrows to what a change can affect with .github/scripts/scoped.sh targets before passing it to that command.
func checkStepTargets(run string) (string, bool) {
	if list, ok := strings.CutPrefix(run, "go tool nsgo check -target "); ok {
		// A flag after the list, such as -jobs, is no target.
		list, _, _ = strings.Cut(list, " ")
		return list, true
	}
	_, rest, ok := strings.Cut(run, ".github/scripts/scoped.sh targets ")
	if !ok || !strings.Contains(run, `go tool nsgo check -target "$targets"`) {
		return "", false
	}
	fields := strings.Fields(strings.TrimRight(strings.SplitN(rest, ")", 2)[0], " "))
	if len(fields) == 3 && fields[0] == "-also" {
		fields = fields[2:]
	}
	if len(fields) != 1 {
		return "", false
	}
	return fields[0], true
}
