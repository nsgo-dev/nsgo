package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// windowsSetupName is the installer's release file name.
func windowsSetupName(p *project, arch string) string {
	return p.releaseName("windows_"+arch, "-setup.exe")
}

// windowsPortableName is the release file name of the app's executable alone, which windows.portable releases.
func windowsPortableName(p *project, arch string) string {
	return p.releaseName("windows_"+arch, ".exe")
}

// releaseWindowsPortable copies the app's executable from dir, its package, into the releases directory as windowsPortableName, for a copy run where the user put it to update itself from. The package must be the executable alone: a portable copy has nothing beside it. Its license notices are inside it (buildOverlayWith).
func releaseWindowsPortable(p *project, dir, arch string) (string, error) {
	exe := p.outputStem() + ".exe"
	if err := validateWindowsFileName(exe); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var beside []string
	for _, e := range entries {
		if name := e.Name(); !strings.EqualFold(name, exe) && name != noticesName {
			beside = append(beside, name)
		}
	}
	if len(beside) > 0 {
		return "", fmt.Errorf("windows.portable releases the app's executable alone, but its package holds %s beside it: leave out resources, libraries, commands and command_line, or portable", strings.Join(beside, ", "))
	}
	name := windowsPortableName(p, arch)
	if err := validateWindowsFileName(name); err != nil {
		return "", err
	}
	return filepath.Join(p.releaseDir(), name), p.releaseCopy(filepath.Join(dir, exe), name)
}

// buildWindowsInstaller builds a per-user setup and its embedded uninstaller with Go alone. Both use native Windows controls and run without elevation.
func buildWindowsInstaller(ctx context.Context, p *project, dir, arch string) (string, error) {
	d, err := windowsInstallerPlan(ctx, p, dir, arch)
	if err != nil {
		return "", err
	}
	return buildGoWindowsInstaller(ctx, p, dir, arch, d)
}

type windowsInstallerData struct {
	Name, Version, Exe, Output, UninstallKey, Publisher string
	ARM64, Command                                      bool
	Folders                                             bool // a file type opens folders: Explorer's folder menu gets the app's verb
	Files, Dirs, Excludes                               []string
	FileTypes                                           []windowsInstallerFileType
	URLSchemes                                          []string
}

// A type's stable ID determines its ProgID, independently of display names and order.
type windowsInstallerFileType struct {
	ProgID, Name string
	Extensions   []string
}

func windowsInstallerPlan(_ context.Context, p *project, dir, arch string) (*windowsInstallerData, error) {
	name, err := p.displayName()
	if err != nil {
		return nil, err
	}
	d := &windowsInstallerData{
		Name: name, Version: p.Version, Exe: p.outputStem() + ".exe", Output: windowsSetupName(p, arch),
		UninstallKey: `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + p.ID,
		Publisher:    p.windowsPublisher(),
		ARM64:        arch == "arm64",
		Command:      p.windowsCommandLine() || p.windowsPath(),
		// An earlier build's NSIS script and this app's setups stay out; the app's own programs named *-setup.exe go in.
		Excludes: []string{p.outputStem() + ".nsi", p.packageSlug() + "-*-windows-*-setup.exe"},
	}
	d.URLSchemes = p.URLSchemes
	for _, f := range p.FileTypes {
		if f.Folders && f.On("windows") {
			d.Folders = true
		}
		if f.Folders || !f.On("windows") {
			continue
		}
		sum := sha256.Sum256([]byte(f.ID))
		d.FileTypes = append(d.FileTypes, windowsInstallerFileType{
			ProgID: fmt.Sprintf("%s.File.%x", p.ID, sum[:8]), Name: f.Name, Extensions: f.Extensions,
		})
	}
	err = filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if !strings.ContainsRune(rel, filepath.Separator) {
			for _, x := range d.Excludes {
				if ok, _ := filepath.Match(x, rel); ok {
					return nil
				}
			}
		}
		if err := validateWindowsPath(filepath.ToSlash(rel)); err != nil {
			return err
		}
		rel = strings.ReplaceAll(rel, "/", `\`)
		if e.IsDir() {
			d.Dirs = append(d.Dirs, rel)
		} else {
			d.Files = append(d.Files, rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := validateWindowsFileName(d.Exe); err != nil {
		return nil, err
	}
	// Deepest first, so each is empty when it is removed.
	slices.Reverse(d.Dirs)
	return d, nil
}
