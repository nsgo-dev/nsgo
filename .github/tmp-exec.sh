#!/bin/bash
# Temporary: runs a test binary with core dumps and a hang watchdog that prints every thread's C frames.
bin=$1; shift
ulimit -c unlimited
mkdir -p /tmp/diag
"$bin" "$@" &
pid=$!
(
  sleep 90
  if kill -0 "$pid" 2>/dev/null; then
    {
      echo "==== WATCHDOG hang pid $pid"
      timeout 120 gdb -p "$pid" -batch -nx -ex 'set pagination off' -ex 'thread apply all bt 40'
    } > "/tmp/diag/hang.$pid.txt" 2>&1
    cat "/tmp/diag/hang.$pid.txt" >&2
    kill -QUIT "$pid"
  fi
) &
wait "$pid"; rc=$?
core=/tmp/cores/core.$pid
if [ -f "$core" ]; then
  {
    echo "==== CORE pid $pid rc $rc"
    timeout 120 gdb "$bin" "$core" -batch -nx -ex 'set pagination off' -ex 'thread apply all bt 40'
  } > "/tmp/diag/core.$pid.txt" 2>&1
  cat "/tmp/diag/core.$pid.txt" >&2
  rm -f "$core"
fi
exit $rc
