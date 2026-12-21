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
	GActionGroupActivateAction(actionGroup uintptr, actionName *byte, parameter uintptr)
	//c0:fn Sym.GActionMapAddAction
	GActionMapAddAction(actionMap uintptr, action uintptr)
	//c0:fn Sym.GActionMapRemoveAction
	GActionMapRemoveAction(actionMap uintptr, actionName *byte)
	//c0:fn Sym.GAppInfoGetCommandline
	GAppInfoGetCommandline(appinfo uintptr) uintptr
	//c0:fn Sym.GAppInfoGetDisplayName
	GAppInfoGetDisplayName(appinfo uintptr) uintptr
	//c0:fn Sym.GArrayUnref
	GArrayUnref(array unsafe.Pointer)
	//c0:fn Sym.GBookmarkFileFree
	GBookmarkFileFree(bookmark uintptr)
	//c0:fn Sym.GBookmarkFileGetApplications
	GBookmarkFileGetApplications(bookmark uintptr, uri *byte, length *uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.GBookmarkFileGetUris
	GBookmarkFileGetUris(bookmark uintptr, length *uintptr) uintptr
	//c0:fn Sym.GBookmarkFileHasApplication
	GBookmarkFileHasApplication(bookmark uintptr, uri *byte, name *byte, errorArg *uintptr) int32
	//c0:fn Sym.GBookmarkFileLoadFromFile
	GBookmarkFileLoadFromFile(bookmark uintptr, filename *byte, errorArg *uintptr) int32
	//c0:fn Sym.GBookmarkFileNew
	GBookmarkFileNew() uintptr
	//c0:fn Sym.GBookmarkFileRemoveApplication
	GBookmarkFileRemoveApplication(bookmark uintptr, uri *byte, name *byte, errorArg *uintptr) int32
	//c0:fn Sym.GBookmarkFileRemoveItem
	GBookmarkFileRemoveItem(bookmark uintptr, uri *byte, errorArg *uintptr) int32
	//c0:fn Sym.GBookmarkFileToData
	GBookmarkFileToData(bookmark uintptr, length *uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.GBusGetSync
	GBusGetSync(busType int32, cancellable uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.GBusOwnNameOnConnection
	GBusOwnNameOnConnection(connection uintptr, name *byte, flags uint32, nameAcquiredHandler uintptr, nameLostHandler uintptr, userData uintptr, userDataFreeFunc uintptr) uint32
	//c0:fn Sym.GBusUnownName
	GBusUnownName(ownerId uint32)
	//c0:fn Sym.GBusUnwatchName
	GBusUnwatchName(watcherId uint32)
	//c0:fn Sym.GBusWatchName
	GBusWatchName(busType int32, name *byte, flags uint32, nameAppearedHandler uintptr, nameVanishedHandler uintptr, userData uintptr, userDataFreeFunc uintptr) uint32
	//c0:fn Sym.GBytesIconGetType
	GBytesIconGetType() uintptr
	//c0:fn Sym.GBytesIconNew
	GBytesIconNew(bytes uintptr) uintptr
	//c0:fn Sym.GBytesNewTake
	GBytesNewTake(data uintptr, size uintptr) uintptr
	//c0:fn Sym.GBytesNewWithFreeFunc
	GBytesNewWithFreeFunc(data uintptr, size uintptr, freeFunc uintptr, userData uintptr) uintptr
	//c0:fn Sym.GBytesRef
	GBytesRef(bytes uintptr) uintptr
	//c0:fn Sym.GBytesUnref
	GBytesUnref(bytes uintptr)
	//c0:fn Sym.GCancellableCancel
	GCancellableCancel(cancellable uintptr)
	//c0:fn Sym.GCancellableNew
	GCancellableNew() uintptr
	//c0:fn Sym.GContentTypeGetMimeType
	GContentTypeGetMimeType(typ uintptr) uintptr
	//c0:fn Sym.GContentTypeGuess
	GContentTypeGuess(filename *byte, data uintptr, dataSize uintptr, resultUncertain *int32) uintptr
	//c0:fn Sym.GDateTimeNewFromUnixUtc
	GDateTimeNewFromUnixUtc(t int64) uintptr
	//c0:fn Sym.GDateTimeToUnix
	GDateTimeToUnix(datetime uintptr) int64
	//c0:fn Sym.GDateTimeUnref
	GDateTimeUnref(datetime uintptr)
	//c0:fn Sym.GDbusAddressGetForBusSync
	GDbusAddressGetForBusSync(busType int32, cancellable uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.GDbusConnectionCall
	GDbusConnectionCall(connection uintptr, busName *byte, objectPath *byte, interfaceName *byte, methodName *byte, parameters uintptr, replyType uintptr, flags uint32, timeoutMsec int32, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GDbusConnectionCallFinish
	GDbusConnectionCallFinish(connection uintptr, res uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.GDbusConnectionCallSync
	GDbusConnectionCallSync(connection uintptr, busName *byte, objectPath *byte, interfaceName *byte, methodName *byte, parameters uintptr, replyType uintptr, flags uint32, timeoutMsec int32, cancellable uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.GDbusConnectionCallWithUnixFdListSync
	GDbusConnectionCallWithUnixFdListSync(connection uintptr, busName *byte, objectPath *byte, interfaceName *byte, methodName *byte, parameters uintptr, replyType uintptr, flags uint32, timeoutMsec int32, fdList uintptr, outFdList *uintptr, cancellable uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.GDbusConnectionCloseSync
	GDbusConnectionCloseSync(connection uintptr, cancellable uintptr, errorArg *uintptr) int32
	//c0:fn Sym.GDbusConnectionEmitSignal
	GDbusConnectionEmitSignal(connection uintptr, destinationBusName *byte, objectPath *byte, interfaceName *byte, signalName *byte, parameters uintptr, errorArg *uintptr) int32
	//c0:fn Sym.GDbusConnectionGetUniqueName
	GDbusConnectionGetUniqueName(connection uintptr) uintptr
	//c0:fn Sym.GDbusConnectionNewForAddressSync
	GDbusConnectionNewForAddressSync(address *byte, flags uint32, observer uintptr, cancellable uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.GDbusConnectionRegisterObject
	GDbusConnectionRegisterObject(connection uintptr, objectPath *byte, interfaceInfo uintptr, vtable unsafe.Pointer, userData uintptr, userDataFreeFunc uintptr, errorArg *uintptr) uint32
	//c0:fn Sym.GDbusConnectionSignalSubscribe
	GDbusConnectionSignalSubscribe(connection uintptr, sender *byte, interfaceName *byte, member *byte, objectPath *byte, arg0 *byte, flags uint32, callback uintptr, userData uintptr, userDataFreeFunc uintptr) uint32
	//c0:fn Sym.GDbusConnectionSignalUnsubscribe
	GDbusConnectionSignalUnsubscribe(connection uintptr, subscriptionId uint32)
	//c0:fn Sym.GDbusConnectionUnregisterObject
	GDbusConnectionUnregisterObject(connection uintptr, registrationId uint32) int32
	//c0:fn Sym.GDbusMethodInvocationReturnDbusError
	GDbusMethodInvocationReturnDbusError(invocation uintptr, errorName *byte, errorMessage *byte)
	//c0:fn Sym.GDbusMethodInvocationReturnValue
	GDbusMethodInvocationReturnValue(invocation uintptr, parameters uintptr)
	//c0:fn Sym.GDbusNodeInfoLookupInterface
	GDbusNodeInfoLookupInterface(info uintptr, name *byte) uintptr
	//c0:fn Sym.GDbusNodeInfoNewForXml
	GDbusNodeInfoNewForXml(xmlData *byte, errorArg *uintptr) uintptr
	//c0:fn Sym.GDbusProxyGetCachedProperty
	GDbusProxyGetCachedProperty(proxy uintptr, propertyName *byte) uintptr
	//c0:fn Sym.GDbusProxyGetNameOwner
	GDbusProxyGetNameOwner(proxy uintptr) uintptr
	//c0:fn Sym.GDbusProxyNewForBus
	GDbusProxyNewForBus(busType int32, flags uint32, info uintptr, name *byte, objectPath *byte, interfaceName *byte, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GDbusProxyNewForBusFinish
	GDbusProxyNewForBusFinish(res uintptr, errorArg *uintptr) uintptr
	//c0:fn Sym.GDesktopAppInfoNew
	GDesktopAppInfoNew(desktopId *byte) uintptr
	//c0:fn Sym.GDgettext
	GDgettext(domain *byte, msgid *byte) *byte
	//c0:fn Sym.GEnumGetValueByNick
	GEnumGetValueByNick(enumClass uintptr, nick *byte) unsafe.Pointer
	//c0:fn Sym.GErrorCopy
	GErrorCopy(errorArg uintptr) uintptr
	//c0:fn Sym.GErrorFree
	GErrorFree(errorArg uintptr)
	//c0:fn Sym.GErrorNewLiteral
	GErrorNewLiteral(domain uint32, code int32, message *byte) uintptr
	//c0:fn Sym.GFileGetPath
	GFileGetPath(file uintptr) uintptr
	//c0:fn Sym.GFileGetType
	GFileGetType() uintptr
	//c0:fn Sym.GFileGetUri
	GFileGetUri(file uintptr) uintptr
	//c0:fn Sym.GFileNewForPath
	GFileNewForPath(path *byte) uintptr
	//c0:fn Sym.GFileNewForUri
	GFileNewForUri(uri *byte) uintptr
	//c0:fn Sym.GFileTrash
	GFileTrash(file uintptr, cancellable uintptr, errorArg uintptr) int32
	//c0:fn Sym.GFilenameToUri
	GFilenameToUri(filename *byte, hostname uintptr, errorArg uintptr) uintptr
	//c0:fn Sym.GHashTableLookup
	GHashTableLookup(hashTable uintptr, key *byte) uintptr
	//c0:fn Sym.GHashTableUnref
	GHashTableUnref(hashTable uintptr)
	//c0:fn Sym.GHostnameIsIpAddress
	GHostnameIsIpAddress(hostname *byte) int32
	//c0:fn Sym.GInitiallyUnownedGetType
	GInitiallyUnownedGetType() uintptr
	//c0:fn Sym.GInputStreamClose
	GInputStreamClose(stream uintptr, cancellable uintptr, errorArg *uintptr) int32
	//c0:fn Sym.GInputStreamCloseAsync
	GInputStreamCloseAsync(stream uintptr, ioPriority int32, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GInputStreamRead
	GInputStreamRead(stream uintptr, buffer unsafe.Pointer, count uintptr, cancellable uintptr, errorArg *uintptr) int
	//c0:fn Sym.GInputStreamReadBytesAsync
	GInputStreamReadBytesAsync(stream uintptr, count uintptr, ioPriority int32, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GInputStreamReadBytesFinish
	GInputStreamReadBytesFinish(stream uintptr, result uintptr, errorArg uintptr) uintptr
	//c0:fn Sym.GIoErrorQuark
	GIoErrorQuark() uint32
	//c0:fn Sym.GKeyFileFree
	GKeyFileFree(keyFile uintptr)
	//c0:fn Sym.GKeyFileGetString
	GKeyFileGetString(keyFile uintptr, groupName *byte, key *byte, errorArg *uintptr) uintptr
	//c0:fn Sym.GKeyFileLoadFromData
	GKeyFileLoadFromData(keyFile uintptr, data *byte, length uintptr, flags int32, errorArg *uintptr) int32
	//c0:fn Sym.GKeyFileNew
	GKeyFileNew() uintptr
	//c0:fn Sym.GListModelGetItem
	GListModelGetItem(list uintptr, position uint32) uintptr
	//c0:fn Sym.GListModelGetNItems
	GListModelGetNItems(list uintptr) uint32
	//c0:fn Sym.GMainContextFindSourceByUserData
	GMainContextFindSourceByUserData(context uintptr, userData uintptr) uintptr
	//c0:fn Sym.GMainContextIteration
	GMainContextIteration(context uintptr, mayBlock int32) int32
	//c0:fn Sym.GMainContextNew
	GMainContextNew() uintptr
	//c0:fn Sym.GMainContextPopThreadDefault
	GMainContextPopThreadDefault(context uintptr)
	//c0:fn Sym.GMainContextPushThreadDefault
	GMainContextPushThreadDefault(context uintptr)
	//c0:fn Sym.GMainContextUnref
	GMainContextUnref(context uintptr)
	//c0:fn Sym.GMemoryInputStreamNewFromBytes
	GMemoryInputStreamNewFromBytes(bytes uintptr) uintptr
	//c0:fn Sym.GMenuAppend
	GMenuAppend(menu uintptr, label *byte, detailedAction *byte)
	//c0:fn Sym.GMenuAppendItem
	GMenuAppendItem(menu uintptr, item uintptr)
	//c0:fn Sym.GMenuAppendSection
	GMenuAppendSection(menu uintptr, label *byte, section uintptr)
	//c0:fn Sym.GMenuAppendSubmenu
	GMenuAppendSubmenu(menu uintptr, label *byte, submenu uintptr)
	//c0:fn Sym.GMenuInsertItem
	GMenuInsertItem(menu uintptr, position int32, item uintptr)
	//c0:fn Sym.GMenuInsertSection
	GMenuInsertSection(menu uintptr, position int32, label *byte, section uintptr)
	//c0:fn Sym.GMenuInsertSubmenu
	GMenuInsertSubmenu(menu uintptr, position int32, label *byte, submenu uintptr)
	//c0:fn Sym.GMenuItemNew
	GMenuItemNew(label *byte, detailedAction *byte) uintptr
	//c0:fn Sym.GMenuItemNewSubmenu
	GMenuItemNewSubmenu(label *byte, submenu uintptr) uintptr
	//c0:fn Sym.GMenuItemSetAttributeValue
	GMenuItemSetAttributeValue(menuItem uintptr, attribute *byte, value uintptr)
	//c0:fn Sym.GMenuItemSetIcon
	GMenuItemSetIcon(menuItem uintptr, icon uintptr)
	//c0:fn Sym.GMenuModelGetItemAttributeValue
	GMenuModelGetItemAttributeValue(model uintptr, itemIndex int32, attribute *byte, expectedType uintptr) uintptr
	//c0:fn Sym.GMenuModelGetItemLink
	GMenuModelGetItemLink(model uintptr, itemIndex int32, link *byte) uintptr
	//c0:fn Sym.GMenuNew
	GMenuNew() uintptr
	//c0:fn Sym.GMenuRemove
	GMenuRemove(menu uintptr, position int32)
	//c0:fn Sym.GNetworkMonitorGetDefault
	GNetworkMonitorGetDefault() uintptr
	//c0:fn Sym.GNetworkMonitorGetNetworkAvailable
	GNetworkMonitorGetNetworkAvailable(monitor uintptr) int32
	//c0:fn Sym.GNetworkMonitorGetNetworkMetered
	GNetworkMonitorGetNetworkMetered(monitor uintptr) int32
	//c0:fn Sym.GObjectClassFindProperty
	GObjectClassFindProperty(oclass uintptr, propertyName *byte) uintptr
	//c0:fn Sym.GObjectGet
	GObjectGet(object uintptr, firstPropertyName *byte, value unsafe.Pointer, end uintptr)
	//c0:fn Sym.GObjectNew
	GObjectNew(objectType uintptr, firstPropertyName *byte, value uintptr, end uintptr) uintptr
	//c0:fn Sym.GObjectNotify
	GObjectNotify(object uintptr, propertyName *byte)
	//c0:fn Sym.GObjectRunDispose
	GObjectRunDispose(object uintptr)
	//c0:fn Sym.GObjectSet
	GObjectSetInt(object uintptr, firstPropertyName *byte, value int32, end uintptr)
	//c0:fn Sym.GObjectSet
	GObjectSetPointer(object uintptr, firstPropertyName *byte, value uintptr, end uintptr)
	//c0:fn Sym.GObjectSet
	GObjectSetString(object uintptr, firstPropertyName *byte, value *byte, end uintptr)
	//c0:fn Sym.GObjectSetData
	GObjectSetData(object uintptr, key *byte, data uintptr)
	//c0:fn Sym.GObjectSetProperty
	GObjectSetProperty(object uintptr, propertyName *byte, value unsafe.Pointer)
	//c0:fn Sym.GObjectUnref
	GObjectUnref(object uintptr)
	//c0:fn Sym.GObjectWeakRef
	GObjectWeakRef(object uintptr, notify uintptr, data uintptr)
	//c0:fn Sym.GPtrArrayForeach
	GPtrArrayForeach(array uintptr, fn uintptr, userData uintptr)
	//c0:fn Sym.GPtrArraySetSize
	GPtrArraySetSize(array uintptr, length int32)
	//c0:fn Sym.GPtrArraySizedNew
	GPtrArraySizedNew(reservedSize uint32) uintptr
	//c0:fn Sym.GPtrArrayUnref
	GPtrArrayUnref(array uintptr)
	//c0:fn Sym.GQuarkToString
	GQuarkToString(quark uint32) uintptr
	//c0:fn Sym.GSetPrgname
	GSetPrgname(prgname *byte)
	//c0:fn Sym.GSettingsGetBoolean
	GSettingsGetBoolean(settings uintptr, key *byte) int32
	//c0:fn Sym.GSettingsGetString
	GSettingsGetString(settings uintptr, key *byte) uintptr
	//c0:fn Sym.GSettingsNew
	GSettingsNew(schemaId *byte) uintptr
	//c0:fn Sym.GSettingsSchemaHasKey
	GSettingsSchemaHasKey(schema uintptr, name *byte) int32
	//c0:fn Sym.GSettingsSchemaSourceGetDefault
	GSettingsSchemaSourceGetDefault() uintptr
	//c0:fn Sym.GSettingsSchemaSourceLookup
	GSettingsSchemaSourceLookup(source uintptr, schemaId *byte, recursive int32) uintptr
	//c0:fn Sym.GSettingsSchemaUnref
	GSettingsSchemaUnref(schema uintptr)
	//c0:fn Sym.GShellParseArgv
	GShellParseArgv(commandLine uintptr, argcp *int32, argvp *uintptr, errorArg *uintptr) int32
	//c0:fn Sym.GSignalConnectData
	GSignalConnectData(instance uintptr, detailedSignal *byte, cHandler uintptr, data uintptr, destroyData uintptr, connectFlags uint32) uint64
	//c0:fn Sym.GSignalConnectObject
	GSignalConnectObject(instance uintptr, detailedSignal *byte, cHandler uintptr, gobject uintptr, connectFlags uint32) uint64
	//c0:fn Sym.GSignalEmitByName
	GSignalEmitByName(instance uintptr, detailedSignal *byte)
	//c0:fn Sym.GSignalEmitByName
	GSignalEmitByNameInt(instance uintptr, detailedSignal *byte, value int32)
	//c0:fn Sym.GSignalEmitByName
	GSignalEmitByNameInts(instance uintptr, detailedSignal *byte, step int32, count int32, extendSelection int32)
	//c0:fn Sym.GSignalEmitByName
	GSignalEmitByNameString(instance uintptr, detailedSignal *byte, value *byte)
	//c0:fn Sym.GSignalHandlerDisconnect
	GSignalHandlerDisconnect(instance uintptr, handlerId uint64)
	//c0:fn Sym.GSignalHandlerFind
	GSignalHandlerFind(instance uintptr, mask uint32, signalId uint32, detail uint32, closure uintptr, fn uintptr, data uintptr) uint64
	//c0:fn Sym.GSignalHandlerIsConnected
	GSignalHandlerIsConnected(instance uintptr, handlerId uint64) int32
	//c0:fn Sym.GSignalStopEmissionByName
	GSignalStopEmissionByName(instance uintptr, detailedSignal *byte)
	//c0:fn Sym.GSimpleActionGroupNew
	GSimpleActionGroupNew() uintptr
	//c0:fn Sym.GSimpleActionNew
	GSimpleActionNew(name *byte, parameterType uintptr) uintptr
	//c0:fn Sym.GSimpleActionNewStateful
	GSimpleActionNewStateful(name *byte, parameterType *byte, state uintptr) uintptr
	//c0:fn Sym.GSimpleActionSetEnabled
	GSimpleActionSetEnabled(simple uintptr, enabled int32)
	//c0:fn Sym.GSimpleActionSetState
	GSimpleActionSetState(simple uintptr, value uintptr)
	//c0:fn Sym.GSourceDestroy
	GSourceDestroy(source uintptr)
	//c0:fn Sym.GSourceRemove
	GSourceRemove(tag uint32)
	//c0:fn Sym.GTryMalloc
	GTryMalloc(nBytes uintptr) uintptr
	//c0:fn Sym.GTypeAddInterfaceStatic
	GTypeAddInterfaceStatic(instanceType uintptr, interfaceType uintptr, info unsafe.Pointer)
	//c0:fn Sym.GTypeCheckValueHolds
	GTypeCheckValueHolds(value uintptr, typ uintptr) int32
	//c0:fn Sym.GTypeClassRef
	GTypeClassRef(typ uintptr) uintptr
	//c0:fn Sym.GTypeNameFromInstance
	GTypeNameFromInstance(instance uintptr) uintptr
	//c0:fn Sym.GTypeRegisterStaticSimple
	GTypeRegisterStaticSimple(parentType uintptr, typeName *byte, classSize uint32, classInit uintptr, instanceSize uint32, instanceInit uintptr, flags uint32) uintptr
	//c0:fn Sym.GUnixFdListAppend
	GUnixFdListAppend(list uintptr, fd int32, errorArg *uintptr) int32
	//c0:fn Sym.GUnixFdListGet
	GUnixFdListGet(list uintptr, index int32, errorArg *uintptr) int32
	//c0:fn Sym.GUnixFdListNew
	GUnixFdListNew() uintptr
	//c0:fn Sym.GValueSetObject
	GValueSetObject(value unsafe.Pointer, vObject uintptr)
	//c0:fn Sym.GValueTakeBoxed
	GValueTakeBoxed(value unsafe.Pointer, vBoxed uintptr)
	//c0:fn Sym.GValueTakeObject
	GValueTakeObject(value unsafe.Pointer, vObject uintptr)
	//c0:fn Sym.GValueUnset
	GValueUnset(value unsafe.Pointer)
	//c0:fn Sym.GVariantGetBoolean
	GVariantGetBoolean(value uintptr) int32
	//c0:fn Sym.GVariantGetChildValue
	GVariantGetChildValue(value uintptr, index uintptr) uintptr
	//c0:fn Sym.GVariantGetDouble
	GVariantGetDouble(value uintptr) float64
	//c0:fn Sym.GVariantGetFixedArray
	GVariantGetFixedArray(value uintptr, nElements *uintptr, elementSize uintptr) uintptr
	//c0:fn Sym.GVariantGetHandle
	GVariantGetHandle(value uintptr) int32
	//c0:fn Sym.GVariantGetInt32
	GVariantGetInt32(value uintptr) int32
	//c0:fn Sym.GVariantGetString
	GVariantGetString(value uintptr, length uintptr) uintptr
	//c0:fn Sym.GVariantGetTypeString
	GVariantGetTypeString(value uintptr) uintptr
	//c0:fn Sym.GVariantGetUint16
	GVariantGetUint16(value uintptr) uint16
	//c0:fn Sym.GVariantGetUint32
	GVariantGetUint32(value uintptr) uint32
	//c0:fn Sym.GVariantGetUint64
	GVariantGetUint64(value uintptr) uint64
	//c0:fn Sym.GVariantGetVariant
	GVariantGetVariant(value uintptr) uintptr
	//c0:fn Sym.GVariantLookupValue
	GVariantLookupValue(dictionary uintptr, key *byte, expectedType uintptr) uintptr
	//c0:fn Sym.GVariantNChildren
	GVariantNChildren(value uintptr) uintptr
	//c0:fn Sym.GVariantNewArray
	GVariantNewArray(childType uintptr, children *uintptr, nChildren uintptr) uintptr
	//c0:fn Sym.GVariantNewBoolean
	GVariantNewBoolean(value int32) uintptr
	//c0:fn Sym.GVariantNewDictEntry
	GVariantNewDictEntry(key uintptr, value uintptr) uintptr
	//c0:fn Sym.GVariantNewDouble
	GVariantNewDouble(value float64) uintptr
	//c0:fn Sym.GVariantNewFixedArray
	GVariantNewFixedArray(elementType uintptr, elements unsafe.Pointer, nElements uintptr, elementSize uintptr) uintptr
	//c0:fn Sym.GVariantNewHandle
	GVariantNewHandle(value int32) uintptr
	//c0:fn Sym.GVariantNewInt32
	GVariantNewInt32(value int32) uintptr
	//c0:fn Sym.GVariantNewInt64
	GVariantNewInt64(value int64) uintptr
	//c0:fn Sym.GVariantNewObjectPath
	GVariantNewObjectPath(objectPath *byte) uintptr
	//c0:fn Sym.GVariantNewParsed
	GVariantNewParsed(format *byte) uintptr
	//c0:fn Sym.GVariantNewString
	GVariantNewString(stringArg *byte) uintptr
	//c0:fn Sym.GVariantNewTuple
	GVariantNewTuple(children *uintptr, nChildren uintptr) uintptr
	//c0:fn Sym.GVariantNewUint16
	GVariantNewUint16(value uint16) uintptr
	//c0:fn Sym.GVariantNewUint32
	GVariantNewUint32(value uint32) uintptr
	//c0:fn Sym.GVariantNewVariant
	GVariantNewVariant(value uintptr) uintptr
	//c0:fn Sym.GVariantParse
	GVariantParse(typ uintptr, text *byte, limit *byte, endptr *byte, errorArg *uintptr) uintptr
	//c0:fn Sym.GVariantTakeRef
	GVariantTakeRef(value uintptr) uintptr
	//c0:fn Sym.GVariantTypeFree
	GVariantTypeFree(typ uintptr)
	//c0:fn Sym.GVariantTypeNew
	GVariantTypeNew(typeString *byte) uintptr
	//c0:fn Sym.GVariantUnref
	GVariantUnref(value uintptr)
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
	GGetenv(variable *byte) uintptr
	//c0:fn Sym.GIdleAdd
	GIdleAdd(function uintptr, data uintptr) uint32
	//c0:fn Sym.GIdleAddFull
	GIdleAddFull(priority int32, function uintptr, data uintptr, notify uintptr) uint32
	//c0:fn Sym.GListAppend
	GListAppend(list uintptr, data uintptr) uintptr
	//c0:fn Sym.GListFree
	GListFree(list uintptr)
	//c0:fn Sym.GMainContextWakeup
	GMainContextWakeup(context uintptr)
	//c0:fn Sym.GMalloc
	GMalloc(nBytes uintptr) uintptr
	//c0:fn Sym.GMalloc0
	GMalloc0(nBytes uintptr) uintptr
	//c0:fn Sym.GObjectGetData
	GObjectGetData(object uintptr, key *byte) uintptr
	//c0:fn Sym.GObjectRef
	GObjectRef(object uintptr) uintptr
	//c0:fn Sym.GObjectRefSink
	GObjectRefSink(object uintptr) uintptr
	//c0:fn Sym.GSetenv
	GSetenv(variable *byte, value *byte, overwrite int32) int32
	//c0:fn Sym.GSlistFree
	GSlistFree(list uintptr)
	//c0:fn Sym.GStrdup
	GStrdup(str *byte) uintptr
	//c0:fn Sym.GStrfreev
	GStrfreev(strArray uintptr)
	//c0:fn Sym.GTimeoutAdd
	GTimeoutAdd(interval uint32, function uintptr, data uintptr) uint32
	//c0:fn Sym.GTypeCheckInstanceIsA
	GTypeCheckInstanceIsA(instance uintptr, ifaceType uintptr) int32
	//c0:fn Sym.GTypeClassPeekParent
	GTypeClassPeekParent(gClass uintptr) uintptr
	//c0:fn Sym.GTypeInterfacePeek
	GTypeInterfacePeek(instanceClass uintptr, ifaceType uintptr) uintptr
	//c0:fn Sym.GTypeQuery
	GTypeQuery(typ uintptr, query unsafe.Pointer)
	//c0:fn Sym.GUnsetenv
	GUnsetenv(variable *byte)
	//c0:fn Sym.GUtf8Strlen
	GUtf8Strlen(p uintptr, maxArg int) int
	//c0:fn Sym.GValueGetBoxed
	GValueGetBoxed(value uintptr) uintptr
	//c0:fn Sym.GValueGetObject
	GValueGetObject(value uintptr) uintptr
	//c0:fn Sym.GValueGetObject
	GValueGetObjectAt(value unsafe.Pointer) uintptr
	//c0:fn Sym.GValueInit
	GValueInit(value unsafe.Pointer, gType uintptr)
	//c0:fn Sym.GValueSetBoolean
	GValueSetBoolean(value unsafe.Pointer, vBoolean int32)
	//c0:fn Sym.GValueSetDouble
	GValueSetDouble(value unsafe.Pointer, vDouble float64)
	//c0:fn Sym.GValueSetInt
	GValueSetInt(value unsafe.Pointer, vInt int32)
	//c0:fn Sym.GValueSetString
	GValueSetString(value unsafe.Pointer, vString *byte)
}
