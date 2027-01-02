package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/apk"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/harmony"
	"go.yaml.in/yaml/v3"
)

const nativeManifestName = "nsgo-natives.yaml"
const maxNativeLibrary = 1 << 30

// nativeTransport carries the downloads of native libraries; tests replace it to reach TLS servers of their own.
var nativeTransport = http.DefaultTransport

// macHost reports whether nsgo runs on a Mac, which has the lipo and codesign that macOS libraries are thinned and signed with; tests replace it.
var macHost = runtime.GOOS == "darwin"

// desktopNativeTargets are version 1's targets, which versions 2 and 3 keep; appleNativeTargets are the iOS and tvOS framework targets version 2 adds; watchNativeTargets, androidNativeTargets and harmonyNativeTargets are the targets version 3 adds. linuxNativeTargets are the keys of linux (versions 2 and 3), which the terminal targets for Linux read too.
var (
	desktopNativeTargets = []string{"macos_arm64", "macos_x64", "windows_arm64", "windows_x64", "linux_arm64", "linux_x64"}
	appleNativeTargets   = []string{"ios", "ios_simulator", "tvos", "tvos_simulator"}
	watchNativeTargets   = []string{"watchos", "watchos_simulator"}
	androidNativeTargets = []string{"android_arm64", "android_x64"}
	harmonyNativeTargets = []string{"harmonyos_arm64", "harmonyos_x64"}
	linuxNativeTargets   = []string{"linux_arm64", "linux_x64"}
)

// isFrameworkTarget reports whether target's nsgo-natives.yaml entries are Apple frameworks.
func isFrameworkTarget(target string) bool {
	return slices.Contains(appleNativeTargets, target) || slices.Contains(watchNativeTargets, target)
}

// isExcludedNativeTarget reports whether target is a web, mini-program or mini-game target, which never packages native libraries.
func isExcludedNativeTarget(target string) bool {
	return target == "web" ||
		target == miniProgramGroup || strings.HasPrefix(target, "miniprogram_") ||
		target == "minigame" || strings.HasPrefix(target, "minigame_")
}

// nativeVersionTargets are the targets a version of nsgo-natives.yaml takes, none for a version this nsgo cannot read.
func nativeVersionTargets(version int) []string {
	switch version {
	case 1:
		return desktopNativeTargets
	case 2:
		return slices.Concat(desktopNativeTargets, appleNativeTargets)
	case 3:
		return slices.Concat(desktopNativeTargets, appleNativeTargets, watchNativeTargets, androidNativeTargets, harmonyNativeTargets)
	}
	return nil
}

type nativeManifest struct {
	Version   int                        `yaml:"version"`
	Libraries map[string][]nativeLibrary `yaml:"libraries"`
	// Linux is version 2's, by Linux target: what the Debian and Arch packages of an app that links the package depend on and recommend (linuxRequirements).
	Linux map[string]nativeLinuxDeps `yaml:"linux"`
}

// nativeLinuxDeps are a package's Linux packages for one target, shaped as nsgo.yaml's linux.depends and linux.recommends.
type nativeLinuxDeps struct {
	Depends    linuxDeps `yaml:"depends"`
	Recommends linuxDeps `yaml:"recommends"`
}

type nativeLibrary struct {
	Name     string   `yaml:"name"`
	URL      string   `yaml:"url"`
	Path     string   `yaml:"path"`
	SHA256   string   `yaml:"sha256"`
	Licenses []string `yaml:"licenses"`

	packageDir, owner string
	// version is its manifest's: version 2 downloads only over https.
	version int
}

// nativeTarget names the single target of nsgo-natives.yaml that a build for NSGo's target packages from: a desktop architecture, iOS, tvOS, watchOS, Android or a HarmonyOS ABI its own, a terminal target its desktop's (tui_macos_arm64 takes macos_arm64), and any other none.
func nativeTarget(target string) string {
	target = strings.TrimPrefix(target, "tui_")
	if slices.Contains(nativeVersionTargets(3), target) {
		return target
	}
	return ""
}

