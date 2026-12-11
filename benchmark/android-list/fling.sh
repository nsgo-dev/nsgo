#!/system/bin/sh
# Runs on the device (run.sh pushes it): the fixed fling workload, the same for every app. It prints when each phase starts in seconds of CLOCK_BOOTTIME (/proc/uptime), the clock Perfetto traces in, so frames can be split by phase.
# Usage: fling.sh WIDTH HEIGHT
set -eu
w=$1
h=$2
x=$((w / 2))
low=$((h * 78 / 100))
high=$((h * 28 / 100))
# A 70 ms stroke over half the screen is well above the fling threshold on any phone, so every stroke flings and the next one lands mid-glide.
stroke=70

down() { input swipe "$x" "$low" "$x" "$high" "$stroke"; }
up() { input swipe "$x" "$high" "$x" "$low" "$stroke"; }
mark() { echo "$1 $(cut -d " " -f 1 /proc/uptime)"; }

mark fling-down
for _ in 1 2 3 4 5; do
	down
	sleep 0.3
done
sleep 0.6

mark reversal
for _ in 1 2 3; do
	up
	sleep 0.35
	down
	sleep 0.35
done
sleep 0.6

mark fling-up
for _ in 1 2 3; do
	up
	sleep 0.3
done
# Let the last glide settle inside the trace.
sleep 3
mark end
