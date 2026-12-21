//go:build (linux && !android && !nsgoandroidhost && !nsgotui) || (windows && !nsgotui && !nsgoandroidhost)

package ble

import (
	"slices"
	"strings"
)

func sortDevices(list []Device) {
	slices.SortFunc(list, func(a, b Device) int {
		if a.Connected != b.Connected {
			if a.Connected {
				return -1
			}
			return 1
		}
		an, bn := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if an != bn {
			return strings.Compare(an, bn)
		}
		return strings.Compare(string(a.DeviceID), string(b.DeviceID))
	})
}

// scanSlot serializes scan backends: a replacement scan waits until the
// previous scan has stopped its discovery before touching the adapter again.
type scanSlot struct {
	token chan struct{}
}

func newScanSlot() scanSlot {
	s := scanSlot{token: make(chan struct{}, 1)}
	s.token <- struct{}{}
	return s
}

func (s *scanSlot) acquire(stop <-chan struct{}) bool {
	select {
	case <-s.token:
		select {
		case <-stop:
			s.token <- struct{}{}
			return false
		default:
			return true
		}
	case <-stop:
		return false
	}
}

func (s *scanSlot) release() { s.token <- struct{}{} }
