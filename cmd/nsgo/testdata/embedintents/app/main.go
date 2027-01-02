package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/widget"
)

func main() {
	widget.OnIntent(func(_ context.Context, in widget.Intent) (string, error) {
		if in.Values["name"] == "fail" {
			return "", errors.New("refused: " + in.ID)
		}
		return fmt.Sprintf("go:%s:%s", in.ID, in.Values["name"]), nil
	})
	nsgo.Run(func(*core.Scope) core.Node { return core.View{} })
}
