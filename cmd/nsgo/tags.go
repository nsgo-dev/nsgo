package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

// goTags merges GOFLAGS, project tags (including release_tags for the release variant), and the tool's tags.
func goTags(ctx context.Context, p *project, env []string, extra ...string) ([]string, error) {
	flags, err := goFlags(ctx, p.Dir, env)
	if err != nil {
		return nil, err
	}
	tags := append(append(goFlagTags(flags), p.Build.Tags...), p.testTags...)
	if p.buildReleaseTags && !p.devClient && !p.testBinary {
		tags = append(tags, p.Build.ReleaseTags...)
	}
	if p.steamBuild(envTarget(env)) {
		tags = append(tags, steamBuildTag)
	}
	if p.channel() == channelStore && strings.HasPrefix(envTarget(env), "macos_") {
		tags = append(tags, appStoreBuildTag)
	}
	tags = append(tags, extra...)
	return uniqueTags(tags), nil
}

// tagsArgs is the -tags flag for tags, or nothing for none, so GOFLAGS's own -tags still applies.
func tagsArgs(tags []string) []string {
	if len(tags) == 0 {
		return nil
	}
	return []string{"-tags", strings.Join(tags, ",")}
}

type goEnvCacheKey struct {
	goenv, goenvFile, goenvData    string
	goenvExists                    bool
	home, xdgConfig, appData       string
	goflags, goexperiment          string
	gotmpdir, goos, goarch, goroot string
}

type goEnvCacheVal struct {
	goflags      string
	goexperiment string
	gotmpdir     string
	goos         string
	goarch       string
	goroot       string
}

var (
	goEnvCache       sync.Map     // goEnvCacheKey -> goEnvCacheVal
	goEnvCacheMisses atomic.Int64 // number of go env invocations (observed by tests)
)

func lastEnvValue(env []string, key string) string {
	return lastEnvValueForOS(runtime.GOOS, env, key)
}

func lastEnvValueForOS(goos string, env []string, key string) string {
	val := ""
	for _, entry := range env {
		k, v, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if goos == "windows" {
			if strings.EqualFold(k, key) {
				val = v
			}
		} else if k == key {
			val = v
		}
	}
	return val
}

