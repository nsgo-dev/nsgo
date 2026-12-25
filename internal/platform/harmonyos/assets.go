//go:build js && wasm

package harmonyos

import (
	"context"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

func readAsset(ctx context.Context, path string) ([]byte, error) {
	return readAssetProgress(ctx, path, nil)
}

func readAssetProgress(ctx context.Context, path string, progress func(loaded, total int64)) ([]byte, error) {
	base := js.Global().Get("document").Get("baseURI").String()
	return imageload.FetchAssetProgress(ctx, base, "resources/"+path, progress)
}
