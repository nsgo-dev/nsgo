//go:build linux && !android

package linux

import (
	"net/textproto"
	"runtime"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
	"golang.org/x/net/http/httpguts"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var videoHTTP struct {
	setup, filterEvent uintptr
}

// source-setup may run on a streaming thread. Its data is immutable and
// indexed by an integer handle owned by the GTK thread.
var videoHTTPRequests sync.Map

type videoHTTPRequest struct {
	uri     string
	headers *driver.VideoHeaders
}

func bindVideoHTTP(gst uintptr) {
	for name, fn := range map[string]*uintptr{
		"gst_uri_handler_get_uri":      &ffi.Sym.GstUriHandlerGetUri,
		"gst_structure_new_empty":      &ffi.Sym.GstStructureNewEmpty,
		"gst_structure_free":           &ffi.Sym.GstStructureFree,
		"gst_structure_set":            &ffi.Sym.GstStructureSet,
		"gst_resource_error_quark":     &ffi.Sym.GstResourceErrorQuark,
		"gst_element_message_full":     &ffi.Sym.GstElementMessageFull,
		"gst_element_get_static_pad":   &ffi.Sym.GstElementGetStaticPad,
		"gst_pad_add_probe":            &ffi.Sym.GstPadAddProbe,
		"gst_pad_probe_info_get_event": &ffi.Sym.GstPadProbeInfoGetEvent,
		"gst_event_has_name":           &ffi.Sym.GstEventHasName,
	} {
		bindSym(fn, gst, name)
	}
	bindSym(&ffi.Sym.GTypeNameFromInstance, gobjectLib, "g_type_name_from_instance")
	bindSym(&ffi.Sym.GObjectClassFindProperty, gobjectLib, "g_object_class_find_property")
	bindSym(&ffi.Sym.GStrdup, glibLib, "g_strdup")
	videoHTTP.setup = ffi.VideoSourceSetup(videoSourceSetup)
	videoHTTP.filterEvent = ffi.VideoFilterHTTPEvent(videoFilterHTTPEvent)
}

func videoSourceSetup(pipeline, source, key uintptr) {
	value, ok := videoHTTPRequests.Load(key)
	if !ok {
		return
	}
	request := value.(videoHTTPRequest)
	location := ffi.GstUriHandlerGetUri(source)
	uri := goString(location)
	gFree(location)
	if uri != request.uri {
		return
	}
	if goString(ffi.GTypeNameFromInstance(source)) != "GstSoupHTTPSrc" {
		const errorMessage = 1 << 1 // GST_MESSAGE_ERROR
		const settingsError = 13    // GST_RESOURCE_ERROR_SETTINGS
		msg := ffi.GStrdup(cstr("Video.Headers requires GStreamer's souphttpsrc HTTP source."))
		ffi.GstElementMessageFull(pipeline, errorMessage, ffi.GstResourceErrorQuark(), settingsError, msg, 0, cstr("videohttp.go"), cstr("videoSourceSetup"), 0)
		return
	}

	fields := ffi.GstStructureNewEmpty(cstr("headers"))
	defer ffi.GstStructureFree(fields)
	var userAgent bool
	for name, value := range request.headers.All {
		if !httpguts.ValidHeaderFieldName(name) || !httpguts.ValidHeaderFieldValue(value) {
			continue
		}
		switch name = textproto.CanonicalMIMEHeaderKey(name); name {
		case "Range", "Accept-Encoding":
			// GStreamer controls byte ranges and must receive the original bytes.
		case "Cookie":
			// souphttpsrc disables its cookie jar when given explicit cookies.
			cookies := stringArray([]string{value})
			ffi.GObjectSetPointer(source, cstr("cookies"), cookies.array(), 0)
			runtime.KeepAlive(cookies)
		case "User-Agent":
			userAgent = true
			ffi.GObjectSetString(source, cstr("user-agent"), cstr(value), 0)
		default:
			const gTypeString = 16 << 2
			ffi.GstStructureSet(fields, cstr(name), gTypeString, cstr(value), 0)
		}
	}
	// Old souphttpsrc versions forward extra headers across origins. Even
	// versions with location-trusted do not strip the user-agent property.
	class := *(*uintptr)(cPointer(source))
	if userAgent || ffi.GObjectClassFindProperty(class, cstr("location-trusted")) == 0 {
		ffi.GObjectSetInt(source, cstr("automatic-redirect"), 0, 0)
	} else {
		ffi.GObjectSetInt(source, cstr("location-trusted"), 0, 0)
	}
	ffi.GObjectSetPointer(source, cstr("extra-headers"), fields, 0)

	// Adaptive demuxers use souphttpsrc's HTTP event to copy request headers
	// to their own segment downloads. Limit the app's headers to this source.
	const downstreamEvent = 1 << 6 // GST_PAD_PROBE_TYPE_EVENT_DOWNSTREAM
	pad := ffi.GstElementGetStaticPad(source, cstr("src"))
	ffi.GstPadAddProbe(pad, downstreamEvent, videoHTTP.filterEvent, 0, 0)
	gObjectUnref(pad)
}

func videoFilterHTTPEvent(_, info, _ uintptr) int32 {
	const drop, pass = 0, 1 // GST_PAD_PROBE_DROP, GST_PAD_PROBE_OK
	if event := ffi.GstPadProbeInfoGetEvent(info); event != 0 && ffi.GstEventHasName(event, cstr("http-headers")) != 0 {
		return drop
	}
	return pass
}

func videoHTTPSource(source string) bool {
	scheme, _, found := strings.Cut(source, "://")
	return found && (strings.EqualFold(scheme, "http") || strings.EqualFold(scheme, "https"))
}
