//go:build nsgo_release && !nsgodev && !nsgoautomation && !nsgotest && !nsgodevtools

package devtools

func installImpl(...Option)                       {}
func setOpenImpl(bool)                            {}
func toggleImpl()                                 {}
func isOpenImpl() bool                            { return false }
func activateDockImpl(string)                     {}
func openPaletteImpl()                            {}
func usePluginImpl(Plugin) func()                 { return func() {} }
func registerDockImpl(DockEntry) func()           { return func() {} }
func registerCommandImpl(Command) func()          { return func() {} }
func executeCommandImpl(string) bool              { return false }
func pushMessageImpl(Message)                     {}
func clearMessagesImpl()                          {}
func setStateImpl(string, any)                    {}
func getStateImpl(string) (any, bool)             { return nil, false }
func subscribeStateImpl(string, func(any)) func() { return func() {} }
func logImpl(LogLevel, string)                    {}
func clearLogsImpl()                              {}
