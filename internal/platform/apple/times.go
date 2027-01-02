//go:build darwin

package apple

import (
	"fmt"
	"os"
	"time"
)

var timesT0 = time.Now()

func timed(what string, start time.Time, n int, text string) {
	if os.Getenv("NSGO_TIMES") != "" {
		fmt.Fprintf(os.Stderr, "    %-8s %6.2f..%6.2f = %5.2f s  %d %s\n", what, start.Sub(timesT0).Seconds(), time.Since(timesT0).Seconds(), time.Since(start).Seconds(), n, text)
	}
}
