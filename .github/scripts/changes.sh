#!/bin/bash
# Decides what a change can affect, for changes.yml, which documents each answer, and for the jobs that skip changes.yml on a pull request so as not to wait for a second runner (check.yml's Build and vet and test.yml's test), which run it in a step of their own. It writes each answer as key=value to $GITHUB_OUTPUT, or prints it when that is unset, and as NSGO_CHANGES_KEY=value to $GITHUB_ENV, for scoped.sh in the steps after it, from the change EVENT names: a pull_request's merge commit against its first parent, a merge_group's GROUP_BASE..GROUP_HEAD, and true for everything else.
set -euo pipefail
: "${GITHUB_OUTPUT:=/dev/stdout}"
: "${EVENT:=}"

answer() {
  echo "$1=$2" >> "$GITHUB_OUTPUT"
  if [ -n "${GITHUB_ENV:-}" ]; then
    echo "NSGO_CHANGES_$(tr '[:lower:]' '[:upper:]' <<<"$1")=$2" >> "$GITHUB_ENV"
  fi
}
# Without --no-renames a file moved out of an Apple or Windows directory would list only its new path. A failing git diff fails this step, and every job and step gated here runs unless the answer is false.
case "$EVENT" in
  pull_request)
    # The merge commit against its first parent is what the pull request changes.
    changed=$(git diff --name-only --no-renames HEAD^1 HEAD) ;;
  merge_group)
    # The whole batch, not only its last rebased commit, which HEAD^1..HEAD would see.
    changed=$(git diff --name-only --no-renames "$GROUP_BASE" "$GROUP_HEAD") ;;
  *)
    for key in code apple windows windows_ime android web linux; do
      answer "$key" true
    done
    exit 0 ;;
esac
code=false
while IFS= read -r path; do
  case "$path" in
    "" | docs/* | changelog.d/* | *.md) ;;
    *)
      echo "$path is not a docs file, so the jobs for every system run."
      code=true
      break ;;
  esac
done <<< "$changed"
if [ "$code" = false ]; then
  echo "::notice::Every changed file is a docs file, so only the Linux tests, which read the docs, run."
fi
answer code "$code"
apple=false
while IFS= read -r path; do
  [ -n "$path" ] || continue
  case "$path" in
    # Apple's own code wins over the directories below, so a _darwin.go or .m anywhere runs the jobs.
    internal/platform/macos/* | internal/platform/ios/* | internal/platform/apple/* | internal/platform/tvos/* | internal/platform/watchos/* | internal/platform/objcblock/* | \
      *_darwin.go | *_darwin_*.go | *_ios.go | *_ios_*.go | *.m | *.h | *.swift)
      apple=true ;;
    # Code that only other platforms run, Android's Java and runtime included, and the docs. The untagged Go in these directories still compiles for macOS in check.yml's Build and vet job.
    internal/platform/android/* | internal/platform/windows/* | internal/platform/linux/* | internal/platform/web/* | internal/platform/harmonyos/* | internal/platform/miniprogram/* | \
      docs/* | changelog.d/* | *.md)
      ;;
    *)
      apple=true ;;
  esac
  if [ "$apple" = true ]; then
    echo "$path can affect Apple's targets, so the Apple jobs run."
    break
  fi
done <<< "$changed"
if [ "$apple" = false ]; then
  echo "::notice::Every changed file belongs to another platform or the docs, so the Apple jobs skip."
fi
answer apple "$apple"
windows=false
while IFS= read -r path; do
  [ -n "$path" ] || continue
  case "$path" in
    # Windows's own code wins over the directories below, and cmd/nsgo, which the windows job tests, imports internal/platform/android/runtime.
    internal/platform/windows/* | internal/platform/android/runtime/* | *_windows.go | *_windows_*.go)
      windows=true ;;
    # Code that only other platforms run, Android's Java and runtime included, and the docs. The untagged Go in these directories still compiles for Windows in check.yml's Build and vet job.
    internal/platform/macos/* | internal/platform/ios/* | internal/platform/apple/* | internal/platform/tvos/* | internal/platform/watchos/* | internal/platform/objcblock/* | \
      internal/platform/android/* | internal/platform/linux/* | internal/platform/web/* | internal/platform/harmonyos/* | internal/platform/miniprogram/* | \
      docs/* | changelog.d/* | *.md)
      ;;
    *)
      windows=true ;;
  esac
  if [ "$windows" = true ]; then
    echo "$path can affect the Windows backend, so the windows job runs."
    break
  fi
done <<< "$changed"
if [ "$windows" = false ]; then
  echo "::notice::Every changed file belongs to another platform or the docs, so the windows job skips."
fi
answer windows "$windows"
# The IME tests are TestTestHostCommitsCompositionBeforeBlur and TestWindowsCJKIMEComposition in internal/platform/windows and TestTextIMECorpus in internal/testhost/testdata/contract. The list is what they compile and run that touches text input: the Windows backend, the test host and nsgotest's IME corpus, core and the driver, engine and backend beneath it, keys and keystrokes, field editing, selection, ICU segmentation, the view tree, the main-thread queue and layout, the root package the contract app imports, and the module's dependencies. The test host's other test apps under its testdata are not.
windows_ime=false
while IFS= read -r path; do
  case "$path" in
    internal/testhost/testdata/contract/*)
      windows_ime=true ;;
    internal/testhost/testdata/*)
      ;;
    internal/platform/windows/* | internal/testhost/* | nsgotest/* | core/* | internal/driver/* | internal/engine/* | internal/backend/* | \
      keyboard/* | internal/keystroke/* | internal/platform/field/* | internal/platform/textselect/* | internal/platform/icu/* | \
      internal/platform/viewtree/* | internal/platform/queue/* | internal/layout/*)
      windows_ime=true ;;
    */*)
      ;;
    # The root package, which the contract app imports, and the module's dependencies.
    *.go | go.mod | go.sum)
      windows_ime=true ;;
  esac
  if [ "$windows_ime" = true ]; then
    echo "$path can affect IME composition on Windows, so the windows job installs the input methods and runs the IME tests."
    break
  fi
