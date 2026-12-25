package main

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type sourcePatch struct {
	path, before, after string
}

// wasmSource prepares the pinned source in an independent temporary tree. The pinned release disables graphics on freestanding targets. The browser has the C API's PNG/entropy effects, but no files: enable graphics and reject file-based image media. Native builds and the checkout remain unchanged.
func wasmSource(src string) (string, func(), error) {
	return archiveSource(src, "libghostty-wasm-source-", []sourcePatch{
		{"src/terminal/build_options.zig", "if (target.os.tag == .freestanding) return false;", "if (target.os.tag == .freestanding and !target.cpu.arch.isWasm()) return false;"},
		{"src/terminal/kitty/graphics_image.zig", "else => @compileError(\"readFile only supports file and temporary_file\"),\n        }", "else => @compileError(\"readFile only supports file and temporary_file\"),\n        }\n        if (comptime builtin.os.tag == .freestanding) return error.UnsupportedMedium;"},
	})
}

// tvosSource prepares an independent temporary tree that links tvOS and tvOS
// simulator dylibs through Apple's native linker with NSGo's tvOS 17.0
// deployment floor, avoiding Zig 0.17's Mach-O linker failure on Xcode 27's
// "Simulator - <ver>" MinimalDisplayName in AppleTVSimulator SDKSettings.json.
func tvosSource(src string) (string, func(), error) {
	return archiveSource(src, "libghostty-tvos-source-", []sourcePatch{
		{
			"src/build/Config.zig",
			"if (tag == .ios) return .{ .semver = .{ .major = 13, .minor = 0, .patch = 0 } };",
			"if (tag == .ios) return .{ .semver = .{ .major = 13, .minor = 0, .patch = 0 } };\n    if (tag == .tvos) return .{ .semver = .{ .major = 17, .minor = 0, .patch = 0 } };",
		},
		{
			"pkg/apple-sdk/native_link.zig",
			"        .macos, .ios => true,",
			"        .macos, .ios, .tvos => true,",
		},
		{
			"pkg/apple-sdk/native_link.zig",
			"        .ios => switch (target.result.abi) {\n            .simulator => \"iphonesimulator\",\n            else => \"iphoneos\",\n        },",
			"        .ios => switch (target.result.abi) {\n            .simulator => \"iphonesimulator\",\n            else => \"iphoneos\",\n        },\n        .tvos => switch (target.result.abi) {\n            .simulator => \"appletvsimulator\",\n            else => \"appletvos\",\n        },",
		},
		{
			"pkg/apple-sdk/native_link.zig",
			"        .ios => switch (target.result.abi) {\n            .simulator => b.fmt(\n                \"{s}-apple-ios{f}-simulator\",\n                .{ arch, minimum.semver },\n            ),\n            else => b.fmt(\n                \"{s}-apple-ios{f}\",\n                .{ arch, minimum.semver },\n            ),\n        },",
			"        .ios => switch (target.result.abi) {\n            .simulator => b.fmt(\n                \"{s}-apple-ios{f}-simulator\",\n                .{ arch, minimum.semver },\n            ),\n            else => b.fmt(\n                \"{s}-apple-ios{f}\",\n                .{ arch, minimum.semver },\n            ),\n        },\n        .tvos => switch (target.result.abi) {\n            .simulator => b.fmt(\n                \"{s}-apple-tvos{f}-simulator\",\n                .{ arch, minimum.semver },\n            ),\n            else => b.fmt(\n                \"{s}-apple-tvos{f}\",\n                .{ arch, minimum.semver },\n            ),\n        },",
		},
	})
}

