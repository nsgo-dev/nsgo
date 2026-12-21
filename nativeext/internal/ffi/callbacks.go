//go:build (darwin && !ios) || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64))

package ffi

// A callback's target is a named function of this package, as c0 calls it
// directly; it forwards to a function variable package nativeext sets
// once, through the exported function of the callback's name, before that
// function hands the callback's address to an extension. Their parameters
// are those of nsgo_nativeext.h's host entries.

var logFn func(uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=log
type logCB func(hostHandle, level, msgPtr, msgLen uintptr) uintptr

func log(hostHandle, level, msgPtr, msgLen uintptr) uintptr {
	return logFn(hostHandle, level, msgPtr, msgLen)
}

// Log makes fn what the host's log entry calls, and returns the entry's
// address.
func Log(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	logFn = fn
	return logCBAddr()
}

var postEngineFn func(uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=postEngine
type postEngineCB func(hostHandle, taskFn, userData, outTaskID uintptr) uintptr

func postEngine(hostHandle, taskFn, userData, outTaskID uintptr) uintptr {
	return postEngineFn(hostHandle, taskFn, userData, outTaskID)
}

// PostEngine makes fn what the host's post_engine entry calls, and returns
// the entry's address.
func PostEngine(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	postEngineFn = fn
	return postEngineCBAddr()
}

var cancelTaskFn func(uintptr, uintptr) uintptr

//c0:callback conv=c target=cancelTask
type cancelTaskCB func(hostHandle, taskID uintptr) uintptr

func cancelTask(hostHandle, taskID uintptr) uintptr { return cancelTaskFn(hostHandle, taskID) }

// CancelTask makes fn what the host's cancel_task entry calls, and returns
// the entry's address.
func CancelTask(fn func(uintptr, uintptr) uintptr) uintptr {
	cancelTaskFn = fn
	return cancelTaskCBAddr()
}

var invokeHostFn func(uintptr, uintptr) uintptr

//c0:callback conv=c target=invokeHost
type invokeHostCB func(hostHandle, request uintptr) uintptr

func invokeHost(hostHandle, request uintptr) uintptr { return invokeHostFn(hostHandle, request) }

// InvokeHost makes fn what the host's invoke_host entry calls, and returns
// the entry's address.
func InvokeHost(fn func(uintptr, uintptr) uintptr) uintptr {
	invokeHostFn = fn
	return invokeHostCBAddr()
}

var createResourceFn func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=createResource
type createResourceCB func(hostHandle, kind, release, userData, outHandle uintptr) uintptr

func createResource(hostHandle, kind, release, userData, outHandle uintptr) uintptr {
	return createResourceFn(hostHandle, kind, release, userData, outHandle)
}

// CreateResource makes fn what the host's create_resource entry calls, and
// returns the entry's address.
func CreateResource(fn func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	createResourceFn = fn
	return createResourceCBAddr()
}

var releaseHandleFn func(uintptr, uintptr) uintptr

//c0:callback conv=c target=releaseHandle
type releaseHandleCB func(hostHandle, resourceHandle uintptr) uintptr

func releaseHandle(hostHandle, resourceHandle uintptr) uintptr {
	return releaseHandleFn(hostHandle, resourceHandle)
}

// ReleaseHandle makes fn what the host's release_handle entry calls, and
// returns the entry's address.
func ReleaseHandle(fn func(uintptr, uintptr) uintptr) uintptr {
	releaseHandleFn = fn
	return releaseHandleCBAddr()
}
