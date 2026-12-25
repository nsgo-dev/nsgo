package core

import "github.com/nsgo-dev/nsgo/internal/driver"

// inspectWebViews makes every web view inspectable, as in all but release builds (nsgo_release); a variable, so tests check both.
var inspectWebViews = driver.DevToolsAvailable
