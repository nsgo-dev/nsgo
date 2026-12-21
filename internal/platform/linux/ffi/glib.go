//go:build linux && !android

package ffi

import "unsafe"

// glibSymbols holds the addresses of GLib, GObject and GIO's functions.
type glibSymbols struct {
	GActionActivate                       uintptr // g_action_activate
	GActionGetEnabled                     uintptr // g_action_get_enabled
	GActionGetName                        uintptr // g_action_get_name
	GActionGetParameterType               uintptr // g_action_get_parameter_type
	GActionGetState                       uintptr // g_action_get_state
	GActionGroupActivateAction            uintptr // g_action_group_activate_action
	GActionMapAddAction                   uintptr // g_action_map_add_action
	GActionMapRemoveAction                uintptr // g_action_map_remove_action
	GAppInfoGetCommandline                uintptr // g_app_info_get_commandline
	GAppInfoGetDisplayName                uintptr // g_app_info_get_display_name
	GArrayUnref                           uintptr // g_array_unref
	GBookmarkFileFree                     uintptr // g_bookmark_file_free
	GBookmarkFileGetApplications          uintptr // g_bookmark_file_get_applications
	GBookmarkFileGetUris                  uintptr // g_bookmark_file_get_uris
	GBookmarkFileHasApplication           uintptr // g_bookmark_file_has_application
	GBookmarkFileLoadFromFile             uintptr // g_bookmark_file_load_from_file
	GBookmarkFileNew                      uintptr // g_bookmark_file_new
	GBookmarkFileRemoveApplication        uintptr // g_bookmark_file_remove_application
	GBookmarkFileRemoveItem               uintptr // g_bookmark_file_remove_item
	GBookmarkFileToData                   uintptr // g_bookmark_file_to_data
	GBusGetSync                           uintptr // g_bus_get_sync
	GBusOwnNameOnConnection               uintptr // g_bus_own_name_on_connection
	GBusUnownName                         uintptr // g_bus_unown_name
	GBusUnwatchName                       uintptr // g_bus_unwatch_name
	GBusWatchName                         uintptr // g_bus_watch_name
	GBytesGetData                         uintptr // g_bytes_get_data
	GBytesIconGetType                     uintptr // g_bytes_icon_get_type
	GBytesIconNew                         uintptr // g_bytes_icon_new
	GBytesNew                             uintptr // g_bytes_new
	GBytesNewTake                         uintptr // g_bytes_new_take
	GBytesNewWithFreeFunc                 uintptr // g_bytes_new_with_free_func
	GBytesRef                             uintptr // g_bytes_ref
	GBytesUnref                           uintptr // g_bytes_unref
	GCancellableCancel                    uintptr // g_cancellable_cancel
	GCancellableNew                       uintptr // g_cancellable_new
	GContentTypeGetMimeType               uintptr // g_content_type_get_mime_type
	GContentTypeGuess                     uintptr // g_content_type_guess
	GDateTimeNewFromUnixUtc               uintptr // g_date_time_new_from_unix_utc
	GDateTimeToUnix                       uintptr // g_date_time_to_unix
	GDateTimeUnref                        uintptr // g_date_time_unref
	GDbusAddressGetForBusSync             uintptr // g_dbus_address_get_for_bus_sync
	GDbusConnectionCall                   uintptr // g_dbus_connection_call
	GDbusConnectionCallFinish             uintptr // g_dbus_connection_call_finish
	GDbusConnectionCallSync               uintptr // g_dbus_connection_call_sync
	GDbusConnectionCallWithUnixFdListSync uintptr // g_dbus_connection_call_with_unix_fd_list_sync
	GDbusConnectionCloseSync              uintptr // g_dbus_connection_close_sync
	GDbusConnectionEmitSignal             uintptr // g_dbus_connection_emit_signal
	GDbusConnectionGetUniqueName          uintptr // g_dbus_connection_get_unique_name
	GDbusConnectionNewForAddressSync      uintptr // g_dbus_connection_new_for_address_sync
	GDbusConnectionRegisterObject         uintptr // g_dbus_connection_register_object
	GDbusConnectionSignalSubscribe        uintptr // g_dbus_connection_signal_subscribe
	GDbusConnectionSignalUnsubscribe      uintptr // g_dbus_connection_signal_unsubscribe
	GDbusConnectionUnregisterObject       uintptr // g_dbus_connection_unregister_object
	GDbusMethodInvocationReturnDbusError  uintptr // g_dbus_method_invocation_return_dbus_error
	GDbusMethodInvocationReturnValue      uintptr // g_dbus_method_invocation_return_value
	GDbusNodeInfoLookupInterface          uintptr // g_dbus_node_info_lookup_interface
	GDbusNodeInfoNewForXml                uintptr // g_dbus_node_info_new_for_xml
	GDbusProxyGetCachedProperty           uintptr // g_dbus_proxy_get_cached_property
	GDbusProxyGetNameOwner                uintptr // g_dbus_proxy_get_name_owner
	GDbusProxyNewForBus                   uintptr // g_dbus_proxy_new_for_bus
	GDbusProxyNewForBusFinish             uintptr // g_dbus_proxy_new_for_bus_finish
	GDesktopAppInfoNew                    uintptr // g_desktop_app_info_new
	GDgettext                             uintptr // g_dgettext
	GEnumGetValueByNick                   uintptr // g_enum_get_value_by_nick
	GErrorCopy                            uintptr // g_error_copy
	GErrorFree                            uintptr // g_error_free
	GErrorNewLiteral                      uintptr // g_error_new_literal
	GFileGetPath                          uintptr // g_file_get_path
	GFileGetType                          uintptr // g_file_get_type
	GFileGetUri                           uintptr // g_file_get_uri
	GFileNewForPath                       uintptr // g_file_new_for_path
	GFileNewForUri                        uintptr // g_file_new_for_uri
	GFileTrash                            uintptr // g_file_trash
	GFilenameToUri                        uintptr // g_filename_to_uri
	GFree                                 uintptr // g_free
	GGetMonotonicTime                     uintptr // g_get_monotonic_time
	GGetenv                               uintptr // g_getenv
	GHashTableLookup                      uintptr // g_hash_table_lookup
	GHashTableUnref                       uintptr // g_hash_table_unref
	GHostnameIsIpAddress                  uintptr // g_hostname_is_ip_address
	GIdleAdd                              uintptr // g_idle_add
	GIdleAddFull                          uintptr // g_idle_add_full
	GInitiallyUnownedGetType              uintptr // g_initially_unowned_get_type
	GInputStreamClose                     uintptr // g_input_stream_close
	GInputStreamCloseAsync                uintptr // g_input_stream_close_async
	GInputStreamRead                      uintptr // g_input_stream_read
	GInputStreamReadBytesAsync            uintptr // g_input_stream_read_bytes_async
	GInputStreamReadBytesFinish           uintptr // g_input_stream_read_bytes_finish
	GIoErrorQuark                         uintptr // g_io_error_quark
	GKeyFileFree                          uintptr // g_key_file_free
	GKeyFileGetString                     uintptr // g_key_file_get_string
	GKeyFileLoadFromData                  uintptr // g_key_file_load_from_data
	GKeyFileNew                           uintptr // g_key_file_new
	GListAppend                           uintptr // g_list_append
	GListFree                             uintptr // g_list_free
	GListModelGetItem                     uintptr // g_list_model_get_item
	GListModelGetNItems                   uintptr // g_list_model_get_n_items
	GMainContextFindSourceByUserData      uintptr // g_main_context_find_source_by_user_data
	GMainContextIteration                 uintptr // g_main_context_iteration
	GMainContextNew                       uintptr // g_main_context_new
	GMainContextPopThreadDefault          uintptr // g_main_context_pop_thread_default
	GMainContextPushThreadDefault         uintptr // g_main_context_push_thread_default
	GMainContextUnref                     uintptr // g_main_context_unref
	GMainContextWakeup                    uintptr // g_main_context_wakeup
	GMalloc                               uintptr // g_malloc
	GMalloc0                              uintptr // g_malloc0
	GMemoryInputStreamNewFromBytes        uintptr // g_memory_input_stream_new_from_bytes
	GMenuAppend                           uintptr // g_menu_append
	GMenuAppendItem                       uintptr // g_menu_append_item
	GMenuAppendSection                    uintptr // g_menu_append_section
	GMenuAppendSubmenu                    uintptr // g_menu_append_submenu
	GMenuInsertItem                       uintptr // g_menu_insert_item
	GMenuInsertSection                    uintptr // g_menu_insert_section
	GMenuInsertSubmenu                    uintptr // g_menu_insert_submenu
	GMenuItemNew                          uintptr // g_menu_item_new
	GMenuItemNewSubmenu                   uintptr // g_menu_item_new_submenu
	GMenuItemSetAttributeValue            uintptr // g_menu_item_set_attribute_value
	GMenuItemSetIcon                      uintptr // g_menu_item_set_icon
	GMenuModelGetItemAttributeValue       uintptr // g_menu_model_get_item_attribute_value
	GMenuModelGetItemLink                 uintptr // g_menu_model_get_item_link
	GMenuNew                              uintptr // g_menu_new
	GMenuRemove                           uintptr // g_menu_remove
	GNetworkMonitorGetDefault             uintptr // g_network_monitor_get_default
	GNetworkMonitorGetNetworkAvailable    uintptr // g_network_monitor_get_network_available
	GNetworkMonitorGetNetworkMetered      uintptr // g_network_monitor_get_network_metered
	GObjectClassFindProperty              uintptr // g_object_class_find_property
	GObjectGet                            uintptr // g_object_get
	GObjectGetData                        uintptr // g_object_get_data
	GObjectNew                            uintptr // g_object_new
	GObjectNotify                         uintptr // g_object_notify
	GObjectRef                            uintptr // g_object_ref
	GObjectRefSink                        uintptr // g_object_ref_sink
	GObjectRunDispose                     uintptr // g_object_run_dispose
	GObjectSet                            uintptr // g_object_set
	GObjectSetData                        uintptr // g_object_set_data
	GObjectSetProperty                    uintptr // g_object_set_property
	GObjectUnref                          uintptr // g_object_unref
	GObjectWeakRef                        uintptr // g_object_weak_ref
	GPtrArrayForeach                      uintptr // g_ptr_array_foreach
	GPtrArraySetSize                      uintptr // g_ptr_array_set_size
	GPtrArraySizedNew                     uintptr // g_ptr_array_sized_new
	GPtrArrayUnref                        uintptr // g_ptr_array_unref
	GQuarkToString                        uintptr // g_quark_to_string
	GSetPrgname                           uintptr // g_set_prgname
	GSetenv                               uintptr // g_setenv
	GSettingsGetBoolean                   uintptr // g_settings_get_boolean
	GSettingsGetString                    uintptr // g_settings_get_string
	GSettingsNew                          uintptr // g_settings_new
	GSettingsSchemaHasKey                 uintptr // g_settings_schema_has_key
	GSettingsSchemaSourceGetDefault       uintptr // g_settings_schema_source_get_default
	GSettingsSchemaSourceLookup           uintptr // g_settings_schema_source_lookup
	GSettingsSchemaUnref                  uintptr // g_settings_schema_unref
	GShellParseArgv                       uintptr // g_shell_parse_argv
	GSignalConnectData                    uintptr // g_signal_connect_data
	GSignalConnectObject                  uintptr // g_signal_connect_object
	GSignalEmitByName                     uintptr // g_signal_emit_by_name
	GSignalHandlerDisconnect              uintptr // g_signal_handler_disconnect
	GSignalHandlerFind                    uintptr // g_signal_handler_find
	GSignalHandlerIsConnected             uintptr // g_signal_handler_is_connected
	GSignalStopEmissionByName             uintptr // g_signal_stop_emission_by_name
	GSimpleActionGroupNew                 uintptr // g_simple_action_group_new
	GSimpleActionNew                      uintptr // g_simple_action_new
	GSimpleActionNewStateful              uintptr // g_simple_action_new_stateful
	GSimpleActionSetEnabled               uintptr // g_simple_action_set_enabled
	GSimpleActionSetState                 uintptr // g_simple_action_set_state
	GSlistFree                            uintptr // g_slist_free
	GSourceDestroy                        uintptr // g_source_destroy
	GSourceRemove                         uintptr // g_source_remove
	GStrdup                               uintptr // g_strdup
	GStrfreev                             uintptr // g_strfreev
	GTimeoutAdd                           uintptr // g_timeout_add
	GTryMalloc                            uintptr // g_try_malloc
	GTypeAddInterfaceStatic               uintptr // g_type_add_interface_static
	GTypeCheckInstanceIsA                 uintptr // g_type_check_instance_is_a
	GTypeCheckValueHolds                  uintptr // g_type_check_value_holds
	GTypeClassPeekParent                  uintptr // g_type_class_peek_parent
	GTypeClassRef                         uintptr // g_type_class_ref
	GTypeInterfacePeek                    uintptr // g_type_interface_peek
	GTypeNameFromInstance                 uintptr // g_type_name_from_instance
	GTypeQuery                            uintptr // g_type_query
	GTypeRegisterStaticSimple             uintptr // g_type_register_static_simple
	GUnixFdListAppend                     uintptr // g_unix_fd_list_append
	GUnixFdListGet                        uintptr // g_unix_fd_list_get
	GUnixFdListNew                        uintptr // g_unix_fd_list_new
	GUnsetenv                             uintptr // g_unsetenv
	GUtf8Strlen                           uintptr // g_utf8_strlen
	GValueGetBoxed                        uintptr // g_value_get_boxed
	GValueGetObject                       uintptr // g_value_get_object
	GValueInit                            uintptr // g_value_init
	GValueSetBoolean                      uintptr // g_value_set_boolean
	GValueSetDouble                       uintptr // g_value_set_double
	GValueSetInt                          uintptr // g_value_set_int
	GValueSetObject                       uintptr // g_value_set_object
	GValueSetString                       uintptr // g_value_set_string
	GValueTakeBoxed                       uintptr // g_value_take_boxed
	GValueTakeObject                      uintptr // g_value_take_object
	GValueUnset                           uintptr // g_value_unset
	GVariantGetBoolean                    uintptr // g_variant_get_boolean
	GVariantGetChildValue                 uintptr // g_variant_get_child_value
	GVariantGetDouble                     uintptr // g_variant_get_double
	GVariantGetFixedArray                 uintptr // g_variant_get_fixed_array
	GVariantGetHandle                     uintptr // g_variant_get_handle
	GVariantGetInt32                      uintptr // g_variant_get_int32
	GVariantGetString                     uintptr // g_variant_get_string
	GVariantGetTypeString                 uintptr // g_variant_get_type_string
	GVariantGetUint16                     uintptr // g_variant_get_uint16
	GVariantGetUint32                     uintptr // g_variant_get_uint32
	GVariantGetUint64                     uintptr // g_variant_get_uint64
	GVariantGetVariant                    uintptr // g_variant_get_variant
	GVariantLookupValue                   uintptr // g_variant_lookup_value
	GVariantNChildren                     uintptr // g_variant_n_children
	GVariantNewArray                      uintptr // g_variant_new_array
	GVariantNewBoolean                    uintptr // g_variant_new_boolean
	GVariantNewDictEntry                  uintptr // g_variant_new_dict_entry
	GVariantNewDouble                     uintptr // g_variant_new_double
	GVariantNewFixedArray                 uintptr // g_variant_new_fixed_array
	GVariantNewHandle                     uintptr // g_variant_new_handle
	GVariantNewInt32                      uintptr // g_variant_new_int32
	GVariantNewInt64                      uintptr // g_variant_new_int64
	GVariantNewObjectPath                 uintptr // g_variant_new_object_path
	GVariantNewParsed                     uintptr // g_variant_new_parsed
	GVariantNewString                     uintptr // g_variant_new_string
	GVariantNewTuple                      uintptr // g_variant_new_tuple
	GVariantNewUint16                     uintptr // g_variant_new_uint16
	GVariantNewUint32                     uintptr // g_variant_new_uint32
	GVariantNewVariant                    uintptr // g_variant_new_variant
	GVariantParse                         uintptr // g_variant_parse
	GVariantTakeRef                       uintptr // g_variant_take_ref
	GVariantTypeFree                      uintptr // g_variant_type_free
	GVariantTypeNew                       uintptr // g_variant_type_new
	GVariantUnref                         uintptr // g_variant_unref
}

