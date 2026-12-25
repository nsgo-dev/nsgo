package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMobileAssetPackIsOutsideBaseResources(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "resources", "levels"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"nsgo.yaml":                  "name: Test\nmobile:\n  asset_packs:\n  - {name: levels, dir: resources/levels, delivery: install-time}\n",
		"resources/levels/level.txt": "separate",
		"resources/levels/.env":      "hidden fixture",
		"resources/icon.txt":         "base",
	} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	var resources []string
	if err := walkMobileResources(p, func(name string, _ []byte) error {
		resources = append(resources, name)
		return nil
	}); err != nil || len(resources) != 1 || resources[0] != "icon.txt" {
		t.Fatalf("base resources = %v, %v", resources, err)
	}
	packs, err := p.storeAssetPacks(t.TempDir())
	if err != nil || len(packs) != 1 || len(packs[0].Files) != 1 || packs[0].Files[0].Name != "level.txt" {
		t.Fatalf("asset pack files = %+v, %v", packs, err)
	}
	src := packs[0].Files[0].Source
	if src == filepath.Join(dir, "resources", "levels", "level.txt") {
		t.Fatal("packager would reopen the untrusted source")
	}
	if data, err := os.ReadFile(src); err != nil || string(data) != "separate" {
		t.Fatalf("staged file = %q, %v", data, err)
	}
}

func TestMobileAssetPackResourceSafety(t *testing.T) {
	for _, tc := range []struct {
		name, file, data, reason string
		link                     bool
	}{
		{"credential name", "service-account.json", "fake", "credential-like filename", false},
		{"header across buffer boundary", "payload.txt", strings.Repeat("x", packScanChunk-12) + "\n-----BEGIN RSA PRIVATE KEY-----\nnot a key", "PEM private-key header", false},
		{"header across the second chunk", "payload.bin", strings.Repeat("x", 2*packScanChunk-20) + "-----BEGIN PRIVATE KEY-----", "PEM private-key header", false},
		{"allowed linked file", "alias.txt", "", "symbolic link", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			name := "large-assets/levels/" + tc.file
			yaml := "name: Test\nmobile:\n  asset_packs:\n  - {name: levels, dir: large-assets/levels, delivery: install-time}\n"
			if tc.link {
				yaml += "build: {allow_resources: [" + name + "]}\n"
				makeResourceSymlink(t, filepath.Join(t.TempDir(), "missing.txt"), filepath.Join(dir, name))
			} else {
				writeFiles(t, dir, map[string]string{name: tc.data})
			}
			writeFiles(t, dir, map[string]string{"nsgo.yaml": yaml})
			p, err := load(dir)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := p.storeAssetPacks(t.TempDir()); err == nil || !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("storeAssetPacks = %v, want %s and %s", err, name, tc.reason)
			}
			if tc.link {
				return
			}
			p.Build.AllowResources = []string{name}
			packs, err := p.storeAssetPacks(t.TempDir())
			if err != nil || len(packs) != 1 || len(packs[0].Files) != 1 {
				t.Fatalf("allowlisted asset pack files = %+v, %v", packs, err)
			}
			if data, err := os.ReadFile(packs[0].Files[0].Source); err != nil || string(data) != tc.data {
				t.Errorf("staged allowlisted resource differs from source: %v", err)
			}
		})
	}
}

func TestMobileAssetPackRefusesLinkedAncestor(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	writeFiles(t, outside, map[string]string{"levels/example.txt": "outside fixture"})
	makeResourceSymlink(t, outside, filepath.Join(dir, "linked"))
	writeFiles(t, dir, map[string]string{"nsgo.yaml": "name: Test\nmobile:\n  asset_packs:\n  - {name: levels, dir: linked/levels, delivery: install-time}\n"})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.storeAssetPacks(t.TempDir()); err == nil || !strings.Contains(err.Error(), `"linked" is a symbolic link`) {
		t.Fatalf("storeAssetPacks = %v, want linked ancestor error", err)
	}
}

func TestMobileAssetPackCopiesLargeFilesIntact(t *testing.T) {
	dir := t.TempDir()
	data := make([]byte, 3*packScanChunk+123)
	for i := range data {
		data[i] = byte(i * 7)
	}
	name := "large-assets/levels/blob.bin"
	writeFiles(t, dir, map[string]string{
		name:        string(data),
		"nsgo.yaml": "name: Test\nmobile:\n  asset_packs:\n  - {name: levels, dir: large-assets/levels, delivery: install-time}\n",
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	packs, err := p.storeAssetPacks(t.TempDir())
	if err != nil || len(packs) != 1 || len(packs[0].Files) != 1 {
		t.Fatalf("asset pack files = %+v, %v", packs, err)
	}
	if staged, err := os.ReadFile(packs[0].Files[0].Source); err != nil || string(staged) != string(data) {
		t.Fatalf("staged file differs from source (%d of %d bytes): %v", len(staged), len(data), err)
	}
}

// TestGradleAssetPacks writes an embedded app's packs as Gradle asset-pack modules, with the files where the App Bundle puts them, and drops modules of packs since removed.
func TestGradleAssetPacks(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "large", "voices", "en"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"nsgo.yaml":                 "name: Test\nmobile:\n  asset_packs:\n  - {name: voices, dir: large/voices, delivery: fast-follow}\n",
		"large/voices/en/hello.ogg": "ogg",
	} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	stale := filepath.Join(out, gradleAssetPacks, "levels", "build.gradle")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := p.writeGradleAssetPacks(out); err != nil {
		t.Fatal(err)
	}
	module := filepath.Join(out, gradleAssetPacks, "voices")
	for name, want := range map[string]string{
		"src/main/assets/nsgo_asset_packs/voices/en/hello.ogg": "ogg",
		"src/main/assets/nsgo_asset_packs/voices/_nsgo_pack":   "fast-follow",
		"build.gradle": "plugins {\n    id 'com.android.asset-pack'\n}\n\nassetPack {\n    packName = \"voices\"\n    dynamicDelivery {\n        deliveryType = \"fast-follow\"\n    }\n}\n",
	} {
		if data, err := os.ReadFile(filepath.Join(module, filepath.FromSlash(name))); err != nil || string(data) != want {
			t.Errorf("%s = %q, %v; want %q", name, data, err, want)
		}
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("a removed pack's module stayed: %v", err)
	}
}
