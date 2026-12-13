package linux

import (
	"os"
	"path/filepath"
	"strings"
)

// trayBarDark reports whether the desktop panel or top bar hosting
// StatusNotifierItem icons is dark. GNOME Shell and Unity keep a dark top bar
// even in their light style; KDE Plasma follows its desktop theme in plasmarc
// when that names a dark or light variant (such as breeze-dark in Breeze
// Twilight) and otherwise follows the session color scheme; other desktops
// follow appDark.
func trayBarDark(appDark bool) bool {
	return linuxTrayBarDark(
		appDark,
		os.Getenv("XDG_CURRENT_DESKTOP"),
		os.Getenv("XDG_SESSION_DESKTOP"),
		os.Getenv("DESKTOP_SESSION"),
		readPlasmaTheme,
	)
}

func linuxTrayBarDark(appDark bool, currentDesktop, sessionDesktop, desktopSession string, plasmaTheme func() string) bool {
	switch linuxDesktopFamily(currentDesktop, sessionDesktop, desktopSession) {
	case "gnome", "unity":
		return true
	case "kde":
		if plasmaTheme != nil {
			theme := strings.ToLower(strings.TrimSpace(plasmaTheme()))
			switch {
			case strings.Contains(theme, "dark"):
				return true
			case strings.Contains(theme, "light"):
				return false
			}
		}
		return appDark
	default:
		return appDark
	}
}

func linuxDesktopFamily(currentDesktop, sessionDesktop, desktopSession string) string {
	for _, raw := range []string{currentDesktop, sessionDesktop, desktopSession} {
		for token := range strings.SplitSeq(raw, ":") {
			switch strings.ToLower(strings.TrimSpace(token)) {
			case "gnome", "gnome-classic", "gnome-flashback":
				return "gnome"
			case "unity", "unity7":
				return "unity"
			case "kde", "plasma", "plasma5", "plasma6", "plasmax11", "plasmawayland":
				return "kde"
			}
		}
	}
	return ""
}

func readPlasmaTheme() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return ""
		}
		dir = filepath.Join(home, ".config")
	}
	data, err := os.ReadFile(filepath.Join(dir, "plasmarc"))
	if err != nil {
		return ""
	}
	return parsePlasmaTheme(string(data))
}

func parsePlasmaTheme(content string) string {
	inTheme := false
	for line := range strings.Lines(content) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inTheme = strings.EqualFold(strings.TrimSpace(line[1:len(line)-1]), "Theme")
			continue
		}
		if !inTheme {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if ok && strings.EqualFold(strings.TrimSpace(key), "name") {
			return strings.TrimSpace(val)
		}
	}
	return ""
}