// nativeTargets returns the nsgo-natives.yaml target keys that a build for NSGo's target packages from: harmonyos packages both harmonyos_arm64 and harmonyos_x64 into one HAP, and every other supported target packages its own key.
func nativeTargets(target string) []string {
	if target == "harmonyos" {
		return harmonyNativeTargets
	}
	if nt := nativeTarget(target); nt != "" {
		return []string{nt}
	}
	return nil
}

func readNativeManifest(dir string) (*nativeManifest, error) {
	path, err := packageNativePath(dir, nativeManifestName)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > 1<<20 {
		return nil, fmt.Errorf("native manifest exceeds 1 MiB")
	}
	data, err := io.ReadAll(io.LimitReader(f, 1<<20))
	if err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	var manifest nativeManifest
	if err := decoder.Decode(&manifest); err != nil {
		return nil, err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("one YAML document is required")
	}
	// A null linux (linux: or linux: ~) decodes to a nil map, so whether the key is there is read through a yaml.Node, which takes even a null: version 1 refuses the key whatever its value, as nsgo before version 2 does.
	var keys struct {
		Linux yaml.Node `yaml:"linux"`
	}
	if err := yaml.Unmarshal(data, &keys); err != nil {
		return nil, err
	}
	targets := nativeVersionTargets(manifest.Version)
	switch {
	case manifest.Version == 0:
		return nil, fmt.Errorf("version: 1, version: 2 or version: 3 is required")
	case targets == nil:
		return nil, fmt.Errorf("version is %d; this nsgo reads versions 1, 2 and 3", manifest.Version)
	case len(manifest.Libraries) == 0:
		return nil, fmt.Errorf("a nonempty libraries target map is required")
	case keys.Linux.Kind != 0 && manifest.Version < 2:
		return nil, fmt.Errorf("linux needs version: 2")
	}
	for _, target := range slices.Sorted(maps.Keys(manifest.Libraries)) {
		libraries := manifest.Libraries[target]
		if !slices.Contains(targets, target) {
			if isExcludedNativeTarget(target) {
				return nil, fmt.Errorf("native-library target %q is not supported: web and mini-program builds cannot package native libraries", target)
			}
			if slices.Contains(nativeVersionTargets(2), target) {
				return nil, fmt.Errorf("native-library target %s needs version: 2", target)
			}
			if slices.Contains(nativeVersionTargets(3), target) {
				return nil, fmt.Errorf("native-library target %s needs version: 3", target)
			}
			return nil, fmt.Errorf("unsupported native-library target %q; version %d takes %s", target, manifest.Version, strings.Join(targets, ", "))
		}
		for i := range libraries {
			library := &libraries[i]
			library.SHA256 = strings.ToLower(library.SHA256)
			library.version = manifest.Version
			if err := library.validate(target); err != nil {
				return nil, fmt.Errorf("%s library %d: %w", target, i+1, err)
			}
		}
	}
	for _, target := range slices.Sorted(maps.Keys(manifest.Linux)) {
		if !slices.Contains(linuxNativeTargets, target) {
			return nil, fmt.Errorf("linux takes %s, not %q", strings.Join(linuxNativeTargets, " and "), target)
		}
		deps := manifest.Linux[target]
		if err := validateLinuxDeps("linux."+target, deps.Depends, deps.Recommends); err != nil {
			return nil, err
		}
	}
	return &manifest, nil
}

