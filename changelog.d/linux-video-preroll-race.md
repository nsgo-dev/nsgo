### Fixed

- A `Video` on Linux no longer stays unloaded for good, with no error, when the machine is busy as it opens: uridecodebin3 could start the source before its decoder left READY (gstreamer#5450), so the pipeline never prerolled. NSGo now moves the decoder to PAUSED first.
- Closing a Linux app's window now stops its videos: their GStreamer pipelines kept playing, and decoding, until the process exited.
