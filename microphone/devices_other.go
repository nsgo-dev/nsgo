//go:build ios || (!darwin && !windows && !(linux && !android) && !(js && wasm && !nsgominiprogram && !nsgoharmony))

package microphone

// systemDevices lists no inputs: this target either lists devices through the recorder bridge (Android) or records from its default input alone.
func systemDevices() []Device { return nil }

// watchSystemDevices hears nothing, as systemDevices lists nothing to change.
func watchSystemDevices() {}