func isAbsPathForOS(goos, p string) bool {
	if goos == runtime.GOOS {
		return filepath.IsAbs(p)
	}
	if goos == "windows" {
		return (len(p) >= 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/')) ||
			strings.HasPrefix(p, `\\`) || strings.HasPrefix(p, "//")
	}
	return strings.HasPrefix(p, "/")
}

func joinPathForOS(goos string, elem ...string) string {
	if goos == runtime.GOOS {
		return filepath.Join(elem...)
	}
	if goos == "windows" {
		parts := make([]string, 0, len(elem))
		for i, e := range elem {
			if e == "" {
				continue
			}
			if i > 0 {
				e = strings.TrimLeft(e, `\/`)
			}
			e = strings.TrimRight(e, `\/`)
			if e != "" {
				parts = append(parts, e)
			}
		}
		return strings.Join(parts, `\`)
	}
	return path.Join(elem...)
}

// defaultGoEnvFile returns Go's default environment settings file path for goos
// under env, matching cmd/go's EnvFile and os.UserConfigDir rules, or "" when
// no user config directory is defined.
func defaultGoEnvFile(goos string, env []string) string {
	var dir string
	switch goos {
	case "windows":
		dir = lastEnvValueForOS(goos, env, "AppData")
		if dir == "" {
			return ""
		}
	case "darwin", "ios":
		home := lastEnvValueForOS(goos, env, "HOME")
		if home == "" {
			return ""
		}
		dir = home + "/Library/Application Support"
	case "plan9":
		home := lastEnvValueForOS(goos, env, "home")
		if home == "" {
			return ""
		}
		dir = home + "/lib"
	default: // Unix
		if xdg := lastEnvValueForOS(goos, env, "XDG_CONFIG_HOME"); xdg != "" {
			if !strings.HasPrefix(xdg, "/") {
				return ""
			}
			dir = xdg
		} else {
			home := lastEnvValueForOS(goos, env, "HOME")
			if home == "" {
				return ""
			}
			dir = home + "/.config"
		}
	}
	return joinPathForOS(goos, dir, "go", "env")
}

// effectiveGoEnvFile returns the user Go settings file path read by the go
// command on goos in dir under env, or "" when GOENV=off or no settings file
// path is defined.
func effectiveGoEnvFile(goos, dir string, env []string) string {
	var p string
	if goenv := lastEnvValueForOS(goos, env, "GOENV"); goenv != "" {
		if goenv == "off" {
			return ""
		}
		p = goenv
	} else {
		p = defaultGoEnvFile(goos, env)
	}
	if p != "" && dir != "" && !isAbsPathForOS(goos, p) {
		return joinPathForOS(goos, dir, p)
	}
	return p
}

// cachedGoEnv queries GOFLAGS, GOEXPERIMENT, GOTMPDIR, GOOS, GOARCH and GOROOT
// in one go env -json call and caches the result per effective environment for
// the lifetime of the process.
func cachedGoEnv(ctx context.Context, dir string, env []string) (goEnvCacheVal, error) {
	fullEnv := append(os.Environ(), env...)
	goenvPath := lastEnvValue(fullEnv, "GOENV")
	goenvFile := effectiveGoEnvFile(runtime.GOOS, dir, fullEnv)
	goenvExists := false
	goenvData := ""
	if goenvFile != "" {
		if raw, err := os.ReadFile(goenvFile); err == nil {
			goenvExists = true
			goenvData = string(raw)
		}
	}
	key := goEnvCacheKey{
		goenv:        goenvPath,
		goenvFile:    goenvFile,
		goenvExists:  goenvExists,
		goenvData:    goenvData,
		home:         lastEnvValue(fullEnv, "HOME"),
		xdgConfig:    lastEnvValue(fullEnv, "XDG_CONFIG_HOME"),
		appData:      lastEnvValue(fullEnv, "AppData"),
		goflags:      lastEnvValue(fullEnv, "GOFLAGS"),
		goexperiment: lastEnvValue(fullEnv, "GOEXPERIMENT"),
		gotmpdir:     lastEnvValue(fullEnv, "GOTMPDIR"),
		goos:         lastEnvValue(fullEnv, "GOOS"),
		goarch:       lastEnvValue(fullEnv, "GOARCH"),
		goroot:       lastEnvValue(fullEnv, "GOROOT"),
	}
	if v, ok := goEnvCache.Load(key); ok {
		return v.(goEnvCacheVal), nil
	}
	goEnvCacheMisses.Add(1)
	out, err := execute(ctx, processCommand{
		name: "go", args: []string{"env", "-json", "GOFLAGS", "GOEXPERIMENT", "GOTMPDIR", "GOOS", "GOARCH", "GOROOT"}, dir: dir, env: fullEnv,
	})
	if err != nil {
		return goEnvCacheVal{}, err
	}
	var parsed struct {
		GOFLAGS      string `json:"GOFLAGS"`
		GOEXPERIMENT string `json:"GOEXPERIMENT"`
		GOTMPDIR     string `json:"GOTMPDIR"`
		GOOS         string `json:"GOOS"`
		GOARCH       string `json:"GOARCH"`
		GOROOT       string `json:"GOROOT"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil {
		return goEnvCacheVal{}, err
	}
	val := goEnvCacheVal{
		goflags:      strings.TrimSpace(parsed.GOFLAGS),
		goexperiment: strings.TrimSpace(parsed.GOEXPERIMENT),
		gotmpdir:     parsed.GOTMPDIR,
		goos:         parsed.GOOS,
		goarch:       parsed.GOARCH,
		goroot:       parsed.GOROOT,
	}
	goEnvCache.Store(key, val)
	return val, nil
}

// goFlags returns the GOFLAGS the go command takes in dir under env, which counts what go env -w set.
func goFlags(ctx context.Context, dir string, env []string) (string, error) {
	if !hasCustomRunner(ctx) {
		val, err := cachedGoEnv(ctx, dir, env)
		if err != nil {
			return "", fmt.Errorf("go env GOFLAGS: %w", err)
		}
		return val.goflags, nil
	}
	out, err := execute(ctx, processCommand{
		name: "go", args: []string{"env", "GOFLAGS"}, dir: dir, env: append(os.Environ(), env...),
	})
	if err != nil {
		return "", fmt.Errorf("go env GOFLAGS: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// goFlagTags returns the tags of GOFLAGS's -tags settings. The go command takes each GOFLAGS entry as -flag=value, with one dash or two, and a later -tags replaces an earlier one, as on a command line.
func goFlagTags(flags string) []string {
	var tags []string
	for field := range strings.FieldsSeq(flags) {
		if strings.HasPrefix(field, "--") {
			field = field[1:]
		}
		value, ok := strings.CutPrefix(field, "-tags=")
		if !ok {
			continue
		}
		tags = tags[:0]
		for tag := range strings.SplitSeq(value, ",") {
			if tag = strings.TrimSpace(tag); tag != "" {
				tags = append(tags, tag)
			}
		}
	}
	return tags
}

// uniqueTags returns tags without empty and repeated ones, in their first order.
func uniqueTags(tags []string) []string {
	seen := make(map[string]bool, len(tags))
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		if tag != "" && !seen[tag] {
			seen[tag] = true
			out = append(out, tag)
		}
	}
	return out
}

// targetTags are the tags target's build adds to the app's, as buildHarmony, watchos.go and miniprogram.go pass them: nsgoharmony for harmonyos, nsgowatch for watchos and watchos_simulator, and miniprogramTags for every miniprogram_<platform>.
func targetTags(target string) []string {
	switch os, _, _ := strings.Cut(target, "_"); os {
	case "tui":
		return []string{"nsgotui"}
	case "harmonyos":
		return []string{"nsgoharmony"}
	case "watchos":
		return []string{"nsgowatch"}
	case "miniprogram":
		return miniprogramTags
	case "minigame":
		return minigameTags
	}
	return nil
}