func (library nativeLibrary) validate(target string) error {
	name := library.Name
	if isFrameworkTarget(target) {
		// The name becomes a directory, the executable inside it and the last part of a bundle ID, so it is checked before it reaches any of them.
		if !frameworkName(name) {
			return fmt.Errorf("name %q must be <Name>.framework, Name of ASCII letters, digits, . and -, beginning and ending with a letter or digit", name)
		}
	} else if err := sharedLibraryName(name, target); err != nil {
		return err
	}
	if (library.URL == "") == (library.Path == "") {
		return fmt.Errorf("%s needs exactly one url or path", name)
	}
	if library.URL != "" {
		u, err := url.Parse(library.URL)
		kind, scheme := "an HTTP(S)", err == nil && (u.Scheme == "https" || u.Scheme == "http")
		if library.version >= 2 {
			kind, scheme = "an https", err == nil && u.Scheme == "https"
		}
		if !scheme || u.Host == "" || u.User != nil || u.Fragment != "" {
			return fmt.Errorf("%s needs %s URL without user credentials or a fragment", name, kind)
		}
	} else if !fs.ValidPath(library.Path) || strings.Contains(library.Path, "\\") {
		return fmt.Errorf("%s path must stay in its Go package directory", name)
	}
	if sum, err := hex.DecodeString(library.SHA256); err != nil || len(sum) != sha256.Size {
		return fmt.Errorf("%s needs its 64-digit SHA-256", name)
	}
	if len(library.Licenses) == 0 {
		return fmt.Errorf("%s needs license file paths", name)
	}
	for _, license := range library.Licenses {
		if !fs.ValidPath(license) || strings.Contains(license, "\\") {
			return fmt.Errorf("%s license paths must stay in its Go package directory", name)
		}
	}
	return nil
}

// sharedLibraryName refuses a name that is not a shared library's for target, or that a host or target file system would not take.
func sharedLibraryName(name, target string) error {
	if name == "" || name == "." || name == ".." || strings.TrimSpace(name) != name ||
		strings.ContainsAny(name, "/\\:*?\"<>|\x00\r\n") || strings.HasSuffix(name, ".") {
		return fmt.Errorf("name %q must be a portable file name", name)
	}
	for _, c := range name {
		if c < 32 || c == 127 {
			return fmt.Errorf("native file name contains a control character")
		}
	}
	system, _, _ := strings.Cut(target, "_")
	switch system {
	case "macos":
		if !strings.HasSuffix(name, ".dylib") || name == ".dylib" {
			return fmt.Errorf("%q is not a shared-library name for %s", name, target)
		}
	case "windows":
		base, _, _ := strings.Cut(strings.ToUpper(name), ".")
		if slices.Contains([]string{"CON", "PRN", "AUX", "NUL"}, base) || len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '1' && base[3] <= '9' {
			return fmt.Errorf("%q is a reserved Windows file name", name)
		}
		if !strings.HasSuffix(strings.ToLower(name), ".dll") || strings.EqualFold(name, ".dll") {
			return fmt.Errorf("%q is not a shared-library name for %s", name, target)
		}
	case "linux", "harmonyos":
		stem, _, ok := strings.Cut(name, ".so")
		if !ok || stem == "" || !(strings.HasSuffix(name, ".so") || strings.Contains(name, ".so.")) {
			return fmt.Errorf("%q is not a shared-library name for %s", name, target)
		}
	case "android":
		if name == "libnsgo.so" {
			return fmt.Errorf("%q is reserved for the Android app executable", name)
		}
		if !strings.HasPrefix(name, "lib") || !strings.HasSuffix(name, ".so") || len(name) <= len("lib.so") {
			return fmt.Errorf("%q is not an Android shared-library name (must be lib<name>.so)", name)
		}
	default:
		return fmt.Errorf("%q is not a shared-library name for %s", name, target)
	}
	return nil
}

// frameworkName reports whether name is <Name>.framework with Name of ASCII letters, digits, dots and hyphens, beginning and ending with a letter or digit and without two dots in a row, so that Name is a part of a bundle ID as well as a file name.
func frameworkName(name string) bool {
	base, ok := strings.CutSuffix(name, ".framework")
	if !ok || base == "" || strings.Contains(base, "..") {
		return false
	}
	alphanumeric := func(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' }
	for i := range len(base) {
		if c := base[i]; !alphanumeric(c) && c != '.' && c != '-' {
			return false
		}
	}
	return alphanumeric(base[0]) && alphanumeric(base[len(base)-1])
}

// packageNativePath follows links only within the declaring package.
func packageNativePath(root, name string) (string, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("%q escapes its Go package directory", name)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%q must name a regular file", name)
	}
	return path, nil
}

