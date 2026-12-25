package fullmatrix

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
)

// guardEnv names the directory of the go that Guard puts on PATH, which holds the guard's configuration (configFile: the real go, then the targets this run builds, this machine's first) and the record of the builds it refused (refusedFile).
const (
	guardEnv    = "NSGO_FULL_MATRIX_GUARD"
	configFile  = "guard"
	refusedFile = "refused"
	guardPkg    = "github.com/nsgo-dev/nsgo/internal/fullmatrix/goguard"
)

// Guard keeps the go commands a test binary and what it starts to the targets this run builds (Builds), so a test that builds for another system without asking fails the run rather than filling its build cache, and under OnlyEnv has the binary run only the tests that need what Env adds (Needs, Builds). Call it in TestMain and pass m.Run's code to the function it returns, which also fails the run when a test swallowed a refused command's error:
//
//	func TestMain(m *testing.M) { os.Exit(fullmatrix.Guard()(m.Run())) }
//
// It builds goguard, a go that refuses to build, vet or test for a GOOS or GOARCH the run does not build and hands everything else to the real go (RunGuard), and puts it ahead of the real one on PATH. A run that builds everything goes unguarded.
func Guard() func(code int) int {
	if _, ok := only(); ok {
		selectTests(".")
	}
	if matrix().all {
		return func(code int) int { return code }
	}
	return install()
}

// install puts the guard's go on PATH. It leaves PATH alone where there is no go, and fails the run when it cannot build the guard.
func install() func(code int) int {
	pass := func(code int) int { return code }
	if os.Getenv(guardEnv) != "" {
		// A test binary a guarded one started keeps that guard.
		return pass
	}
	real, err := exec.LookPath("go")
	if err != nil {
		return pass
	}
	if real, err = filepath.Abs(real); err != nil {
		return pass
	}
	fail := func(err error) func(int) int {
		return func(int) int {
			fmt.Fprintf(os.Stderr, "FAIL: fullmatrix could not guard this run: %v\n", err)
			return 1
		}
	}
	dir, err := os.MkdirTemp("", "nsgo-fullmatrix-")
	if err != nil {
		return fail(err)
	}
	build := exec.Command(real, "build", "-o", filepath.Join(dir, "go"+exeSuffix), guardPkg)
	build.Env = append(os.Environ(), "GOOS=", "GOARCH=")
	if out, err := build.CombinedOutput(); err != nil {
		os.RemoveAll(dir)
		return fail(fmt.Errorf("building %s: %v\n%s", guardPkg, err, out))
	}
	config := real + "\n" + strings.Join(allowedTargets(), "\n") + "\n"
	if err := os.WriteFile(filepath.Join(dir, configFile), []byte(config), 0o644); err != nil {
		os.RemoveAll(dir)
		return fail(err)
	}
	os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	os.Setenv(guardEnv, dir)
	return func(code int) int {
		defer os.RemoveAll(dir)
		if data, err := os.ReadFile(filepath.Join(dir, refusedFile)); err == nil && len(data) > 0 {
			fmt.Fprintf(os.Stderr, "FAIL: tests built for targets this run does not build (declare them with fullmatrix.Needs, or name them in %s):\n%s", Env, data)
			return 1
		}
		return code
	}
}

// allowedTargets returns the GOOS/GOARCH pairs this run builds, a GOOS of any architecture as goos/*: this machine's first, then what Env names.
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

// RunGuard is goguard's main, the go Guard puts on PATH: it records and refuses a go command that builds for a target the run does not, and runs the real go for everything else, passing on its exit code.
func RunGuard() {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fullmatrix:", err)
		os.Exit(2)
	}
	dir := filepath.Dir(exe)
	config, err := os.ReadFile(filepath.Join(dir, configFile))
	if err != nil {
		fmt.Fprintln(os.Stderr, "fullmatrix:", err)
		os.Exit(2)
	}
	lines := strings.Split(strings.TrimSpace(string(config)), "\n")
	real, allowed := lines[0], lines[1:]
	args := os.Args[1:]
	if target, refused := refuses(args, os.Getenv, allowed); refused {
		command := "go " + strings.Join(args, " ") + " for " + target
		if f, err := os.OpenFile(filepath.Join(dir, refusedFile), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
			fmt.Fprintln(f, command)
			f.Close()
		}
		fmt.Fprintf(os.Stderr, "fullmatrix: refused %s: this run builds only %s; declare the test's targets with fullmatrix.Needs, or name them in %s\n", command, strings.Join(allowed, ", "), Env)
		os.Exit(1)
	}
	os.Exit(runGo(real, args))
}

// refuses reports the GOOS/GOARCH a go command with args builds for and whether it builds and no target in allowed, this machine's first, matches it: a build, install, run, test or vet, or a list that compiles.
func refuses(args []string, getenv func(string) string, allowed []string) (string, bool) {
	var sub string
	switch {
	case len(args) > 2 && args[0] == "-C":
		sub = args[2]
	case len(args) > 1 && strings.HasPrefix(args[0], "-C="):
		sub = args[1]
	case len(args) > 0:
		sub = args[0]
	}
	switch sub {
	case "build", "install", "run", "test", "vet":
	case "list":
		if !slices.ContainsFunc(args, func(a string) bool {
			return strings.HasPrefix(a, "-") && slices.Contains([]string{"export", "export=true", "compiled", "compiled=true"}, strings.TrimLeft(a, "-"))
		}) {
			return "", false
		}
	default:
		return "", false
	}
	hostOS, hostArch, _ := strings.Cut(allowed[0], "/")
	goos, goarch := cmp.Or(getenv("GOOS"), hostOS), cmp.Or(getenv("GOARCH"), hostArch)
	target := goos + "/" + goarch
	return target, !slices.Contains(allowed, target) && !slices.Contains(allowed, goos+"/*")
}

// runChild runs the real go with the guard's standard streams and returns its exit code, leaving an interrupt, which reaches both, to go.
func runChild(real string, args []string) int {
	signal.Ignore(os.Interrupt)
	cmd := exec.Command(real, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			return exit.ExitCode()
		}
		fmt.Fprintln(os.Stderr, "fullmatrix:", err)
		return 1
	}
	return 0
}
