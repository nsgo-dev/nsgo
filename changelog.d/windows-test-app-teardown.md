### Fixed

- Close a test app's windows and end its thread as its test ends under `nsgo test -target windows`, so an earlier test's window no longer paints with the shared Direct2D devices beside the next test's app, which corrupted the heap and crashed the test process (exit code 3221226356).
