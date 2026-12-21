//go:build darwin

package ffi

import (
	"github.com/ebitengine/purego/objc"
)

// Network's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type networkCalls interface {
	//c0:fn symNwEndpointCreateHost
	nwEndpointCreateHost(host *byte, port *byte) objc.ID
	//c0:fn symNwPathGetStatus
	NwPathGetStatus(path uintptr) int32
	//c0:fn symNwPathIsExpensive
	NwPathIsExpensive(path uintptr) bool
	//c0:fn symNwPathMonitorCancel
	NwPathMonitorCancel(monitor uintptr)
	//c0:fn symNwPathMonitorCreate
	NwPathMonitorCreate() uintptr
	//c0:fn symNwPathMonitorSetQueue
	NwPathMonitorSetQueue(monitor uintptr, queue uintptr)
	//c0:fn symNwPathMonitorSetUpdateHandler
	NwPathMonitorSetUpdateHandler(monitor uintptr, handler objc.Block)
	//c0:fn symNwPathMonitorStart
	NwPathMonitorStart(monitor uintptr)
	//c0:fn symNwProxyConfigAddExcludedDomain
	nwProxyConfigAddExcludedDomain(config objc.ID, domain *byte)
	//c0:fn symNwProxyConfigCreateHttpConnect
	NwProxyConfigCreateHttpConnect(endpoint objc.ID, tls objc.ID) objc.ID
	//c0:fn symNwProxyConfigCreateSocksv5
	NwProxyConfigCreateSocksv5(endpoint objc.ID) objc.ID
	//c0:fn symNwProxyConfigSetUsernameAndPassword
	nwProxyConfigSetUsernameAndPassword(config objc.ID, user *byte, password *byte)
	//c0:fn symNwRelease
	NwRelease(object uintptr)
	//c0:fn symNwTlsCreateOptions
	NwTlsCreateOptions() objc.ID
}

// NwEndpointCreateHost is nw_endpoint_create_host, of Go strings.
func NwEndpointCreateHost(host string, port string) objc.ID {
	return nwEndpointCreateHost(cString(host), cString(port))
}

// NwProxyConfigAddExcludedDomain is nw_proxy_config_add_excluded_domain, of Go strings.
func NwProxyConfigAddExcludedDomain(config objc.ID, domain string) {
	nwProxyConfigAddExcludedDomain(config, cString(domain))
}

// NwProxyConfigSetUsernameAndPassword is nw_proxy_config_set_username_and_password, of Go strings.
func NwProxyConfigSetUsernameAndPassword(config objc.ID, user string, password string) {
	nwProxyConfigSetUsernameAndPassword(config, cString(user), cString(password))
}

// HasNwEndpointCreateHost reports whether nw_endpoint_create_host exists, once LoadNetwork has run.
func HasNwEndpointCreateHost() bool { return symNwEndpointCreateHost != 0 }

// HasNwPathGetStatus reports whether nw_path_get_status exists, once LoadNetwork has run.
func HasNwPathGetStatus() bool { return symNwPathGetStatus != 0 }

// HasNwPathIsExpensive reports whether nw_path_is_expensive exists, once LoadNetwork has run.
func HasNwPathIsExpensive() bool { return symNwPathIsExpensive != 0 }

// HasNwPathMonitorCancel reports whether nw_path_monitor_cancel exists, once LoadNetwork has run.
func HasNwPathMonitorCancel() bool { return symNwPathMonitorCancel != 0 }

// HasNwPathMonitorCreate reports whether nw_path_monitor_create exists, once LoadNetwork has run.
func HasNwPathMonitorCreate() bool { return symNwPathMonitorCreate != 0 }

// HasNwPathMonitorSetQueue reports whether nw_path_monitor_set_queue exists, once LoadNetwork has run.
func HasNwPathMonitorSetQueue() bool { return symNwPathMonitorSetQueue != 0 }

