#!/bin/sh
# Traces fling.sh in one installed app on a connected phone, RUNS times, and writes each run's Perfetto trace and gfxinfo beside the device's details in OUT.
# Usage: run.sh PACKAGE OUT [RUNS]   (ANDROID_SERIAL picks the phone when several are connected)
# It changes no setting on the phone: it wakes the screen, starts and stops the app, and removes its own files from /data/local/tmp and /data/misc/perfetto-traces.
set -eu
[ $# -ge 2 ] || { echo "usage: $0 PACKAGE OUT [RUNS]" >&2; exit 2; }
pkg=$1
out=$2
runs=${3:-5}
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
mkdir -p "$out"

adb get-state >/dev/null
adb shell pm path "$pkg" >/dev/null || { echo "$pkg is not installed" >&2; exit 1; }
size=$(adb shell wm size | awk '/Physical size/ {print $3}')
w=${size%x*}
h=${size#*x}
{
	echo "model: $(adb shell getprop ro.product.model)"
	echo "fingerprint: $(adb shell getprop ro.build.fingerprint)"
	echo "sdk: $(adb shell getprop ro.build.version.sdk)"
	echo "size: $size"
	echo "density: $(adb shell wm density | awk '/Physical/ {print $3}')"
	adb shell dumpsys SurfaceFlinger | grep -m1 -E 'refresh-rate|refreshRate' | sed 's/^ */display: /'
	echo "package: $pkg $(adb shell dumpsys package "$pkg" | awk -F= '/versionName/ {print $2; exit}')"
	echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
} >"$out/device.txt"
cat "$out/device.txt"

adb push "$dir/fling.sh" /data/local/tmp/nsgobench-fling.sh >/dev/null 2>&1
trap 'adb shell rm -f /data/local/tmp/nsgobench-fling.sh /data/misc/perfetto-traces/nsgobench.pftrace >/dev/null 2>&1 || true' EXIT

i=1
while [ "$i" -le "$runs" ]; do
	adb shell input keyevent KEYCODE_WAKEUP
	adb shell wm dismiss-keyguard
	adb shell am force-stop "$pkg"
	adb shell monkey -p "$pkg" -c android.intent.category.LAUNCHER 1 >/dev/null 2>&1
	# Let start-up work and the first frames finish before tracing.
	sleep 5
	adb shell dumpsys gfxinfo "$pkg" reset >/dev/null
	adb shell rm -f /data/misc/perfetto-traces/nsgobench.pftrace
	pid=$(adb shell perfetto --background --txt -c - -o /data/misc/perfetto-traces/nsgobench.pftrace <"$dir/trace.pbtx" | tr -d '\r' | tail -n1)
	sleep 2
	adb shell sh /data/local/tmp/nsgobench-fling.sh "$w" "$h" | tr -d "\r" >"$out/run-$i-marks.txt"
	while [ -n "$(adb shell ps -o PID= -p "$pid" | tr -d " \r")" ]; do sleep 1; done
	adb pull /data/misc/perfetto-traces/nsgobench.pftrace "$out/run-$i.pftrace" >/dev/null 2>&1
	adb shell dumpsys gfxinfo "$pkg" >"$out/run-$i-gfxinfo.txt"
	adb shell am force-stop "$pkg"
	echo "run $i: $out/run-$i.pftrace"
	i=$((i + 1))
	sleep 5
done
