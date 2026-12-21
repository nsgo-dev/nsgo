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
	nwEndpointCreateHost(hostname *byte, port *byte) objc.ID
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
	NwPathMonitorSetUpdateHandler(monitor uintptr, updateHandler objc.Block)
	//c0:fn symNwPathMonitorStart
	NwPathMonitorStart(monitor uintptr)
	//c0:fn symNwProxyConfigAddExcludedDomain
	nwProxyConfigAddExcludedDomain(config objc.ID, excludedDomain *byte)
	//c0:fn symNwProxyConfigCreateHttpConnect
	optNwProxyConfigCreateHttpConnect(proxyEndpoint objc.ID, proxyTlsOptions objc.ID) objc.ID
	//c0:fn symNwProxyConfigCreateSocksv5
	optNwProxyConfigCreateSocksv5(proxyEndpoint objc.ID) objc.ID
	//c0:fn symNwProxyConfigSetUsernameAndPassword
	nwProxyConfigSetUsernameAndPassword(proxyConfig objc.ID, username *byte, password *byte)
	//c0:fn symNwRelease
	NwRelease(obj uintptr)
	//c0:fn symNwTlsCreateOptions
	NwTlsCreateOptions() objc.ID
}

// NwEndpointCreateHost is nw_endpoint_create_host, of Go strings.
func NwEndpointCreateHost(host string, port string) objc.ID {
	return nwEndpointCreateHost(cString(host), cString(port))
}

// NwProxyConfigAddExcludedDomain is nw_proxy_config_add_excluded_domain, of Go strings, which macOS 14 and iOS 17 have: ask HasNwProxyConfigAddExcludedDomain first.
func NwProxyConfigAddExcludedDomain(config objc.ID, domain string) {
	need(symNwProxyConfigAddExcludedDomain, "NwProxyConfigAddExcludedDomain")
	nwProxyConfigAddExcludedDomain(config, cString(domain))
}

// NwProxyConfigSetUsernameAndPassword is nw_proxy_config_set_username_and_password, of Go strings, which macOS 14 and iOS 17 have: ask HasNwProxyConfigSetUsernameAndPassword first.
func NwProxyConfigSetUsernameAndPassword(config objc.ID, user string, password string) {
	need(symNwProxyConfigSetUsernameAndPassword, "NwProxyConfigSetUsernameAndPassword")
	nwProxyConfigSetUsernameAndPassword(config, cString(user), cString(password))
}

// HasNwProxyConfigAddExcludedDomain reports whether nw_proxy_config_add_excluded_domain exists, once LoadNetwork has run.
func HasNwProxyConfigAddExcludedDomain() bool { return symNwProxyConfigAddExcludedDomain != 0 }

// HasNwProxyConfigCreateHttpConnect reports whether nw_proxy_config_create_http_connect exists, once LoadNetwork has run.
func HasNwProxyConfigCreateHttpConnect() bool { return symNwProxyConfigCreateHttpConnect != 0 }

// NwProxyConfigCreateHttpConnect calls the function of that name, which only some systems have, as macOS 14 and iOS 17 have it: ask HasNwProxyConfigCreateHttpConnect first.
func NwProxyConfigCreateHttpConnect(endpoint objc.ID, tls objc.ID) objc.ID {
	need(symNwProxyConfigCreateHttpConnect, "NwProxyConfigCreateHttpConnect")
	return optNwProxyConfigCreateHttpConnect(endpoint, tls)
}

// HasNwProxyConfigCreateSocksv5 reports whether nw_proxy_config_create_socksv5 exists, once LoadNetwork has run.
func HasNwProxyConfigCreateSocksv5() bool { return symNwProxyConfigCreateSocksv5 != 0 }

// NwProxyConfigCreateSocksv5 calls the function of that name, which only some systems have, as macOS 14 and iOS 17 have it: ask HasNwProxyConfigCreateSocksv5 first.
func NwProxyConfigCreateSocksv5(endpoint objc.ID) objc.ID {
	need(symNwProxyConfigCreateSocksv5, "NwProxyConfigCreateSocksv5")
	return optNwProxyConfigCreateSocksv5(endpoint)
}

// HasNwProxyConfigSetUsernameAndPassword reports whether nw_proxy_config_set_username_and_password exists, once LoadNetwork has run.
func HasNwProxyConfigSetUsernameAndPassword() bool {
	return symNwProxyConfigSetUsernameAndPassword != 0
}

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
