// Package appdirs computes the standard per-OS data, cache, logs and
// configuration directories for an app ID. Both core and internal/engine
// call it so scope-free lookups and Scope.*Dir() cannot drift.
package appdirs

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Dirs holds the standard per-OS directories for an app ID.
type Dirs struct {
	Data   string
	Cache  string
	Logs   string
	Config string
}

// For returns app id's standard directories on the current OS using os.Getenv.
func For(id string) Dirs {
	return Resolve(runtime.GOOS, id, os.Getenv)
}

// Resolve computes app id's standard directories for goos using env.
func Resolve(goos, id string, env func(string) string) Dirs {
	data, cache, logs := Base(goos, id, env)
	return Dirs{
		Data:   data,
		Cache:  cache,
		Logs:   logs,
		Config: Config(goos, id, data, env),
	}
}

// Base returns app id's data, cache and logs directories for goos using env:
// Application Support, Caches and, on macOS, Logs in Library on Apple platforms;
// %APPDATA%, %LOCALAPPDATA% and its Logs on Windows; XDG_DATA_HOME,
// XDG_CACHE_HOME and XDG_STATE_HOME on Linux and other XDG systems (each
// ignored where relative, as the XDG Base Directory specification requires),
// each with a directory named by id, or "default" when id names no safe
// directory. Android's runtime supplies the app's data and cache directories
// via NSGO_DATA_DIR and NSGO_CACHE_DIR. On iOS, watchOS and Android, logs go in
// the data directory. All are "" on js and wasip1.
func Base(goos, id string, env func(string) string) (data, cache, logs string) {
	home := env("HOME")
	under := func(dir, rest string) string {
		if dir == "" {
			return ""
		}
		return filepath.Join(dir, rest)
	}
	switch goos {
	case "android":
		data, cache = env("NSGO_DATA_DIR"), env("NSGO_CACHE_DIR")
		return data, cache, under(data, "logs")
	case "js", "wasip1":
		return "", "", ""
	case "darwin", "ios":
		data, cache = under(home, "Library/Application Support"), under(home, "Library/Caches")
		if goos == "darwin" {
			logs = under(home, "Library/Logs")
		}
	case "windows":
		data, cache = env("APPDATA"), env("LOCALAPPDATA")
	default:
		// The XDG Base Directory specification has a relative path, which would follow the directory the app starts in, ignored, as is a relative HOME.
		home = absolutePOSIX(home)
		data, cache, logs = absolutePOSIX(env("XDG_DATA_HOME")), absolutePOSIX(env("XDG_CACHE_HOME")), absolutePOSIX(env("XDG_STATE_HOME"))
		if data == "" {
			data = under(home, ".local/share")
		}
		if cache == "" {
			cache = under(home, ".cache")
		}
		if logs == "" {
			logs = under(home, ".local/state")
		}
	}
	name := DirName(id)
	data, cache, logs = under(data, name), under(cache, name), under(logs, name)
	switch goos {
	case "windows":
		// Local, not roaming: logs stay on the machine that wrote them.
		logs = under(cache, "Logs")
	case "ios":
		// Not under Caches, which the system purges.
		logs = under(data, "logs")
	}
	return data, cache, logs
}

// Config returns app id's configuration directory for goos using env:
// XDG_CONFIG_HOME, else ~/.config, with a directory named by id on Linux and
// other XDG systems, ignoring relative paths as Base does, and data on the
// platforms that keep no configuration apart from data (macOS, iOS, Windows,
// Android, js and wasip1).
func Config(goos, id, data string, env func(string) string) string {
	switch goos {
	case "android", "js", "darwin", "ios", "windows", "wasip1":
		return data
	}
	config := absolutePOSIX(env("XDG_CONFIG_HOME"))
	if config == "" {
		home := absolutePOSIX(env("HOME"))
		if home == "" {
			return ""
		}
		config = filepath.Join(home, ".config")
	}
	return filepath.Join(config, DirName(id))
}

// absolutePOSIX is path, or "" where it is not an absolute POSIX path.
// Using POSIX rules rather than filepath.IsAbs keeps Resolve("linux", ...)
// independent of the host OS when tested on Windows.
func absolutePOSIX(path string) string {
	if !strings.HasPrefix(path, "/") {
		return ""
	}
	return path
}

// DirName is the directory segment of app id: id itself, or "default" when id
// is empty, "." or "..", or contains "/", "\\", ":" or NUL (which could escape
// its parent directory or form a drive or alternate data stream path on Windows).
func DirName(id string) string {
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, "/\\:\x00") {
		return "default"
	}
	return id
}
