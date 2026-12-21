//go:build darwin

package ffi

// The Swift libraries the nsgo tool builds into an app that asks for them,
// found in its bundle at run time by internal/platform/apple and package
// widget: NSGoDeclaredAgeRange and NSGoStoreKit start with the callback
// they answer through and take calls as an ID and a JSON request, and
// NSGoWidgetKit reloads timelines and runs Live Activities. They reenter,
// as Swift may answer on the calling thread.
//
//c0:c
type appLibraries interface {
	//c0:fn symAgeRangeStart
	AgeRangeStart(answer uintptr)
	//c0:fn symAgeRangeCall
	ageRangeCall(id uint32, request *byte)
	//c0:fn symStoreKitStart
	StoreKitStart(answer uintptr)
	//c0:fn symStoreKitCall
	storeKitCall(id uint32, request *byte)
	//c0:fn symWidgetsReload
	widgetsReload(kind *byte)
	//c0:fn symActivityStart
	activityStart(kind, id, state *byte, push int32) uintptr
	//c0:fn symActivityUpdate
	activityUpdate(id, state, alert *byte) uintptr
	//c0:fn symActivityEnd
	activityEnd(id, state *byte, final, dismissal int32, at float64) uintptr
	//c0:fn symActivityList
	ActivityList() uintptr
	//c0:fn symActivityEnabled
	ActivityEnabled() int32
	//c0:fn symWidgetKitFree
	WidgetKitFree(p uintptr)
	//c0:fn symActivityListen
	ActivityListen(events uintptr)
}

var symAgeRangeStart, symAgeRangeCall, symStoreKitStart, symStoreKitCall uintptr

var (
	symWidgetsReload                                                     uintptr
	symActivityStart, symActivityUpdate, symActivityEnd, symActivityList uintptr
	symActivityEnabled, symWidgetKitFree, symActivityListen              uintptr
)

// BindAgeRange finds NSGoDeclaredAgeRange's functions in lib, a handle
// purego.Dlopen returned, returning the name of the first it lacks, or "".
func BindAgeRange(lib uintptr) (missing string) {
	return bindAll(lib, []binding{{&symAgeRangeStart, "nsgo_agerange_start"}, {&symAgeRangeCall, "nsgo_agerange_call"}})
}

// AgeRangeCall sends NSGoDeclaredAgeRange call id's request.
func AgeRangeCall(id uint32, request string) { ageRangeCall(id, cString(request)) }

// BindStoreKit finds NSGoStoreKit's functions in lib, as BindAgeRange.
func BindStoreKit(lib uintptr) (missing string) {
	return bindAll(lib, []binding{{&symStoreKitStart, "nsgo_storekit_start"}, {&symStoreKitCall, "nsgo_storekit_call"}})
}

// StoreKitCall sends NSGoStoreKit call id's request.
func StoreKitCall(id uint32, request string) { storeKitCall(id, cString(request)) }

// BindWidgetsReload finds NSGoWidgetKit's nsgo_widgets_reload in lib, as
// BindAgeRange.
func BindWidgetsReload(lib uintptr) (missing string) {
	return bindAll(lib, []binding{{&symWidgetsReload, "nsgo_widgets_reload"}})
}

// WidgetsReload asks WidgetKit to read the timeline of widgets of kind again.
func WidgetsReload(kind string) { widgetsReload(cString(kind)) }

// BindActivities finds NSGoWidgetKit's Live Activities functions in lib,
// as BindAgeRange.
func BindActivities(lib uintptr) (missing string) {
	return bindAll(lib, []binding{
		{&symActivityStart, "nsgo_activity_start"}, {&symActivityUpdate, "nsgo_activity_update"},
		{&symActivityEnd, "nsgo_activity_end"}, {&symActivityList, "nsgo_activity_list"},
		{&symActivityEnabled, "nsgo_activity_enabled"}, {&symWidgetKitFree, "nsgo_free"},
	})
}

// BindActivityListen finds NSGoWidgetKit's nsgo_activity_listen in lib, as
// BindAgeRange.
func BindActivityListen(lib uintptr) (missing string) {
	return bindAll(lib, []binding{{&symActivityListen, "nsgo_activity_listen"}})
}

// ActivityStart starts a Live Activity, returning the library's answer,
// which the caller frees with WidgetKitFree.
func ActivityStart(kind, id, state string, push int32) uintptr {
	return activityStart(cString(kind), cString(id), cString(state), push)
}

// ActivityUpdate updates a Live Activity, as ActivityStart.
func ActivityUpdate(id, state, alert string) uintptr {
	return activityUpdate(cString(id), cString(state), cString(alert))
}

// ActivityEnd ends a Live Activity, as ActivityStart.
func ActivityEnd(id, state string, final, dismissal int32, at float64) uintptr {
	return activityEnd(cString(id), cString(state), final, dismissal, at)
}
