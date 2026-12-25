//go:build !darwin && !linux && !windows

package imageload

func onNetworkVolume(string) bool { return false }