func archiveSource(src, prefix string, patches []sourcePatch) (string, func(), error) {
	dir, err := os.MkdirTemp("", prefix)
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	fail := func(err error) (string, func(), error) { cleanup(); return "", nil, err }
	// Every write goes through root, which refuses paths and links that
	// resolve outside dir.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fail(err)
	}
	defer root.Close()
	cmd := exec.Command("git", "-C", src, "archive", "--format=tar", commit)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return fail(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fail(err)
	}
	extractErr := extractSource(root, tar.NewReader(pipe))
	if extractErr != nil {
		cmd.Process.Kill()
	}
	waitErr := cmd.Wait()
	if extractErr != nil {
		return fail(extractErr)
	}
	if waitErr != nil {
		return fail(waitErr)
	}
	for _, patch := range patches {
		data, err := root.ReadFile(patch.path)
		if err != nil {
			return fail(err)
		}
		if strings.Count(string(data), patch.before) != 1 {
			return fail(fmt.Errorf("pinned source patch no longer applies to %s", patch.path))
		}
		if err := root.WriteFile(patch.path, []byte(strings.Replace(string(data), patch.before, patch.after, 1)), 0o644); err != nil {
			return fail(err)
		}
	}
	return dir, cleanup, nil
}

// extractSource writes a git archive's entries into root. Git never stores
// an entry beneath a symlink, so one that would be is refused, which keeps a
// link's lexical target check exact.
func extractSource(root *os.Root, r *tar.Reader) error {
	links := map[string]bool{}
	for {
		h, err := r.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag == tar.TypeXGlobalHeader || h.Typeflag == tar.TypeXHeader {
			continue
		}
		name := filepath.FromSlash(h.Name)
		if !filepath.IsLocal(name) {
			return fmt.Errorf("non-local source path %q", h.Name)
		}
		name = filepath.Clean(name)
		parent := filepath.Dir(name)
		for p := parent; p != "."; p = filepath.Dir(p) {
			if links[p] {
				return fmt.Errorf("source path %q is beneath a link", h.Name)
			}
		}
		if err := root.MkdirAll(parent, 0o755); err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			err = root.MkdirAll(name, 0o755)
		case tar.TypeReg:
			var f *os.File
			f, err = root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_EXCL, os.FileMode(h.Mode)&0o777)
			if err == nil {
				_, err = io.Copy(f, r)
				if cerr := f.Close(); err == nil {
					err = cerr
				}
			}
		case tar.TypeSymlink:
			target := filepath.FromSlash(h.Linkname)
			if filepath.IsAbs(target) || !filepath.IsLocal(filepath.Join(parent, target)) {
				return fmt.Errorf("non-local source link %q", h.Linkname)
			}
			links[name] = true
			err = root.Symlink(target, name)
		default:
			return fmt.Errorf("unsupported source archive entry %q", h.Name)
		}
		if err != nil {
			return err
		}
	}
}

// writeWasmLicense retains the notices of code linked into the browser module.
func writeWasmLicense(src, zig string) error {
	wuffs, err := filepath.Glob(filepath.Join(src, "zig-pkg", "*", "release", "c", "wuffs-v0.4.c"))
	if err != nil || len(wuffs) != 1 {
		return fmt.Errorf("locate pinned Wuffs license: %v (%d matches)", err, len(wuffs))
	}
	zigPath, err := exec.LookPath(zig)
	if err != nil {
		return err
	}
	zigPath, err = filepath.EvalSymlinks(zigPath)
	if err != nil {
		return err
	}
	zigNotice := ""
	for dir, depth := filepath.Dir(zigPath), 0; depth < 3; dir, depth = filepath.Dir(dir), depth+1 {
		path := filepath.Join(dir, "LICENSE")
		if data, err := os.ReadFile(path); err == nil && strings.Contains(string(data), "Zig contributors") {
			zigNotice = path
			break
		}
	}
	if zigNotice == "" {
		return fmt.Errorf("cannot locate the Zig distribution's LICENSE beside %s", zigPath)
	}
	files := []struct{ name, path string }{
		{"Ghostty", filepath.Join(src, "LICENSE")},
		{"Zig standard library", zigNotice},
		{"Wuffs", filepath.Join(filepath.Dir(filepath.Dir(filepath.Dir(wuffs[0]))), "LICENSE-MIT")},
	}
	var out strings.Builder
	for _, file := range files {
		data, err := os.ReadFile(file.path)
		if err != nil {
			return err
		}
		fmt.Fprintf(&out, "%s\n\n%s\n\n", file.name, strings.TrimSpace(string(data)))
	}
	return os.WriteFile(filepath.Join(filepath.Dir(libDir), "LICENSE"), []byte(strings.TrimSpace(out.String())+"\n"), 0o644)
}
