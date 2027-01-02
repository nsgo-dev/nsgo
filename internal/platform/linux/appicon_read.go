//go:build linux && !android

package linux

import (
	"bufio"
	"bytes"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
)

// appIconEnv holds the XDG environment paths used to locate .desktop entries
// and icon themes on Linux. Separated for deterministic unit tests.
type appIconEnv struct {
	home        string
	xdgDataHome string
	xdgDataDirs string
}

func currentAppIconEnv() appIconEnv {
	home, _ := os.UserHomeDir()
	return appIconEnv{
		home:        home,
		xdgDataHome: os.Getenv("XDG_DATA_HOME"),
		xdgDataDirs: os.Getenv("XDG_DATA_DIRS"),
	}
}

func (e appIconEnv) dataDirs() []string {
	var dirs []string
	add := func(dir string) {
		dir = filepath.Clean(strings.TrimSpace(dir))
		if dir == "" || dir == "." || !filepath.IsAbs(dir) {
			return
		}
		if !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	if e.xdgDataHome != "" {
		add(e.xdgDataHome)
	} else if e.home != "" {
		add(filepath.Join(e.home, ".local", "share"))
	}
	raw := e.xdgDataDirs
	if raw == "" {
		raw = "/usr/local/share:/usr/share"
	}
	for dir := range strings.SplitSeq(raw, ":") {
		add(dir)
	}
	// Include standard Flatpak and Snap export locations when not already listed.
	if e.home != "" {
		add(filepath.Join(e.home, ".local", "share", "flatpak", "exports", "share"))
	}
	add("/var/lib/flatpak/exports/share")
	add("/var/lib/snapd/desktop")
	return dirs
}

func (e appIconEnv) iconRoots() []string {
	var roots []string
	add := func(dir string) {
		dir = filepath.Clean(strings.TrimSpace(dir))
		if dir == "" || dir == "." || !filepath.IsAbs(dir) {
			return
		}
		if !slices.Contains(roots, dir) {
			roots = append(roots, dir)
		}
	}
	if e.home != "" {
		add(filepath.Join(e.home, ".icons"))
	}
	for _, dir := range e.dataDirs() {
		add(filepath.Join(dir, "icons"))
	}
	return roots
}

// readAppIcon answers ItemReadAppIcon Count by reading the active GTK icon
// theme name on the main thread and performing .desktop/icon lookup and PNG
// encoding off the main thread.
func (w *window) readAppIcon(appID string, count uint32) {
	theme := ""
	if gtkSettingsGetDefault != nil {
		if settings := gtkSettingsGetDefault(); settings != 0 {
			theme = settingString(settings, "gtk-icon-theme-name")
		}
	}
	env := currentAppIconEnv()
	eng := w.engine
	go func() {
		data, errCode := readAppIconPNG(appID, theme, env)
		ev := driver.Event{Kind: driver.EventAppIcon, Count: count}
		if errCode != "" {
			ev.Text = errCode
		} else {
			ev.Data = data
		}
		if !w.closing.Load() && eng != nil {
			eng.Dispatch(ev)
		}
	}()
}

// readAppIconPNG locates and encodes the icon for appID as PNG bytes.
func readAppIconPNG(appID, activeTheme string, env appIconEnv) ([]byte, string) {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return nil, driver.AppIconNotFound
	}
	iconSpec := lookupDesktopIcon(appID, env)
	var iconPath string
	if iconSpec != "" {
		iconPath = resolveIconPath(iconSpec, activeTheme, driver.DefaultAppIconSize, env)
	}
	if iconPath == "" {
		// Fall back to looking up appID directly in the icon theme (common for
		// Wayland/GTK apps whose app_id matches their icon name).
		base := strings.TrimSuffix(appID, ".desktop")
		if base != iconSpec {
			iconPath = resolveIconPath(base, activeTheme, driver.DefaultAppIconSize, env)
		}
		if iconPath == "" {
			if lower := strings.ToLower(base); lower != base && lower != iconSpec {
				iconPath = resolveIconPath(lower, activeTheme, driver.DefaultAppIconSize, env)
			}
		}
	}
	if iconPath == "" {
		return nil, driver.AppIconNotFound
	}
	data, err := encodeIconFilePNG(iconPath, driver.DefaultAppIconSize)
	if err != nil {
		return nil, err.Error()
	}
	return data, ""
}