// addPackageNativesForTarget records the native declarations pkg carries for an NSGo build target. Web, mini-program and mini-game builds still validate any manifest on disk so unsupported target declarations fail cleanly, while packaging nothing from valid manifests.
func (p *project) addPackageNativesForTarget(pkg licensePackage, target string, sources map[string]*licenseSource) error {
	if target == "" || pkg.Dir == "" {
		return nil
	}
	if isExcludedNativeTarget(target) {
		if _, err := readNativeManifest(pkg.Dir); err != nil {
			return fmt.Errorf("%s/%s: %w", pkg.ImportPath, nativeManifestName, err)
		}
		return nil
	}
	for _, nt := range nativeTargets(target) {
		if err := p.addPackageNatives(pkg, nt, sources); err != nil {
			return err
		}
	}
	return nil
}

// addPackageNatives runs for precisely the packages go list selected, with the same target, tags and overlay as the executable. License policy stays per module.
func (p *project) addPackageNatives(pkg licensePackage, target string, sources map[string]*licenseSource) error {
	if target == "" || pkg.Dir == "" {
		return nil
	}
	manifest, err := readNativeManifest(pkg.Dir)
	if err != nil {
		return fmt.Errorf("%s/%s: %w", pkg.ImportPath, nativeManifestName, err)
	}
	// A file packages nothing for a target its version does not take, such as iOS from version 1 or Android from version 2.
	if manifest == nil || !slices.Contains(nativeVersionTargets(manifest.Version), target) {
		return nil
	}
	libraries, declared := manifest.Libraries[target]
	if !declared {
		return fmt.Errorf("%s/%s has no %s entry; declare [] if it needs no native libraries", pkg.ImportPath, nativeManifestName, target)
	}
	if deps, ok := manifest.Linux[target]; ok {
		p.nativeLinuxDeps[target] = append(p.nativeLinuxDeps[target], deps)
	}
	for _, library := range libraries {
		library.packageDir, library.owner = pkg.Dir, pkg.ImportPath
		for _, previous := range p.nativeLibraries[target] {
			if strings.EqualFold(previous.Name, library.Name) && (previous.SHA256 != library.SHA256 || previous.Name != library.Name) {
				return fmt.Errorf("native library %s conflicts between %s and %s", library.Name, previous.owner, library.owner)
			}
		}
		if !slices.ContainsFunc(p.nativeLibraries[target], func(n nativeLibrary) bool { return n.owner == library.owner && n.Name == library.Name }) {
			p.nativeLibraries[target] = append(p.nativeLibraries[target], library)
		}
		key := "native:" + pkg.ImportPath + "/" + library.Name
		source := sources[key]
		if source == nil {
			root, err := filepath.EvalSymlinks(pkg.Dir)
			if err != nil {
				return err
			}
			label := moduleLabel(pkg.Module)
			if replacement := pkg.Module.Replace; replacement != nil {
				if replacement.Version == "" {
					label += " (local replacement)"
				} else {
					label += " => " + moduleLabel(replacement)
				}
			}
			source = &licenseSource{name: pkg.Module.Path, label: label + " — native library " + library.Name + " (" + pkg.ImportPath + ")",
				root: root, files: map[string]bool{}}
			sources[key] = source
		}
		for _, license := range library.Licenses {
			path, err := packageNativePath(pkg.Dir, license)
			if err != nil {
				return fmt.Errorf("%s license %s: %w", library.owner, license, err)
			}
			primary, recognizedName := isLicenseDocument(filepath.Base(license))
			source.files[path] = primary || !recognizedName
		}
	}
	return nil
}

