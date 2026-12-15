//go:build (darwin && !ios) || (linux && !android) || windows

package restart

import "os"

// executable is the program's path as the process started, which Start runs again. An update may rename or replace the running file before the app restarts: Linux's /proc/self/exe then names a deleted inode or the name it was moved to, and Windows' module path the .old name an in-place update renames the running .exe to, while the new version waits at the path the app started from.
var executable, executableErr = os.Executable()