type appDesktopEntry struct {
	icon           string
	startupWMClass string
	execBase       string
	name           string
}

// parseDesktopEntry reads the [Desktop Entry] section of a .desktop file.
func parseDesktopEntry(path string) (appDesktopEntry, bool) {
	f, err := os.Open(path)
	if err != nil {
		return appDesktopEntry{}, false
	}
	defer f.Close()
	var entry appDesktopEntry
	inMain := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if inMain {
				break
			}
			inMain = line == "[Desktop Entry]"
			continue
		}
		if !inMain {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		switch key {
		case "Icon":
			entry.icon = val
		case "StartupWMClass":
			entry.startupWMClass = val
		case "Exec":
			entry.execBase = execBinaryName(val)
		case "Name":
			entry.name = val
		}
	}
	return entry, entry.icon != ""
}

// execBinaryName extracts the executable's base name from a .desktop Exec= line,
// skipping leading "env" and KEY=VALUE assignments.
func execBinaryName(execLine string) string {
	fields := splitDesktopExec(execLine)
	for i := range fields {
		tok := fields[i]
		if i == 0 && (tok == "env" || filepath.Base(tok) == "env") {
			continue
		}
		if strings.Contains(tok, "=") && !strings.HasPrefix(tok, "/") {
			continue
		}
		if strings.HasPrefix(tok, "-") {
			continue
		}
		return filepath.Base(tok)
	}
	return ""
}

func splitDesktopExec(s string) []string {
	var out []string
	var cur strings.Builder
	var quote byte
	escaped := false
	for i := range len(s) {
		c := s[i]
		if escaped {
			cur.WriteByte(c)
			escaped = false
			continue
		}
		if c == '\\' && quote != '\'' {
			escaped = true
			continue
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			} else {
				cur.WriteByte(c)
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case ' ', '\t':
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteByte(c)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// lookupDesktopIcon resolves appID to its Icon= value from XDG .desktop entries.
func lookupDesktopIcon(appID string, env appIconEnv) string {
	if filepath.IsAbs(appID) {
		if strings.HasSuffix(strings.ToLower(appID), ".desktop") {
			if entry, ok := parseDesktopEntry(appID); ok {
				return entry.icon
			}
			return ""
		}
		// Match an executable path by its base name against installed entries.
		appID = filepath.Base(appID)
	}
	baseID := strings.TrimSuffix(appID, ".desktop")
	lowerID := strings.ToLower(baseID)
	var appDirs []string
	for _, dir := range env.dataDirs() {
		appDir := filepath.Join(dir, "applications")
		if info, err := os.Stat(appDir); err == nil && info.IsDir() {
			appDirs = append(appDirs, appDir)
		}
	}
	// Fast path: direct filename match (<id>.desktop or lowercase).
	candidates := []string{baseID + ".desktop"}
	if lowerID != baseID {
		candidates = append(candidates, lowerID+".desktop")
	}
	for _, dir := range appDirs {
		for _, name := range candidates {
			if entry, ok := parseDesktopEntry(filepath.Join(dir, name)); ok {
				return entry.icon
			}
		}
	}
	// Secondary scan: match StartupWMClass, Exec binary name, or Name across
	// .desktop files (covers X11 WM_CLASS and reverse-DNS vs short names).
	const maxDesktopScan = 2000
	scanned := 0
	var exactIcon, execIcon, nameIcon string
	for _, dir := range appDirs {
		if scanned >= maxDesktopScan || exactIcon != "" {
			break
		}
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if path != dir && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".desktop") {
				return nil
			}
			scanned++
			if scanned > maxDesktopScan {
				return fs.SkipAll
			}
			entry, ok := parseDesktopEntry(path)
			if !ok {
				return nil
			}
			stem := strings.TrimSuffix(d.Name(), ".desktop")
			if strings.EqualFold(stem, baseID) || strings.EqualFold(entry.startupWMClass, baseID) {
				exactIcon = entry.icon
				return fs.SkipAll
			}
			if execIcon == "" && entry.execBase != "" && strings.EqualFold(entry.execBase, baseID) {
				execIcon = entry.icon
			}
			if nameIcon == "" && entry.name != "" && strings.EqualFold(entry.name, baseID) {
				nameIcon = entry.icon
			}
			return nil
		})
	}
	if exactIcon != "" {
		return exactIcon
	}
	if execIcon != "" {
		return execIcon
	}
	return nameIcon
}

