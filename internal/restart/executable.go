//go:build (darwin && !ios) || (linux && !android) || windows

package restart

import "os"

// executable is the program's path as the process started, which Start runs again, where the new version waits after an in-place update renamed or replaced the running file: Linux's /proc/self/exe follows the running file to the name it was moved to, such as the .old an update on Windows renames the running .exe to, and only the path resolved before then does not.
var executable, executableErr = os.Executable()