// glibCalls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type glibCalls interface {
	//c0:fn Sym.GActionActivate
	GActionActivate(action uintptr, parameter uintptr)
	//c0:fn Sym.GActionGetEnabled
	GActionGetEnabled(action uintptr) int32
	//c0:fn Sym.GActionGetName
	GActionGetName(action uintptr) uintptr
	//c0:fn Sym.GActionGetParameterType
	GActionGetParameterType(action uintptr) uintptr
	//c0:fn Sym.GActionGetState
	GActionGetState(action uintptr) uintptr
	//c0:fn Sym.GActionGroupActivateAction
	GActionGroupActivateAction(group uintptr, name *byte, parameter uintptr)
	//c0:fn Sym.GActionMapAddAction
	GActionMapAddAction(a0 uintptr, a1 uintptr)
	//c0:fn Sym.GActionMapRemoveAction
	GActionMapRemoveAction(a0 uintptr, a1 *byte)
	//c0:fn Sym.GAppInfoGetCommandline
	GAppInfoGetCommandline(app uintptr) uintptr
	//c0:fn Sym.GAppInfoGetDisplayName
	GAppInfoGetDisplayName(a0 uintptr) uintptr
	//c0:fn Sym.GArrayUnref
	GArrayUnref(a0 unsafe.Pointer)
	//c0:fn Sym.GBookmarkFileFree
	GBookmarkFileFree(bookmark uintptr)
	//c0:fn Sym.GBookmarkFileGetApplications
	GBookmarkFileGetApplications(bookmark uintptr, uri *byte, n *uintptr, err *uintptr) uintptr
	//c0:fn Sym.GBookmarkFileGetUris
	GBookmarkFileGetUris(bookmark uintptr, n *uintptr) uintptr
	//c0:fn Sym.GBookmarkFileHasApplication
	GBookmarkFileHasApplication(bookmark uintptr, uri *byte, app *byte, err *uintptr) int32
	//c0:fn Sym.GBookmarkFileLoadFromFile
	GBookmarkFileLoadFromFile(bookmark uintptr, filename *byte, err *uintptr) int32
	//c0:fn Sym.GBookmarkFileNew
	GBookmarkFileNew() uintptr
	//c0:fn Sym.GBookmarkFileRemoveApplication
	GBookmarkFileRemoveApplication(bookmark uintptr, uri *byte, app *byte, err *uintptr) int32
	//c0:fn Sym.GBookmarkFileRemoveItem
	GBookmarkFileRemoveItem(bookmark uintptr, uri *byte, err *uintptr) int32
	//c0:fn Sym.GBookmarkFileToData
	GBookmarkFileToData(bookmark uintptr, length *uintptr, err *uintptr) uintptr
	//c0:fn Sym.GBusGetSync
	GBusGetSync(busType int32, cancellable uintptr, err *uintptr) uintptr
	//c0:fn Sym.GBusOwnNameOnConnection
	GBusOwnNameOnConnection(conn uintptr, name *byte, flags uint32, acquired uintptr, lost uintptr, data uintptr, destroy uintptr) uint32
	//c0:fn Sym.GBusUnownName
	GBusUnownName(owner uint32)
	//c0:fn Sym.GBusUnwatchName
	GBusUnwatchName(watcher uint32)
	//c0:fn Sym.GBusWatchName
	GBusWatchName(busType int32, name *byte, flags uint32, appeared uintptr, vanished uintptr, data uintptr, destroy uintptr) uint32
	//c0:fn Sym.GBytesIconGetType
	GBytesIconGetType() uintptr
	//c0:fn Sym.GBytesIconNew
	GBytesIconNew(a0 uintptr) uintptr
	//c0:fn Sym.GBytesNewTake
	GBytesNewTake(data uintptr, size uintptr) uintptr
	//c0:fn Sym.GBytesNewWithFreeFunc
	GBytesNewWithFreeFunc(data uintptr, size uintptr, free uintptr, user uintptr) uintptr
	//c0:fn Sym.GBytesRef
	GBytesRef(bytes uintptr) uintptr
	//c0:fn Sym.GBytesUnref
	GBytesUnref(bytes uintptr)
	//c0:fn Sym.GCancellableCancel
	GCancellableCancel(c uintptr)
	//c0:fn Sym.GCancellableNew
	GCancellableNew() uintptr
	//c0:fn Sym.GContentTypeGetMimeType
	GContentTypeGetMimeType(contentType uintptr) uintptr
	//c0:fn Sym.GContentTypeGuess
	GContentTypeGuess(filename *byte, data uintptr, size uintptr, uncertain *int32) uintptr
	//c0:fn Sym.GDateTimeNewFromUnixUtc
	GDateTimeNewFromUnixUtc(unix int64) uintptr
	//c0:fn Sym.GDateTimeToUnix
	GDateTimeToUnix(dateTime uintptr) int64
	//c0:fn Sym.GDateTimeUnref
	GDateTimeUnref(dateTime uintptr)
	//c0:fn Sym.GDbusAddressGetForBusSync
	GDbusAddressGetForBusSync(busType int32, cancellable uintptr, err *uintptr) uintptr
	//c0:fn Sym.GDbusConnectionCall
	GDbusConnectionCall(bus uintptr, name *byte, path *byte, iface *byte, method *byte, params uintptr, replyType uintptr, flags uint32, timeout int32, cancellable uintptr, callback uintptr, data uintptr)
	//c0:fn Sym.GDbusConnectionCallFinish
	GDbusConnectionCallFinish(bus uintptr, result uintptr, err *uintptr) uintptr
	//c0:fn Sym.GDbusConnectionCallSync
	GDbusConnectionCallSync(conn uintptr, name *byte, path *byte, iface *byte, method *byte, params uintptr, replyType uintptr, flags uint32, timeout int32, cancellable uintptr, err *uintptr) uintptr
	//c0:fn Sym.GDbusConnectionCallWithUnixFdListSync
	GDbusConnectionCallWithUnixFdListSync(conn uintptr, busName *byte, objectPath *byte, iface *byte, method *byte, params uintptr, replyType uintptr, flags uint32, timeout int32, inFDList uintptr, outFDList *uintptr, cancellable uintptr, err *uintptr) uintptr
	//c0:fn Sym.GDbusConnectionCloseSync
	GDbusConnectionCloseSync(conn uintptr, cancellable uintptr, err *uintptr) int32
	//c0:fn Sym.GDbusConnectionEmitSignal
	GDbusConnectionEmitSignal(conn uintptr, destination *byte, path *byte, iface *byte, signal *byte, params uintptr, err *uintptr) int32
	//c0:fn Sym.GDbusConnectionGetUniqueName
	GDbusConnectionGetUniqueName(conn uintptr) uintptr
	//c0:fn Sym.GDbusConnectionNewForAddressSync
	GDbusConnectionNewForAddressSync(address *byte, flags uint32, observer uintptr, cancellable uintptr, err *uintptr) uintptr
	//c0:fn Sym.GDbusConnectionRegisterObject
	GDbusConnectionRegisterObject(conn uintptr, path *byte, info uintptr, vtable unsafe.Pointer, data uintptr, destroy uintptr, err *uintptr) uint32
	//c0:fn Sym.GDbusConnectionSignalSubscribe
	GDbusConnectionSignalSubscribe(conn uintptr, sender *byte, iface *byte, member *byte, path *byte, arg0 *byte, flags uint32, callback uintptr, data uintptr, destroy uintptr) uint32
	//c0:fn Sym.GDbusConnectionSignalUnsubscribe
	GDbusConnectionSignalUnsubscribe(conn uintptr, subscription uint32)
	//c0:fn Sym.GDbusConnectionUnregisterObject
	GDbusConnectionUnregisterObject(conn uintptr, registration uint32) int32
	//c0:fn Sym.GDbusMethodInvocationReturnDbusError
	GDbusMethodInvocationReturnDbusError(invocation uintptr, name *byte, message *byte)
	//c0:fn Sym.GDbusMethodInvocationReturnValue
	GDbusMethodInvocationReturnValue(invocation uintptr, value uintptr)
	//c0:fn Sym.GDbusNodeInfoLookupInterface
	GDbusNodeInfoLookupInterface(info uintptr, name *byte) uintptr
	//c0:fn Sym.GDbusNodeInfoNewForXml
	GDbusNodeInfoNewForXml(xml *byte, err *uintptr) uintptr
	//c0:fn Sym.GDbusProxyGetCachedProperty
	GDbusProxyGetCachedProperty(proxy uintptr, name *byte) uintptr
	//c0:fn Sym.GDbusProxyGetNameOwner
	GDbusProxyGetNameOwner(proxy uintptr) uintptr
	//c0:fn Sym.GDbusProxyNewForBus
	GDbusProxyNewForBus(bus int32, flags uint32, info uintptr, name *byte, path *byte, iface *byte, cancel uintptr, callback uintptr, data uintptr)
	//c0:fn Sym.GDbusProxyNewForBusFinish
	GDbusProxyNewForBusFinish(result uintptr, err *uintptr) uintptr
	//c0:fn Sym.GDesktopAppInfoNew
	GDesktopAppInfoNew(a0 *byte) uintptr
	//c0:fn Sym.GDgettext
	GDgettext(domain *byte, message *byte) *byte
	//c0:fn Sym.GEnumGetValueByNick
	GEnumGetValueByNick(a0 uintptr, a1 *byte) unsafe.Pointer
	//c0:fn Sym.GErrorCopy
	GErrorCopy(a0 uintptr) uintptr
	//c0:fn Sym.GErrorFree
	GErrorFree(err uintptr)
	//c0:fn Sym.GErrorNewLiteral
	GErrorNewLiteral(a0 uint32, a1 int32, a2 *byte) uintptr
	//c0:fn Sym.GFileGetPath
	GFileGetPath(a0 uintptr) uintptr
	//c0:fn Sym.GFileGetType
	GFileGetType() uintptr
	//c0:fn Sym.GFileGetUri
	GFileGetUri(a0 uintptr) uintptr
	//c0:fn Sym.GFileNewForPath
	GFileNewForPath(path *byte) uintptr
	//c0:fn Sym.GFileNewForUri
	GFileNewForUri(a0 *byte) uintptr
	//c0:fn Sym.GFileTrash
	GFileTrash(file uintptr, cancellable uintptr, err uintptr) int32
	//c0:fn Sym.GFilenameToUri
	GFilenameToUri(a0 *byte, a1 uintptr, a2 uintptr) uintptr
	//c0:fn Sym.GHashTableLookup
	GHashTableLookup(a0 uintptr, a1 *byte) uintptr
	//c0:fn Sym.GHashTableUnref
	GHashTableUnref(a0 uintptr)
	//c0:fn Sym.GHostnameIsIpAddress
	GHostnameIsIpAddress(hostname *byte) int32
	//c0:fn Sym.GInitiallyUnownedGetType
	GInitiallyUnownedGetType() uintptr
	//c0:fn Sym.GInputStreamClose
	GInputStreamClose(stream uintptr, cancellable uintptr, gerr *uintptr) int32
	//c0:fn Sym.GInputStreamCloseAsync
	GInputStreamCloseAsync(a0 uintptr, a1 int32, a2 uintptr, a3 uintptr, a4 uintptr)
	//c0:fn Sym.GInputStreamRead
	GInputStreamRead(stream uintptr, buf unsafe.Pointer, count uintptr, cancellable uintptr, gerr *uintptr) int
	//c0:fn Sym.GInputStreamReadBytesAsync
	GInputStreamReadBytesAsync(a0 uintptr, a1 uintptr, a2 int32, a3 uintptr, a4 uintptr, a5 uintptr)
	//c0:fn Sym.GInputStreamReadBytesFinish
	GInputStreamReadBytesFinish(a0 uintptr, a1 uintptr, a2 uintptr) uintptr
	//c0:fn Sym.GIoErrorQuark
	GIoErrorQuark() uint32
	//c0:fn Sym.GKeyFileFree
	GKeyFileFree(kf uintptr)
	//c0:fn Sym.GKeyFileGetString
	GKeyFileGetString(kf uintptr, group *byte, key *byte, gerr *uintptr) uintptr
	//c0:fn Sym.GKeyFileLoadFromData
	GKeyFileLoadFromData(kf uintptr, data *byte, length uintptr, flags int32, gerr *uintptr) int32
	//c0:fn Sym.GKeyFileNew
	GKeyFileNew() uintptr
	//c0:fn Sym.GListModelGetItem
	GListModelGetItem(model uintptr, i uint32) uintptr
	//c0:fn Sym.GListModelGetNItems
	GListModelGetNItems(model uintptr) uint32
	//c0:fn Sym.GMainContextFindSourceByUserData
	GMainContextFindSourceByUserData(a0 uintptr, a1 uintptr) uintptr
	//c0:fn Sym.GMainContextIteration
	GMainContextIteration(ctx uintptr, mayBlock int32) int32
	//c0:fn Sym.GMainContextNew
	GMainContextNew() uintptr
	//c0:fn Sym.GMainContextPopThreadDefault
	GMainContextPopThreadDefault(ctx uintptr)
	//c0:fn Sym.GMainContextPushThreadDefault
	GMainContextPushThreadDefault(ctx uintptr)
	//c0:fn Sym.GMainContextUnref
	GMainContextUnref(ctx uintptr)
	//c0:fn Sym.GMemoryInputStreamNewFromBytes
	GMemoryInputStreamNewFromBytes(a0 uintptr) uintptr
	//c0:fn Sym.GMenuAppend
	GMenuAppend(a0 uintptr, a1 *byte, a2 *byte)
	//c0:fn Sym.GMenuAppendItem
	GMenuAppendItem(a0 uintptr, a1 uintptr)
	//c0:fn Sym.GMenuAppendSection
	GMenuAppendSection(a0 uintptr, a1 *byte, a2 uintptr)
	//c0:fn Sym.GMenuAppendSubmenu
	GMenuAppendSubmenu(a0 uintptr, a1 *byte, a2 uintptr)
	//c0:fn Sym.GMenuInsertItem
	GMenuInsertItem(a0 uintptr, a1 int32, a2 uintptr)
	//c0:fn Sym.GMenuInsertSection
	GMenuInsertSection(a0 uintptr, a1 int32, a2 *byte, a3 uintptr)
	//c0:fn Sym.GMenuInsertSubmenu
	GMenuInsertSubmenu(a0 uintptr, a1 int32, a2 *byte, a3 uintptr)
	//c0:fn Sym.GMenuItemNew
	GMenuItemNew(a0 *byte, a1 *byte) uintptr
	//c0:fn Sym.GMenuItemNewSubmenu
	GMenuItemNewSubmenu(a0 *byte, a1 uintptr) uintptr
	//c0:fn Sym.GMenuItemSetAttributeValue
	GMenuItemSetAttributeValue(a0 uintptr, a1 *byte, a2 uintptr)
	//c0:fn Sym.GMenuItemSetIcon
	GMenuItemSetIcon(a0 uintptr, a1 uintptr)
	//c0:fn Sym.GMenuModelGetItemAttributeValue
	GMenuModelGetItemAttributeValue(model uintptr, itemIndex int32, attr *byte, expectedType uintptr) uintptr
	//c0:fn Sym.GMenuModelGetItemLink
	GMenuModelGetItemLink(model uintptr, itemIndex int32, link *byte) uintptr
	//c0:fn Sym.GMenuNew
	GMenuNew() uintptr
	//c0:fn Sym.GMenuRemove
	GMenuRemove(a0 uintptr, a1 int32)
	//c0:fn Sym.GNetworkMonitorGetDefault
	GNetworkMonitorGetDefault() uintptr
	//c0:fn Sym.GNetworkMonitorGetNetworkAvailable
	GNetworkMonitorGetNetworkAvailable(a0 uintptr) int32
	//c0:fn Sym.GNetworkMonitorGetNetworkMetered
	GNetworkMonitorGetNetworkMetered(a0 uintptr) int32
	//c0:fn Sym.GObjectClassFindProperty
	GObjectClassFindProperty(a0 uintptr, a1 *byte) uintptr
	//c0:fn Sym.GObjectGet
	GObjectGet(a0 uintptr, a1 *byte, a2 unsafe.Pointer, a3 uintptr)
	//c0:fn Sym.GObjectNew
	GObjectNew(a0 uintptr, a1 *byte, a2 uintptr, a3 uintptr) uintptr
	//c0:fn Sym.GObjectNotify
	GObjectNotify(a0 uintptr, a1 *byte)
	//c0:fn Sym.GObjectRunDispose
	GObjectRunDispose(a0 uintptr)
	//c0:fn Sym.GObjectSet
	GObjectSetInt(object uintptr, name *byte, value int32, end uintptr)
	//c0:fn Sym.GObjectSet
	GObjectSetPointer(a0 uintptr, a1 *byte, a2 uintptr, a3 uintptr)
	//c0:fn Sym.GObjectSet
	GObjectSetString(object uintptr, name *byte, value *byte, end uintptr)
	//c0:fn Sym.GObjectSetData
	GObjectSetData(a0 uintptr, a1 *byte, a2 uintptr)
	//c0:fn Sym.GObjectSetProperty
	GObjectSetProperty(a0 uintptr, a1 *byte, a2 unsafe.Pointer)
	//c0:fn Sym.GObjectUnref
	GObjectUnref(object uintptr)
	//c0:fn Sym.GObjectWeakRef
	GObjectWeakRef(a0 uintptr, a1 uintptr, a2 uintptr)
	//c0:fn Sym.GPtrArrayForeach
	GPtrArrayForeach(array uintptr, fn uintptr, data uintptr)
	//c0:fn Sym.GPtrArraySetSize
	GPtrArraySetSize(array uintptr, n int32)
	//c0:fn Sym.GPtrArraySizedNew
	GPtrArraySizedNew(n uint32) uintptr
	//c0:fn Sym.GPtrArrayUnref
	GPtrArrayUnref(array uintptr)
	//c0:fn Sym.GQuarkToString
	GQuarkToString(a0 uint32) uintptr
	//c0:fn Sym.GSetPrgname
	GSetPrgname(a0 *byte)
	//c0:fn Sym.GSettingsGetBoolean
	GSettingsGetBoolean(a0 uintptr, a1 *byte) int32
	//c0:fn Sym.GSettingsGetString
	GSettingsGetString(a0 uintptr, a1 *byte) uintptr
	//c0:fn Sym.GSettingsNew
	GSettingsNew(a0 *byte) uintptr
	//c0:fn Sym.GSettingsSchemaHasKey
	GSettingsSchemaHasKey(a0 uintptr, a1 *byte) int32
	//c0:fn Sym.GSettingsSchemaSourceGetDefault
	GSettingsSchemaSourceGetDefault() uintptr
	//c0:fn Sym.GSettingsSchemaSourceLookup
	GSettingsSchemaSourceLookup(a0 uintptr, a1 *byte, a2 int32) uintptr
	//c0:fn Sym.GSettingsSchemaUnref
	GSettingsSchemaUnref(a0 uintptr)
	//c0:fn Sym.GShellParseArgv
	GShellParseArgv(command uintptr, argc *int32, argv *uintptr, gerr *uintptr) int32
	//c0:fn Sym.GSignalConnectData
	GSignalConnectData(a0 uintptr, a1 *byte, a2 uintptr, a3 uintptr, a4 uintptr, a5 uint32) uint64
	//c0:fn Sym.GSignalConnectObject
	GSignalConnectObject(a0 uintptr, a1 *byte, a2 uintptr, a3 uintptr, a4 uint32) uint64
	//c0:fn Sym.GSignalEmitByName
	GSignalEmitByName(a0 uintptr, a1 *byte)
	//c0:fn Sym.GSignalEmitByName
	GSignalEmitByNameInt(a0 uintptr, a1 *byte, a2 int32)
	//c0:fn Sym.GSignalEmitByName
	GSignalEmitByNameInts(a0 uintptr, a1 *byte, a2 int32, a3 int32, a4 int32)
	//c0:fn Sym.GSignalEmitByName
	GSignalEmitByNameString(a0 uintptr, a1 *byte, a2 *byte)
	//c0:fn Sym.GSignalHandlerDisconnect
	GSignalHandlerDisconnect(a0 uintptr, a1 uint64)
	//c0:fn Sym.GSignalHandlerFind
	GSignalHandlerFind(a0 uintptr, a1 uint32, a2 uint32, a3 uint32, a4 uintptr, a5 uintptr, a6 uintptr) uint64
	//c0:fn Sym.GSignalHandlerIsConnected
	GSignalHandlerIsConnected(a0 uintptr, a1 uint64) int32
	//c0:fn Sym.GSignalStopEmissionByName
	GSignalStopEmissionByName(a0 uintptr, a1 *byte)
	//c0:fn Sym.GSimpleActionGroupNew
	GSimpleActionGroupNew() uintptr
	//c0:fn Sym.GSimpleActionNew
	GSimpleActionNew(a0 *byte, a1 uintptr) uintptr
	//c0:fn Sym.GSimpleActionNewStateful
	GSimpleActionNewStateful(name *byte, parameterType *byte, state uintptr) uintptr
	//c0:fn Sym.GSimpleActionSetEnabled
	GSimpleActionSetEnabled(a0 uintptr, a1 int32)
	//c0:fn Sym.GSimpleActionSetState
	GSimpleActionSetState(a0 uintptr, a1 uintptr)
	//c0:fn Sym.GSourceDestroy
	GSourceDestroy(a0 uintptr)
	//c0:fn Sym.GSourceRemove
	GSourceRemove(a0 uint32)
	//c0:fn Sym.GTryMalloc
	GTryMalloc(size uintptr) uintptr
	//c0:fn Sym.GTypeAddInterfaceStatic
	GTypeAddInterfaceStatic(a0 uintptr, a1 uintptr, a2 unsafe.Pointer)
	//c0:fn Sym.GTypeCheckValueHolds
	GTypeCheckValueHolds(a0 uintptr, a1 uintptr) int32
	//c0:fn Sym.GTypeClassRef
	GTypeClassRef(a0 uintptr) uintptr
	//c0:fn Sym.GTypeNameFromInstance
	GTypeNameFromInstance(instance uintptr) uintptr
	//c0:fn Sym.GTypeRegisterStaticSimple
	GTypeRegisterStaticSimple(a0 uintptr, a1 *byte, a2 uint32, a3 uintptr, a4 uint32, a5 uintptr, a6 uint32) uintptr
	//c0:fn Sym.GUnixFdListAppend
	GUnixFdListAppend(list uintptr, fd int32, err *uintptr) int32
	//c0:fn Sym.GUnixFdListGet
	GUnixFdListGet(list uintptr, index int32, err *uintptr) int32
	//c0:fn Sym.GUnixFdListNew
	GUnixFdListNew() uintptr
	//c0:fn Sym.GValueSetObject
	GValueSetObject(a0 unsafe.Pointer, a1 uintptr)
	//c0:fn Sym.GValueTakeBoxed
	GValueTakeBoxed(a0 unsafe.Pointer, a1 uintptr)
	//c0:fn Sym.GValueTakeObject
	GValueTakeObject(a0 unsafe.Pointer, a1 uintptr)
	//c0:fn Sym.GValueUnset
	GValueUnset(a0 unsafe.Pointer)
	//c0:fn Sym.GVariantGetBoolean
	GVariantGetBoolean(v uintptr) int32
	//c0:fn Sym.GVariantGetChildValue
	GVariantGetChildValue(v uintptr, i uintptr) uintptr
	//c0:fn Sym.GVariantGetDouble
	GVariantGetDouble(v uintptr) float64
	//c0:fn Sym.GVariantGetFixedArray
	GVariantGetFixedArray(v uintptr, n *uintptr, elementSize uintptr) uintptr
	//c0:fn Sym.GVariantGetHandle
	GVariantGetHandle(v uintptr) int32
	//c0:fn Sym.GVariantGetInt32
	GVariantGetInt32(v uintptr) int32
	//c0:fn Sym.GVariantGetString
	GVariantGetString(v uintptr, length uintptr) uintptr
	//c0:fn Sym.GVariantGetTypeString
	GVariantGetTypeString(v uintptr) uintptr
	//c0:fn Sym.GVariantGetUint16
	GVariantGetUint16(a0 uintptr) uint16
	//c0:fn Sym.GVariantGetUint32
	GVariantGetUint32(v uintptr) uint32
	//c0:fn Sym.GVariantGetUint64
	GVariantGetUint64(v uintptr) uint64
	//c0:fn Sym.GVariantGetVariant
	GVariantGetVariant(v uintptr) uintptr
	//c0:fn Sym.GVariantLookupValue
	GVariantLookupValue(value uintptr, key *byte, expectedType uintptr) uintptr
	//c0:fn Sym.GVariantNChildren
	GVariantNChildren(v uintptr) uintptr
	//c0:fn Sym.GVariantNewArray
	GVariantNewArray(childType uintptr, children *uintptr, n uintptr) uintptr
	//c0:fn Sym.GVariantNewBoolean
	GVariantNewBoolean(a0 int32) uintptr
	//c0:fn Sym.GVariantNewDictEntry
	GVariantNewDictEntry(key uintptr, value uintptr) uintptr
	//c0:fn Sym.GVariantNewDouble
	GVariantNewDouble(v float64) uintptr
	//c0:fn Sym.GVariantNewFixedArray
	GVariantNewFixedArray(elementType uintptr, data unsafe.Pointer, n uintptr, elementSize uintptr) uintptr
	//c0:fn Sym.GVariantNewHandle
	GVariantNewHandle(v int32) uintptr
	//c0:fn Sym.GVariantNewInt32
	GVariantNewInt32(v int32) uintptr
	//c0:fn Sym.GVariantNewInt64
	GVariantNewInt64(v int64) uintptr
	//c0:fn Sym.GVariantNewObjectPath
	GVariantNewObjectPath(path *byte) uintptr
	//c0:fn Sym.GVariantNewParsed
	GVariantNewParsed(format *byte) uintptr
	//c0:fn Sym.GVariantNewString
	GVariantNewString(a0 *byte) uintptr
	//c0:fn Sym.GVariantNewTuple
	GVariantNewTuple(children *uintptr, n uintptr) uintptr
	//c0:fn Sym.GVariantNewUint16
	GVariantNewUint16(a0 uint16) uintptr
	//c0:fn Sym.GVariantNewUint32
	GVariantNewUint32(v uint32) uintptr
	//c0:fn Sym.GVariantNewVariant
	GVariantNewVariant(v uintptr) uintptr
	//c0:fn Sym.GVariantParse
	GVariantParse(typ uintptr, text *byte, limit *byte, end *byte, err *uintptr) uintptr
	//c0:fn Sym.GVariantTakeRef
	GVariantTakeRef(value uintptr) uintptr
	//c0:fn Sym.GVariantTypeFree
	GVariantTypeFree(t uintptr)
	//c0:fn Sym.GVariantTypeNew
	GVariantTypeNew(t *byte) uintptr
	//c0:fn Sym.GVariantUnref
	GVariantUnref(v uintptr)
}