type iconThemeDir struct {
	rel       string
	size      int
	scale     int
	minSize   int
	maxSize   int
	threshold int
	kind      string // "Fixed", "Scalable", "Threshold"
}

type iconThemeIndex struct {
	inherits []string
	dirs     []iconThemeDir
}

func parseIconThemeIndex(path string) (iconThemeIndex, bool) {
	f, err := os.Open(path)
	if err != nil {
		return iconThemeIndex{}, false
	}
	defer f.Close()

	var idx iconThemeIndex
	var dirNames []string
	dirProps := map[string]*iconThemeDir{}
	section := ""

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = line[1 : len(line)-1]
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if section == "Icon Theme" {
			switch key {
			case "Inherits":
				for part := range strings.SplitSeq(val, ",") {
					if p := strings.TrimSpace(part); p != "" {
						idx.inherits = append(idx.inherits, p)
					}
				}
			case "Directories", "ScaledDirectories":
				for part := range strings.SplitSeq(val, ",") {
					if p := strings.TrimSpace(part); p != "" && !slices.Contains(dirNames, p) {
						dirNames = append(dirNames, p)
					}
				}
			}
			continue
		}
		if section == "" {
			continue
		}
		d := dirProps[section]
		if d == nil {
			d = &iconThemeDir{rel: section, scale: 1, threshold: 2, kind: "Threshold"}
			dirProps[section] = d
		}
		switch key {
		case "Size":
			d.size, _ = strconv.Atoi(val)
		case "Scale":
			if n, err := strconv.Atoi(val); err == nil && n > 0 {
				d.scale = n
			}
		case "MinSize":
			d.minSize, _ = strconv.Atoi(val)
		case "MaxSize":
			d.maxSize, _ = strconv.Atoi(val)
		case "Threshold":
			if n, err := strconv.Atoi(val); err == nil && n >= 0 {
				d.threshold = n
			}
		case "Type":
			d.kind = val
		}
	}
	for _, rel := range dirNames {
		if d := dirProps[rel]; d != nil && d.size > 0 {
			if d.minSize <= 0 {
				d.minSize = d.size
			}
			if d.maxSize <= 0 {
				d.maxSize = d.size
			}
			idx.dirs = append(idx.dirs, *d)
		}
	}
	return idx, true
}

// iconDirDistance computes the Freedesktop Icon Theme Specification distance
// between directory d and targetSize (in pixels).
func iconDirDistance(d iconThemeDir, targetSize int) int {
	effSize := d.size * d.scale
	effMin := d.minSize * d.scale
	effMax := d.maxSize * d.scale
	switch d.kind {
	case "Fixed":
		return iconAbsInt(effSize - targetSize)
	case "Scalable":
		if targetSize < effMin {
			return effMin - targetSize
		}
		if targetSize > effMax {
			return targetSize - effMax
		}
		return 0
	default: // Threshold
		thresh := d.threshold * d.scale
		if targetSize < effSize-thresh {
			return effSize - thresh - targetSize
		}
		if targetSize > effSize+thresh {
			return targetSize - (effSize + thresh)
		}
		return 0
	}
}

func iconAbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// resolveIconPath resolves an icon name or absolute path to an icon file on disk.
func resolveIconPath(iconSpec, activeTheme string, targetSize int, env appIconEnv) string {
	iconSpec = strings.TrimSpace(iconSpec)
	if iconSpec == "" {
		return ""
	}
	if filepath.IsAbs(iconSpec) {
		if info, err := os.Stat(iconSpec); err == nil && !info.IsDir() {
			return iconSpec
		}
		return ""
	}
	name := stripIconExt(iconSpec)
	roots := env.iconRoots()

	// Build theme search chain (active theme -> Inherits -> hicolor).
	var queue []string
	if activeTheme != "" {
		queue = append(queue, activeTheme)
	}
	queue = append(queue, "hicolor")
	seenThemes := map[string]bool{}

	for len(queue) > 0 {
		theme := queue[0]
		queue = queue[1:]
		if theme == "" || seenThemes[theme] {
			continue
		}
		seenThemes[theme] = true

		bestPath := ""
		bestDist := math.MaxInt
		bestIsSVG := false
		var inherited []string
		foundIndex := false

		for _, root := range roots {
			themeDir := filepath.Join(root, theme)
			idx, ok := parseIconThemeIndex(filepath.Join(themeDir, "index.theme"))
			if !ok {
				continue
			}
			foundIndex = true
			for _, inh := range idx.inherits {
				if !seenThemes[inh] && !slices.Contains(inherited, inh) {
					inherited = append(inherited, inh)
				}
			}
			for _, d := range idx.dirs {
				dist := iconDirDistance(d, targetSize)
				if dist > bestDist {
					continue
				}
				dirPath := filepath.Join(themeDir, filepath.FromSlash(d.rel))
				for _, ext := range []string{".png", ".svg", ".svgz"} {
					cand := filepath.Join(dirPath, name+ext)
					if info, err := os.Stat(cand); err == nil && !info.IsDir() {
						isSVG := ext != ".png"
						// Prefer closer size; at equal distance, prefer PNG over SVG.
						if dist < bestDist || (dist == bestDist && bestIsSVG && !isSVG) {
							bestPath, bestDist, bestIsSVG = cand, dist, isSVG
						}
						break
					}
				}
			}
		}

		if bestPath != "" {
			return bestPath
		}
		// Fallback when a theme directory exists without an index.theme.
		if !foundIndex {
			if p := lookupIconFallbackDirs(roots, theme, name); p != "" {
				return p
			}
		}
		// Enqueue inherited themes ahead of hicolor.
		if len(inherited) > 0 {
			queue = append(inherited, queue...)
		}
	}

	// Final fallback: pixmaps directories.
	var pixmapDirs []string
	for _, dir := range env.dataDirs() {
		pixmapDirs = append(pixmapDirs, filepath.Join(dir, "pixmaps"))
	}
	if !slices.Contains(pixmapDirs, "/usr/share/pixmaps") {
		pixmapDirs = append(pixmapDirs, "/usr/share/pixmaps")
	}
	for _, dir := range pixmapDirs {
		if iconSpec != name {
			if cand := filepath.Join(dir, iconSpec); iconFileExists(cand) {
				return cand
			}
		}
		for _, ext := range []string{".png", ".svg", ".svgz"} {
			if cand := filepath.Join(dir, name+ext); iconFileExists(cand) {
				return cand
			}
		}
	}
	return ""
}

func lookupIconFallbackDirs(roots []string, theme, name string) string {
	subdirs := []string{
		"128x128/apps", "256x256/apps", "64x64/apps", "scalable/apps",
		"512x512/apps", "48x48/apps", "32x32/apps",
	}
	for _, sub := range subdirs {
		for _, root := range roots {
			dir := filepath.Join(root, theme, filepath.FromSlash(sub))
			for _, ext := range []string{".png", ".svg", ".svgz"} {
				if cand := filepath.Join(dir, name+ext); iconFileExists(cand) {
					return cand
				}
			}
		}
	}
	return ""
}

func stripIconExt(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".png", ".svg", ".svgz", ".jpg", ".jpeg", ".webp", ".xpm":
		return name[:len(name)-len(ext)]
	}
	return name
}

func iconFileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// encodeIconFilePNG reads an icon file (PNG, SVG/SVGZ, JPEG, WebP, etc.) and
// returns PNG bytes sized appropriately for targetSize.
func encodeIconFilePNG(path string, targetSize int) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if driver.SniffImage(raw) == "image/png" {
		if cfg, err := png.DecodeConfig(bytes.NewReader(raw)); err == nil &&
			cfg.Width > 0 && cfg.Height > 0 &&
			int64(cfg.Width)*int64(cfg.Height) <= imagedecode.MaxBitmapPixels &&
			max(cfg.Width, cfg.Height) <= targetSize*2 {
			return raw, nil
		}
	}
	img, err := imagedecode.Decode(raw, imagedecode.Options{
		Layout: imagedecode.RGBA,
		Cover:  targetSize,
		Still:  true,
	})
	if err != nil || img == nil || len(img.Frames) == 0 || img.Width <= 0 || img.Height <= 0 {
		if err != nil {
			return nil, err
		}
		return nil, fs.ErrInvalid
	}
	w, h := img.Width, img.Height
	pix := img.Frames[0].Pix
	if max(w, h) > targetSize*2 {
		if fitted := imagedecode.FitPremultiplied(pix, w, h, targetSize, targetSize); fitted != nil {
			pix, w, h = fitted, targetSize, targetSize
		}
	}
	return imagedecode.EncodePNG(pix, w, h, imagedecode.RGBA)
}
