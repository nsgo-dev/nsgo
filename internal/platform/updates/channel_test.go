//go:build !nsgo_noupdates

package updates

import (
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestRequestOf(t *testing.T) {
	if got := RequestOf(&driver.MountItem{}); !reflect.DeepEqual(got, driver.UpdateRequest{}) {
		t.Errorf("RequestOf without Update = %+v", got)
	}
	r := driver.UpdateRequest{Channel: "beta", Phased: true, RolloutID: 9, Mirrors: []string{"https://m.example/"}, Source: "origin", Accepted: map[string]string{"https://example.com/nsgo-update.yaml": "9"}}
	if got := RequestOf(&driver.MountItem{Payload: &r}); !reflect.DeepEqual(got, r) {
		t.Errorf("RequestOf = %+v, want %+v", got, r)
	}
}
