#!/bin/bash
# Temporary: runs a test binary with core dumps and a hang watchdog that records every thread's C frames.
bin=$1; shift
ulimit -c unlimited
mkdir -p /tmp/diag
"$bin" "$@" &
pid=$!
(
  sleep 150
  if kill -0 "$pid" 2>/dev/null; then
    {
      echo "==== WATCHDOG hang pid $pid"
      timeout 120 gdb -p "$pid" -batch -nx -ex 'set pagination off' -ex 'thread apply all bt 40'
    } > "/tmp/diag/hang.$pid.txt" 2>&1
    kill -QUIT "$pid"
  fi
) </dev/null >/dev/null 2>&1 &
wd=$!
wait "$pid"; rc=$?
pkill -P "$wd" 2>/dev/null; kill "$wd" 2>/dev/null
core=/tmp/cores/core.$pid
if [ -f "$core" ]; then
  {
    echo "==== CORE pid $pid rc $rc"
    timeout 120 gdb "$bin" "$core" -batch -nx -ex 'set pagination off' -ex 'thread apply all bt 40'
  } > "/tmp/diag/core.$pid.txt" 2>&1
  echo "==== CORE recorded in /tmp/diag/core.$pid.txt" >&2
  rm -f "$core"
fi
exit $rc