// HasNwPathMonitorSetUpdateHandler reports whether nw_path_monitor_set_update_handler exists, once LoadNetwork has run.
func HasNwPathMonitorSetUpdateHandler() bool { return symNwPathMonitorSetUpdateHandler != 0 }

// HasNwPathMonitorStart reports whether nw_path_monitor_start exists, once LoadNetwork has run.
func HasNwPathMonitorStart() bool { return symNwPathMonitorStart != 0 }

// HasNwProxyConfigAddExcludedDomain reports whether nw_proxy_config_add_excluded_domain exists, once LoadNetwork has run.
func HasNwProxyConfigAddExcludedDomain() bool { return symNwProxyConfigAddExcludedDomain != 0 }

// HasNwProxyConfigCreateHttpConnect reports whether nw_proxy_config_create_http_connect exists, once LoadNetwork has run.
func HasNwProxyConfigCreateHttpConnect() bool { return symNwProxyConfigCreateHttpConnect != 0 }

// HasNwProxyConfigCreateSocksv5 reports whether nw_proxy_config_create_socksv5 exists, once LoadNetwork has run.
func HasNwProxyConfigCreateSocksv5() bool { return symNwProxyConfigCreateSocksv5 != 0 }

// HasNwProxyConfigSetUsernameAndPassword reports whether nw_proxy_config_set_username_and_password exists, once LoadNetwork has run.
func HasNwProxyConfigSetUsernameAndPassword() bool {
	return symNwProxyConfigSetUsernameAndPassword != 0
}

// HasNwRelease reports whether nw_release exists, once LoadNetwork has run.
func HasNwRelease() bool { return symNwRelease != 0 }

// HasNwTlsCreateOptions reports whether nw_tls_create_options exists, once LoadNetwork has run.
func HasNwTlsCreateOptions() bool { return symNwTlsCreateOptions != 0 }

var (
	symNwEndpointCreateHost                uintptr
	symNwPathGetStatus                     uintptr
	symNwPathIsExpensive                   uintptr
	symNwPathMonitorCancel                 uintptr
	symNwPathMonitorCreate                 uintptr
	symNwPathMonitorSetQueue               uintptr
	symNwPathMonitorSetUpdateHandler       uintptr
	symNwPathMonitorStart                  uintptr
	symNwProxyConfigAddExcludedDomain      uintptr
	symNwProxyConfigCreateHttpConnect      uintptr
	symNwProxyConfigCreateSocksv5          uintptr
	symNwProxyConfigSetUsernameAndPassword uintptr
	symNwRelease                           uintptr
	symNwTlsCreateOptions                  uintptr
)

func init() {
	networkLib.bind(&symNwEndpointCreateHost, "nw_endpoint_create_host")
	networkLib.bind(&symNwPathGetStatus, "nw_path_get_status")
	networkLib.bind(&symNwPathIsExpensive, "nw_path_is_expensive")
	networkLib.bind(&symNwPathMonitorCancel, "nw_path_monitor_cancel")
	networkLib.bind(&symNwPathMonitorCreate, "nw_path_monitor_create")
	networkLib.bind(&symNwPathMonitorSetQueue, "nw_path_monitor_set_queue")
	networkLib.bind(&symNwPathMonitorSetUpdateHandler, "nw_path_monitor_set_update_handler")
	networkLib.bind(&symNwPathMonitorStart, "nw_path_monitor_start")
	networkLib.bind(&symNwProxyConfigAddExcludedDomain, "nw_proxy_config_add_excluded_domain")
	networkLib.bind(&symNwProxyConfigCreateHttpConnect, "nw_proxy_config_create_http_connect")
	networkLib.bind(&symNwProxyConfigCreateSocksv5, "nw_proxy_config_create_socksv5")
	networkLib.bind(&symNwProxyConfigSetUsernameAndPassword, "nw_proxy_config_set_username_and_password")
	networkLib.bind(&symNwRelease, "nw_release")
	networkLib.bind(&symNwTlsCreateOptions, "nw_tls_create_options")
}