done <<< "$changed"
if [ "$windows_ime" = false ]; then
  echo "::notice::No changed file can affect IME composition on Windows, so the windows job skips installing the input methods and the IME tests."
fi
answer windows_ime "$windows_ime"

# owners prints the platforms a path belongs to alone, docs for a docs file, and nothing for code that every platform shares: android, web and linux below are false only when every changed file is a docs file or another platform's alone. The tool embeds Android's runtime on every system, and a _linux.go file also builds for Android.
owners() {
  case "$1" in
    "" | docs/* | changelog.d/* | *.md) echo docs ;;
    internal/platform/android/runtime/*) ;;
    internal/platform/macos/* | internal/platform/ios/* | internal/platform/apple/* | internal/platform/tvos/* | internal/platform/watchos/* | internal/platform/objcblock/* | \
      *_darwin.go | *_darwin_*.go | *_ios.go | *_ios_*.go | *.m | *.h | *.swift)
      echo apple ;;
    internal/platform/windows/* | *_windows.go | *_windows_*.go) echo windows ;;
    internal/platform/android/* | *_android.go | *_android_*.go) echo android ;;
    internal/platform/linux/* | *_linux.go | *_linux_*.go) echo linux android ;;
    internal/platform/web/* | internal/platform/miniprogram/* | internal/platform/harmonyos/* | *_js.go | *_js_*.go | *_wasm.go | *_wasm_*.go) echo web ;;
  esac
}
for platform in android web linux; do
  affected=false
  while IFS= read -r path; do
    own=$(owners "$path")
    if [ -z "$own" ] || [[ " $own " == *" $platform "* ]]; then
      echo "$path can affect $platform, so its builds run."
      affected=true
      break
    fi
  done <<< "$changed"
  if [ "$affected" = false ]; then
    echo "::notice::Every changed file belongs to another platform or the docs, so $platform's builds skip."
  fi
  answer "$platform" "$affected"
done
