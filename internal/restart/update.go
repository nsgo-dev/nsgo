package restart

// startUpdate starts what applies a staged update once this process has exited, relaunching the app with args when relaunch is set, where the platform stages one (macOS, SetUpdate); started is false when none is pending.
var startUpdate func(args []string, relaunch bool) (started bool, err error)

// FinishUpdate applies a staged update as the app quits without restarting, once this process has exited, where one is pending (SetUpdate on macOS): the user chose to update, so the next launch runs the new version. It does nothing elsewhere or with none pending.
func FinishUpdate() error {
	if startUpdate == nil {
		return nil
	}
	_, err := startUpdate(nil, false)
	return err
}
