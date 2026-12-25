//go:build !darwin && !js && !android

package widget

import "time"

func publish(string, string, []Entry, time.Time) error { return ErrUnsupported }
func publishOptions(string, string, []Option) error    { return ErrUnsupported }
func available() bool                                  { return false }

// declaredParameters reports that the app does not know its kinds' parameters here.
func declaredParameters(string) ([]string, bool) { return nil, false }