// glibLeaves are leaves: These allocate, copy, read type data and GValues, or add sources without dispatching them; none frees an object.
//
//c0:c noreenter
type glibLeaves interface {
	//c0:fn Sym.GBytesGetData
	GBytesGetData(bytes uintptr, size *uintptr) uintptr
	//c0:fn Sym.GBytesNew
	GBytesNew(data unsafe.Pointer, size uintptr) uintptr
	//c0:fn Sym.GFree
	GFree(mem uintptr)
	//c0:fn Sym.GGetMonotonicTime
	GGetMonotonicTime() int64
	//c0:fn Sym.GGetenv
	GGetenv(a0 *byte) uintptr
	//c0:fn Sym.GIdleAdd
	GIdleAdd(a0 uintptr, a1 uintptr) uint32
	//c0:fn Sym.GIdleAddFull
	GIdleAddFull(a0 int32, a1 uintptr, a2 uintptr, a3 uintptr) uint32
	//c0:fn Sym.GListAppend
	GListAppend(a0 uintptr, a1 uintptr) uintptr
	//c0:fn Sym.GListFree
	GListFree(a0 uintptr)
	//c0:fn Sym.GMainContextWakeup
	GMainContextWakeup(ctx uintptr)
	//c0:fn Sym.GMalloc
	GMalloc(size uintptr) uintptr
	//c0:fn Sym.GMalloc0
	GMalloc0(a0 uintptr) uintptr
	//c0:fn Sym.GObjectGetData
	GObjectGetData(a0 uintptr, a1 *byte) uintptr
	//c0:fn Sym.GObjectRef
	GObjectRef(a0 uintptr) uintptr
	//c0:fn Sym.GObjectRefSink
	GObjectRefSink(a0 uintptr) uintptr
	//c0:fn Sym.GSetenv
	GSetenv(a0 *byte, a1 *byte, a2 int32) int32
	//c0:fn Sym.GSlistFree
	GSlistFree(a0 uintptr)
	//c0:fn Sym.GStrdup
	GStrdup(a0 *byte) uintptr
	//c0:fn Sym.GStrfreev
	GStrfreev(strv uintptr)
	//c0:fn Sym.GTimeoutAdd
	GTimeoutAdd(a0 uint32, a1 uintptr, a2 uintptr) uint32
	//c0:fn Sym.GTypeCheckInstanceIsA
	GTypeCheckInstanceIsA(instance uintptr, gtype uintptr) int32
	//c0:fn Sym.GTypeClassPeekParent
	GTypeClassPeekParent(a0 uintptr) uintptr
	//c0:fn Sym.GTypeInterfacePeek
	GTypeInterfacePeek(a0 uintptr, a1 uintptr) uintptr
	//c0:fn Sym.GTypeQuery
	GTypeQuery(a0 uintptr, a1 unsafe.Pointer)
	//c0:fn Sym.GUnsetenv
	GUnsetenv(a0 *byte)
	//c0:fn Sym.GUtf8Strlen
	GUtf8Strlen(a0 uintptr, a1 int) int
	//c0:fn Sym.GValueGetBoxed
	GValueGetBoxed(a0 uintptr) uintptr
	//c0:fn Sym.GValueGetObject
	GValueGetObject(a0 uintptr) uintptr
	//c0:fn Sym.GValueGetObject
	GValueGetObjectAt(a0 unsafe.Pointer) uintptr
	//c0:fn Sym.GValueInit
	GValueInit(a0 unsafe.Pointer, a1 uintptr)
	//c0:fn Sym.GValueSetBoolean
	GValueSetBoolean(a0 unsafe.Pointer, a1 int32)
	//c0:fn Sym.GValueSetDouble
	GValueSetDouble(a0 unsafe.Pointer, a1 float64)
	//c0:fn Sym.GValueSetInt
	GValueSetInt(a0 unsafe.Pointer, a1 int32)
	//c0:fn Sym.GValueSetString
	GValueSetString(a0 unsafe.Pointer, a1 *byte)
}
