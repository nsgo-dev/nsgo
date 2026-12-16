// Command updatehttp hands the updater its own HTTP client: linked_test.go checks that it, unlike an app that does not, links net/http.
package main

import (
	"net/http"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/updater"
	"github.com/nsgo-dev/nsgo/updater/updatehttp"
)

func main() {
	updatehttp.Use(http.DefaultClient)
	nsgo.Run(func(cx *core.Scope) core.Node {
		return core.Text{ContentFunc: func() string { return updater.Status(cx).Available.Version }}
	})
}
