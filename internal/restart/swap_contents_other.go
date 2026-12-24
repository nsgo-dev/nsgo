//go:build !darwin || ios

package restart

func platformSwapPath(a, b string) error { return errSwapUnsupported }
