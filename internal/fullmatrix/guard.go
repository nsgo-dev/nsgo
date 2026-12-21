package fullmatrix

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// guardEnv names the directory of the go that Guard puts on PATH, beside the record of the builds it refused (refusedFile).
const (
	guardEnv    = "NSGO_FULL_MATRIX_GUARD"
	refusedFile = "refused"
)

// Guard keeps the go commands a test binary and what it starts to the targets this run builds (Builds), so a test that builds for another system without asking fails the run rather than filling its build cache, and under OnlyEnv has the binary run only the tests that need what Env adds (Needs, Builds). Call it in TestMain and pass m.Run's code to the function it returns, which also fails the run when a test swallowed a refused command's error:
//
//	func TestMain(m *testing.M) { os.Exit(fullmatrix.Guard()(m.Run())) }
//
// It puts a go ahead of the real one on PATH, a shell script that refuses to build, vet or test for a GOOS or GOARCH the run does not build and hands everything else to the real go. Windows, which runs no shell scripts, goes unguarded, as does a run that builds everything.
func Guard() func(code int) int {
	if _, ok := only(); ok {
		selectTests(".")
	}
	if matrix().all {
		return func(code int) int { return code }
	}
	return install()
}

// install puts the guard's go on PATH, or leaves PATH alone where it cannot.
func install() func(code int) int {
	pass := func(code int) int { return code }
	if runtime.GOOS == "windows" || os.Getenv(guardEnv) != "" {
		// A test binary a guarded one started keeps that guard.
		return pass
	}
	real := nextGo()
	if real == "" {
		return pass
	}
	dir, err := os.MkdirTemp("", "nsgo-fullmatrix-")
	if err != nil {
		return pass
	}
	refused := filepath.Join(dir, refusedFile)
	if os.WriteFile(filepath.Join(dir, "go"), []byte(guardScript(real, refused, allowedTargets())), 0o755) != nil {
		os.RemoveAll(dir)
		return pass
	}
	os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	os.Setenv(guardEnv, dir)
	return func(code int) int {
		defer os.RemoveAll(dir)
		if data, err := os.ReadFile(refused); err == nil && len(data) > 0 {
			fmt.Fprintf(os.Stderr, "FAIL: tests built for targets this run does not build (declare them with fullmatrix.Needs, or name them in %s):\n%s", Env, data)
			return 1
		}
		return code
	}
}

// nextGo returns the first go on PATH, or nothing.
func nextGo() string {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		path := filepath.Join(dir, "go")
		if info, err := os.Stat(path); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			if abs, err := filepath.Abs(path); err == nil {
				return abs
			}
		}
	}
	return ""
}

// allowedTargets returns the shell patterns of the GOOS/GOARCH pairs this run builds: this machine's and what Env names.
func allowedTargets() []string {
	allowed := []string{host}
	for _, e := range matrix().entries {
		switch {
		case strings.Contains(e, "/"):
			allowed = append(allowed, e)
		case e != Tags && e != Modules:
			allowed = append(allowed, e+"/*")
		}
	}
	return allowed
}

// guardScript is the guard's go: it records and refuses a build, install, run, test, vet or compiling list for a GOOS/GOARCH that no pattern in allowed matches, this machine's first, and runs real for everything else.
func guardScript(real, refused string, allowed []string) string {
	goos, goarch, _ := strings.Cut(allowed[0], "/")
	var patterns []string
	for _, a := range allowed {
		patterns = append(patterns, strings.ReplaceAll(shellQuote(a), "*", "'*'"))
	}
	return `#!/bin/sh
sub=$1
case $sub in
-C) sub=$3 ;;
-C=*) sub=$2 ;;
esac
check=
case $sub in
build|install|run|test|vet) check=1 ;;
list)
	for a in "$@"; do
		case $a in
		-export|--export|-export=true|--export=true|-compiled|--compiled|-compiled=true|--compiled=true) check=1 ;;
		esac
	done
	;;
esac
if [ -n "$check" ]; then
	target=${GOOS:-` + goos + `}/${GOARCH:-` + goarch + `}
	case $target in
	` + strings.Join(patterns, " | ") + `) ;;
	*)
		echo "go $* for $target" >>` + shellQuote(refused) + `
		echo "fullmatrix: refused go $* for $target: this run builds only ` + strings.Join(allowed, ", ") + `; declare the test's targets with fullmatrix.Needs, or name them in ` + Env + `" >&2
		exit 1
		;;
	esac
fi
exec ` + shellQuote(real) + ` "$@"
`
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
