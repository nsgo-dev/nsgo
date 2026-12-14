### Fixed

- Isolate `PerfMonitor` rolling frame, cost, commit, latency and GC windows across `nsgotest.App.Mark` phase boundaries, flush short marked phases before transitions, tag logged snapshots with their phase ID, and indicate in `tools/perfcheck` when older `nsgo-fps` logs lack phase-isolation metadata (#4336).