func (library nativeLibrary) source(ctx context.Context) (string, error) {
	if library.Path != "" {
		return packageNativePath(library.packageDir, library.Path)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return library.fetch(ctx, filepath.Join(cache, "nsgo", "natives"))
}

func (library nativeLibrary) fetch(ctx context.Context, dir string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, library.SHA256)
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return "", err
	}
	defer lock.Close()
	for {
		held, err := tryLockFile(lock)
		if err != nil {
			return "", err
		}
		if held {
			break
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	defer unlockFile(lock)
	if err := verifyNativeChecksum(path, library.SHA256); err == nil {
		return path, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, library.URL, nil)
	if err != nil {
		return "", err
	}
	stage(ctx, "downloading native library %s", library.Name)
	client := &http.Client{Transport: nativeTransport}
	if library.version >= 2 {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if req.URL.Scheme != "https" {
				return fmt.Errorf("redirected to %s, which is not https", req.URL.Redacted())
			}
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			return nil
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download native library %s: %w", library.Name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download native library %s: HTTP %d", library.Name, resp.StatusCode)
	}
	tmp, err := os.CreateTemp(dir, ".native-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, io.LimitReader(resp.Body, maxNativeLibrary+1)); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := verifyNativeChecksum(tmp.Name(), library.SHA256); err != nil {
		return "", fmt.Errorf("%s: %w", library.Name, err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}

func verifyNativeChecksum(path, expected string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > maxNativeLibrary {
		return fmt.Errorf("native library must be a regular file of at most 1 GiB")
	}
	sum := sha256.New()
	size, err := io.Copy(sum, io.LimitReader(f, maxNativeLibrary+1))
	if err != nil {
		return err
	}
	if size > maxNativeLibrary {
		return fmt.Errorf("native library exceeds 1 GiB")
	}
	if hex.EncodeToString(sum.Sum(nil)) != expected {
		return fmt.Errorf("native library SHA-256 mismatch")
	}
	return nil
}

// validateNativeBinary rejects a library for another OS or architecture before signing or making an installer. A universal Mach-O may supply either slice.
func validateNativeBinary(path, target string) error {
	system, arch, _ := strings.Cut(target, "_")
	switch system {
	case "macos":
		cpu := macho.CpuAmd64
		if arch == "arm64" {
			cpu = macho.CpuArm64
		}
		if fat, err := macho.OpenFat(path); err == nil {
			defer fat.Close()
			for _, a := range fat.Arches {
				if a.Cpu == cpu && a.Magic == macho.Magic64 && a.Type == macho.TypeDylib {
					return nil
				}
			}
		} else if f, err := macho.Open(path); err == nil {
			defer f.Close()
			if f.Cpu == cpu && f.Magic == macho.Magic64 && f.Type == macho.TypeDylib {
				return nil
			}
		}
	case "windows":
		machine := uint16(pe.IMAGE_FILE_MACHINE_AMD64)
		if arch == "arm64" {
			machine = pe.IMAGE_FILE_MACHINE_ARM64
		}
		if f, err := pe.Open(path); err == nil {
			defer f.Close()
			_, bits64 := f.OptionalHeader.(*pe.OptionalHeader64)
			if f.Machine == machine && bits64 && f.Characteristics&pe.IMAGE_FILE_DLL != 0 {
				return nil
			}
		}
	case "linux", "android", "harmonyos":
		machine := elf.EM_X86_64
		if arch == "arm64" {
			machine = elf.EM_AARCH64
		}
		if f, err := elf.Open(path); err == nil {
			defer f.Close()
			if f.Machine == machine && f.Class == elf.ELFCLASS64 && f.Data == elf.ELFDATA2LSB && (f.OSABI == elf.ELFOSABI_NONE || f.OSABI == elf.ELFOSABI_LINUX) && f.Type == elf.ET_DYN && !slices.ContainsFunc(f.Progs, func(p *elf.Prog) bool { return p.Type == elf.PT_INTERP }) {
				return nil
			}
		}
	}
	return fmt.Errorf("not a shared library for %s", target)
}

func (p *project) addNativeLibraries(ctx context.Context, target, dir string) error {
	done := map[string]string{}
	for _, library := range p.nativeLibraries[target] {
		if err := ctx.Err(); err != nil {
			return err
		}
		if previous := done[library.Name]; previous != "" {
			if previous != library.SHA256 {
				return fmt.Errorf("conflicting native library %s", library.Name)
			}
			continue
		}
		done[library.Name] = library.SHA256
		source, err := library.source(ctx)
		if err != nil {
			return fmt.Errorf("%s: %w", library.owner, err)
		}
		if err := verifyNativeChecksum(source, library.SHA256); err != nil {
			return fmt.Errorf("%s/%s: %w", library.owner, library.Name, err)
		}
		if err := validateNativeBinary(source, target); err != nil {
			return fmt.Errorf("native library %s from %s: %w", library.Name, library.owner, err)
		}
		dst := filepath.Join(dir, library.Name)
		if info, err := os.Lstat(dst); err == nil {
			if !info.Mode().IsRegular() {
				return fmt.Errorf("native library %s collides with a non-regular packaged file", library.Name)
			}
			if err := verifyNativeChecksum(dst, library.SHA256); err != nil {
				return fmt.Errorf("native library %s collides with another packaged file", library.Name)
			}
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := copyNativeLibrary(source, dst, library.SHA256); err != nil {
			return err
		}
		// Off a Mac, where only terminal targets build for macOS, a universal file ships whole and the loader picks its slice.
		if strings.HasPrefix(target, "macos_") && macHost {
			if fat, err := macho.OpenFat(dst); err == nil {
				multiple := len(fat.Arches) > 1
				fat.Close()
				if multiple {
					arch := "arm64"
					if target == "macos_x64" {
						arch = "x86_64"
					}
					if err := run(ctx, "lipo", "-thin", arch, dst, "-output", dst); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

// copyNativeLibrary hashes exactly the bytes copied, committing a complete file only after its checksum matches. Large media libraries need no whole-file buffer.
func copyNativeLibrary(src, dst, expected string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(dst), ".native-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	sum := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, sum), io.LimitReader(in, maxNativeLibrary+1))
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if n > maxNativeLibrary || hex.EncodeToString(sum.Sum(nil)) != expected {
		return fmt.Errorf("native library SHA-256 mismatch or size exceeds 1 GiB")
	}
	if err := os.Chmod(out.Name(), 0o755); err != nil {
		return err
	}
	return os.Rename(out.Name(), dst)
}

// readVerifiedNativeLibrary reads src up to maxNativeLibrary bytes and checks that its SHA-256 matches expected before returning the bytes.
func readVerifiedNativeLibrary(src, expected string) ([]byte, error) {
	f, err := os.Open(src)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxNativeLibrary {
		return nil, fmt.Errorf("native library must be a regular file of at most 1 GiB")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxNativeLibrary+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxNativeLibrary {
		return nil, fmt.Errorf("native library exceeds 1 GiB")
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != expected {
		return nil, fmt.Errorf("native library SHA-256 mismatch")
	}
	return data, nil
}

// androidNativeLibraries reads, verifies and validates the third-party shared libraries linked packages declared for target (android_arm64 or android_x64), returning apk.File entries under lib/<abi>/<name>.
func (p *project) androidNativeLibraries(ctx context.Context, target, abi string, existing ...apk.File) ([]apk.File, error) {
	libraries := p.nativeLibraries[target]
	if len(libraries) == 0 {
		return nil, nil
	}
	packaged := map[string]string{}
	for _, f := range existing {
		if f.Name == "" || len(f.Data) == 0 {
			continue
		}
		sum := sha256.Sum256(f.Data)
		packaged[f.Name] = hex.EncodeToString(sum[:])
	}
	done := map[string]string{}
	var out []apk.File
	for _, library := range libraries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if library.Name == "libnsgo.so" {
			return nil, fmt.Errorf("native library %s from %s collides with the Android app executable", library.Name, library.owner)
		}
		if previous := done[library.Name]; previous != "" {
			if previous != library.SHA256 {
				return nil, fmt.Errorf("conflicting native library %s", library.Name)
			}
			continue
		}
		done[library.Name] = library.SHA256
		source, err := library.source(ctx)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", library.owner, err)
		}
		if err := verifyNativeChecksum(source, library.SHA256); err != nil {
			return nil, fmt.Errorf("%s/%s: %w", library.owner, library.Name, err)
		}
		if err := validateNativeBinary(source, target); err != nil {
			return nil, fmt.Errorf("native library %s from %s: %w", library.Name, library.owner, err)
		}
		entry := "lib/" + abi + "/" + library.Name
		if prevSum, ok := packaged[entry]; ok {
			if prevSum != library.SHA256 {
				return nil, fmt.Errorf("native library %s from %s collides with another packaged file", library.Name, library.owner)
			}
			continue
		}
		data, err := readVerifiedNativeLibrary(source, library.SHA256)
		if err != nil {
			return nil, fmt.Errorf("%s/%s: %w", library.owner, library.Name, err)
		}
		packaged[entry] = library.SHA256
		out = append(out, apk.File{Name: entry, Data: data})
	}
	return out, nil
}

// harmonyNativeLibraries reads, verifies and validates the third-party shared libraries linked packages declared for harmonyos_arm64 and harmonyos_x64, returning entries under libs/<abi>/<name>.
func (p *project) harmonyNativeLibraries(ctx context.Context) ([]harmony.NativeFile, error) {
	var out []harmony.NativeFile
	for _, spec := range []struct {
		target string
		abi    string
	}{
		{target: "harmonyos_arm64", abi: "arm64-v8a"},
		{target: "harmonyos_x64", abi: "x86_64"},
	} {
		done := map[string]string{}
		for _, library := range p.nativeLibraries[spec.target] {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if previous := done[library.Name]; previous != "" {
				if previous != library.SHA256 {
					return nil, fmt.Errorf("conflicting native library %s for %s", library.Name, spec.target)
				}
				continue
			}
			done[library.Name] = library.SHA256
			source, err := library.source(ctx)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", library.owner, err)
			}
			if err := verifyNativeChecksum(source, library.SHA256); err != nil {
				return nil, fmt.Errorf("%s/%s: %w", library.owner, library.Name, err)
			}
			if err := validateNativeBinary(source, spec.target); err != nil {
				return nil, fmt.Errorf("native library %s from %s: %w", library.Name, library.owner, err)
			}
			data, err := readVerifiedNativeLibrary(source, library.SHA256)
			if err != nil {
				return nil, fmt.Errorf("%s/%s: %w", library.owner, library.Name, err)
			}
			out = append(out, harmony.NativeFile{ABI: spec.abi, Name: library.Name, Data: data})
		}
	}
	return out, nil
}

// matchMacLibraries prevents a universal package from retaining an arm-only library or silently dropping one supplied only for Intel.
func matchMacLibraries(arm, intel string) error {
	list := func(app string) ([]string, error) {
		paths, err := filepath.Glob(filepath.Join(app, "Contents", "Frameworks", "*.dylib"))
		for i := range paths {
			paths[i] = filepath.Base(paths[i])
		}
		return paths, err
	}
	a, err := list(arm)
	if err != nil {
		return err
	}
	b, err := list(intel)
	if err != nil {
		return err
	}
	if !slices.Equal(a, b) {
		return fmt.Errorf("universal macOS libraries differ: arm64 %v, x64 %v", a, b)
	}
	return nil
}
