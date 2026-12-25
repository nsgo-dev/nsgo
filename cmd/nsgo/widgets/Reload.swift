// The library that nsgo build puts among the frameworks of apps with
// widgets: package widget calls it through purego to reload a kind's
// widgets, as WidgetKit's WidgetCenter has no Objective-C interface.

import WidgetKit

@_cdecl("nsgo_widgets_reload")
public func nsgoWidgetsReload(_ kind: UnsafePointer<CChar>) {
    let kind = String(cString: kind)
    WidgetCenter.shared.reloadTimelines(ofKind: kind)
    // A kind with parameters draws its widgets before iOS 17 and macOS 14 under a kind of its own (Kinds.swift); reloading a kind the extension lacks does nothing.
    if #unavailable(iOS 17.0, macOS 14.0) {
        WidgetCenter.shared.reloadTimelines(ofKind: kind + ":static")
    }
}
