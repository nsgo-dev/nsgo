package widget

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestConfigurationDir pins the directory names Widgets.swift and AppWidgets.java compute alike: their tests hold the same values.
func TestConfigurationDir(t *testing.T) {
	for _, c := range []struct {
		config Configuration
		want   string
	}{
		{nil, ""},
		{Configuration{"cluster": ""}, ""},
		{Configuration{"cluster": "prod"}, "c-b622f949886a8b93e69a601a66b365a3"},
		{Configuration{"mode": "daily", "cluster": "prod-東京"}, "c-a6a2bb02246deb525214ce0ad995bc69"},
		{Configuration{"mode": "daily", "cluster": "prod-東京", "unset": ""}, "c-a6a2bb02246deb525214ce0ad995bc69"},
	} {
		got, err := c.config.dir()
		if err != nil || got != c.want {
			t.Errorf("%v.dir() = %q, %v, want %q", c.config, got, err, c.want)
		}
	}
	if _, err := (Configuration{"no-dash": "x"}).dir(); err == nil {
		t.Error("a configuration took a parameter named with a dash")
	}
}

func TestWriteKindTimeline(t *testing.T) {
	dir := t.TempDir()
	now := time.Unix(1_800_000_000, 0)
	sub, err := Configuration{"cluster": "prod"}.dir()
	if err != nil {
		t.Fatal(err)
	}
	if err := writeKindTimeline(dir, "", []Entry{{View: Text{Content: "all"}}}, now); err != nil {
		t.Fatal(err)
	}
	if err := writeKindTimeline(dir, sub, []Entry{{View: Text{Content: "prod"}, Background: Image{Data: []byte("\x89PNG prod")}}}, now); err != nil {
		t.Fatal(err)
	}
	var tl timeline
	data, err := os.ReadFile(filepath.Join(dir, sub, timelineFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &tl); err != nil || len(tl.Entries) != 1 || tl.Entries[0].View.Text != "prod" {
		t.Fatalf("configured timeline = %s, %v", data, err)
	}
	if images, _ := filepath.Glob(filepath.Join(dir, sub, imagePrefix+"*")); len(images) != 1 {
		t.Errorf("configured images = %v, want one beside its timeline", images)
	}
	// The kind's timeline, written after, keeps the configuration's images.
	if err := writeKindTimeline(dir, "", []Entry{{View: Text{Content: "again"}}}, now); err != nil {
		t.Fatal(err)
	}
	if images, _ := filepath.Glob(filepath.Join(dir, sub, imagePrefix+"*")); len(images) != 1 {
		t.Errorf("the kind's timeline pruned the configuration's images: %v", images)
	}
	if err := writeKindTimeline(dir, sub, nil, now); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, sub)); !os.IsNotExist(err) {
		t.Errorf("an empty configured timeline left its directory: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, timelineFile)); err != nil {
		t.Errorf("removing a configuration's timeline removed the kind's: %v", err)
	}
}

func TestWriteOptions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cluster")
	if err := writeOptions(dir, "cluster", []Option{{ID: "prod", Title: "Production"}, {ID: "staging"}}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "options-cluster.json"))
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"v":1,"options":[{"id":"prod","title":"Production"},{"id":"staging","title":"staging"}]}`; string(data) != want {
		t.Errorf("options = %s, want %s", data, want)
	}
	if err := writeOptions(dir, "cluster", nil); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "options-cluster.json")); string(data) != `{"v":1,"options":[]}` {
		t.Errorf("no options = %s", data)
	}
}

func TestSetOptionsChecks(t *testing.T) {
	for _, c := range []struct {
		kind, parameter string
		options         []Option
		err             string
	}{
		{"a/b", "cluster", nil, "not a kind"},
		{"cluster", "1st", nil, "not a parameter"},
		{"cluster", "cluster", []Option{{Title: "Untitled"}}, "no ID"},
		{"cluster", "cluster", []Option{{ID: "a"}, {ID: "a"}}, "twice"},
	} {
		if err := SetOptions(c.kind, c.parameter, c.options...); err == nil || !strings.Contains(err.Error(), c.err) {
			t.Errorf("SetOptions(%q, %q, %v) = %v, want %q", c.kind, c.parameter, c.options, err, c.err)
		}
	}
	err := SetOptions("cluster", "cluster", Option{ID: "prod"})
	errU := UpdateConfigured("cluster", Configuration{"cluster": "prod"}, Entry{View: Text{Content: "1"}})
	switch runtime.GOOS {
	case "darwin", "ios", "android":
		if !errors.Is(err, ErrNoWidgets) || !errors.Is(errU, ErrNoWidgets) {
			t.Errorf("outside an app: SetOptions = %v, UpdateConfigured = %v, want ErrNoWidgets", err, errU)
		}
	default:
		if !errors.Is(err, errors.ErrUnsupported) || !errors.Is(errU, errors.ErrUnsupported) {
			t.Errorf("on %s: SetOptions = %v, UpdateConfigured = %v, want ErrUnsupported", runtime.GOOS, err, errU)
		}
	}
}

func TestParseParameters(t *testing.T) {
	got := parseParameters("cluster=cluster,view;plain=;=x;bad;dev.example_k-1=mode")
	want := map[string][]string{"cluster": {"cluster", "view"}, "dev.example_k-1": {"mode"}}
	if len(got) != len(want) {
		t.Fatalf("parseParameters = %v, want %v", got, want)
	}
	for kind, names := range want {
		if strings.Join(got[kind], ",") != strings.Join(names, ",") {
			t.Errorf("parseParameters()[%q] = %v, want %v", kind, got[kind], names)
		}
	}
	if len(parseParameters("")) != 0 {
		t.Error("an empty list has parameters")
	}
}

// TestUndeclaredParameters checks names against the kinds' parameters where the platform lists them.
func TestUndeclaredParameters(t *testing.T) {
	if runtime.GOOS != "android" {
		if err := checkDeclared("cluster", "acount"); err != nil {
			t.Errorf("on %s, which does not list parameters: %v", runtime.GOOS, err)
		}
		return
	}
	t.Setenv("NSGO_WIDGET_PARAMETERS", "cluster=cluster")
	for _, err := range []error{
		SetOptions("cluster", "acount", Option{ID: "prod"}),
		UpdateConfigured("cluster", Configuration{"acount": "prod"}),
		UpdateConfigured("plain", Configuration{"cluster": "prod"}),
	} {
		if err == nil || !strings.Contains(err.Error(), "is not a parameter of the kind") {
			t.Errorf("an undeclared parameter: %v", err)
		}
	}
	if err := checkDeclared("cluster", "cluster"); err != nil {
		t.Errorf("a declared parameter: %v", err)
	}
}
