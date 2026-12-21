//go:build linux && !android

package ffi

// webkitSymbols holds the addresses of WebKitGTK, libsoup and JavaScriptCore's functions.
type webkitSymbols struct {
	JscValueToString                                       uintptr // jsc_value_to_string
	SoupCookieFree                                         uintptr // soup_cookie_free
	SoupCookieGetDomain                                    uintptr // soup_cookie_get_domain
	SoupCookieGetExpires                                   uintptr // soup_cookie_get_expires
	SoupCookieGetHttpOnly                                  uintptr // soup_cookie_get_http_only
	SoupCookieGetName                                      uintptr // soup_cookie_get_name
	SoupCookieGetPath                                      uintptr // soup_cookie_get_path
	SoupCookieGetSameSitePolicy                            uintptr // soup_cookie_get_same_site_policy
	SoupCookieGetSecure                                    uintptr // soup_cookie_get_secure
	SoupCookieGetValue                                     uintptr // soup_cookie_get_value
	SoupCookieNew                                          uintptr // soup_cookie_new
	SoupCookieSetExpires                                   uintptr // soup_cookie_set_expires
	SoupCookieSetHttpOnly                                  uintptr // soup_cookie_set_http_only
	SoupCookieSetSameSitePolicy                            uintptr // soup_cookie_set_same_site_policy
	SoupCookieSetSecure                                    uintptr // soup_cookie_set_secure
	SoupMessageGetRequestHeaders                           uintptr // soup_message_get_request_headers
	SoupMessageGetResponseHeaders                          uintptr // soup_message_get_response_headers
	SoupMessageGetStatus                                   uintptr // soup_message_get_status
	SoupMessageHeadersAppend                               uintptr // soup_message_headers_append
	SoupMessageHeadersIterInit                             uintptr // soup_message_headers_iter_init
	SoupMessageHeadersIterNext                             uintptr // soup_message_headers_iter_next
	SoupMessageHeadersNew                                  uintptr // soup_message_headers_new
	SoupMessageNew                                         uintptr // soup_message_new
	SoupMessageSetFlags                                    uintptr // soup_message_set_flags
	SoupSessionNew                                         uintptr // soup_session_new
	SoupSessionSend                                        uintptr // soup_session_send
	SoupSessionSetTimeout                                  uintptr // soup_session_set_timeout
	SoupTldDomainIsPublicSuffix                            uintptr // soup_tld_domain_is_public_suffix
	WebkitBackForwardListGetBackItem                       uintptr // webkit_back_forward_list_get_back_item
	WebkitBackForwardListGetCurrentItem                    uintptr // webkit_back_forward_list_get_current_item
	WebkitBackForwardListGetForwardItem                    uintptr // webkit_back_forward_list_get_forward_item
	WebkitBackForwardListGetNthItem                        uintptr // webkit_back_forward_list_get_nth_item
	WebkitBackForwardListItemGetUri                        uintptr // webkit_back_forward_list_item_get_uri
	WebkitCookieManagerAddCookie                           uintptr // webkit_cookie_manager_add_cookie
	WebkitCookieManagerAddCookieFinish                     uintptr // webkit_cookie_manager_add_cookie_finish
	WebkitCookieManagerGetAllCookies                       uintptr // webkit_cookie_manager_get_all_cookies
	WebkitCookieManagerGetAllCookiesFinish                 uintptr // webkit_cookie_manager_get_all_cookies_finish
	WebkitCookieManagerSetPersistentStorage                uintptr // webkit_cookie_manager_set_persistent_storage
	WebkitDownloadCancel                                   uintptr // webkit_download_cancel
	WebkitDownloadGetDestination                           uintptr // webkit_download_get_destination
	WebkitDownloadGetReceivedDataLength                    uintptr // webkit_download_get_received_data_length
	WebkitDownloadGetRequest                               uintptr // webkit_download_get_request
	WebkitDownloadGetWebView                               uintptr // webkit_download_get_web_view
	WebkitDownloadSetDestination                           uintptr // webkit_download_set_destination
	WebkitNavigationActionGetNavigationType                uintptr // webkit_navigation_action_get_navigation_type
	WebkitNavigationActionGetRequest                       uintptr // webkit_navigation_action_get_request
	WebkitNavigationActionIsUserGesture                    uintptr // webkit_navigation_action_is_user_gesture
	WebkitNavigationPolicyDecisionGetNavigationAction      uintptr // webkit_navigation_policy_decision_get_navigation_action
	WebkitNetworkErrorQuark                                uintptr // webkit_network_error_quark
	WebkitNetworkProxySettingsFree                         uintptr // webkit_network_proxy_settings_free
	WebkitNetworkProxySettingsNew                          uintptr // webkit_network_proxy_settings_new
	WebkitNetworkSessionGetCookieManager                   uintptr // webkit_network_session_get_cookie_manager
	WebkitNetworkSessionGetWebsiteDataManager              uintptr // webkit_network_session_get_website_data_manager
	WebkitNetworkSessionNew                                uintptr // webkit_network_session_new
	WebkitNetworkSessionNewEphemeral                       uintptr // webkit_network_session_new_ephemeral
	WebkitNetworkSessionSetProxySettings                   uintptr // webkit_network_session_set_proxy_settings
	WebkitPermissionRequestAllow                           uintptr // webkit_permission_request_allow
	WebkitPermissionRequestDeny                            uintptr // webkit_permission_request_deny
	WebkitPolicyDecisionIgnore                             uintptr // webkit_policy_decision_ignore
	WebkitPolicyErrorQuark                                 uintptr // webkit_policy_error_quark
	WebkitResponsePolicyDecisionGetRequest                 uintptr // webkit_response_policy_decision_get_request
	WebkitResponsePolicyDecisionIsMainFrameMainResource    uintptr // webkit_response_policy_decision_is_main_frame_main_resource
	WebkitSecurityManagerRegisterUriSchemeAsCorsEnabled    uintptr // webkit_security_manager_register_uri_scheme_as_cors_enabled
	WebkitSettingsGetUserAgent                             uintptr // webkit_settings_get_user_agent
	WebkitSettingsSetEnableBackForwardNavigationGestures   uintptr // webkit_settings_set_enable_back_forward_navigation_gestures
	WebkitSettingsSetEnableJavascriptMarkup                uintptr // webkit_settings_set_enable_javascript_markup
	WebkitSettingsSetEnableMediaStream                     uintptr // webkit_settings_set_enable_media_stream
	WebkitSettingsSetUserAgent                             uintptr // webkit_settings_set_user_agent
	WebkitUriRequestGetHttpHeaders                         uintptr // webkit_uri_request_get_http_headers
	WebkitUriRequestGetUri                                 uintptr // webkit_uri_request_get_uri
	WebkitUriRequestNew                                    uintptr // webkit_uri_request_new
	WebkitUriSchemeRequestFinishError                      uintptr // webkit_uri_scheme_request_finish_error
	WebkitUriSchemeRequestFinishWithResponse               uintptr // webkit_uri_scheme_request_finish_with_response
	WebkitUriSchemeRequestGetHttpHeaders                   uintptr // webkit_uri_scheme_request_get_http_headers
	WebkitUriSchemeRequestGetHttpMethod                    uintptr // webkit_uri_scheme_request_get_http_method
	WebkitUriSchemeRequestGetUri                           uintptr // webkit_uri_scheme_request_get_uri
	WebkitUriSchemeRequestGetWebView                       uintptr // webkit_uri_scheme_request_get_web_view
	WebkitUriSchemeResponseNew                             uintptr // webkit_uri_scheme_response_new
	WebkitUriSchemeResponseSetContentType                  uintptr // webkit_uri_scheme_response_set_content_type
	WebkitUriSchemeResponseSetHttpHeaders                  uintptr // webkit_uri_scheme_response_set_http_headers
	WebkitUriSchemeResponseSetStatus                       uintptr // webkit_uri_scheme_response_set_status
	WebkitUserContentFilterStoreNew                        uintptr // webkit_user_content_filter_store_new
	WebkitUserContentFilterStoreRemove                     uintptr // webkit_user_content_filter_store_remove
	WebkitUserContentFilterStoreSave                       uintptr // webkit_user_content_filter_store_save
	WebkitUserContentFilterStoreSaveFinish                 uintptr // webkit_user_content_filter_store_save_finish
	WebkitUserContentFilterUnref                           uintptr // webkit_user_content_filter_unref
	WebkitUserContentManagerAddFilter                      uintptr // webkit_user_content_manager_add_filter
	WebkitUserContentManagerAddScript                      uintptr // webkit_user_content_manager_add_script
	WebkitUserContentManagerAddStyleSheet                  uintptr // webkit_user_content_manager_add_style_sheet
	WebkitUserContentManagerRegisterScriptMessageHandler   uintptr // webkit_user_content_manager_register_script_message_handler
	WebkitUserContentManagerRemoveAllScripts               uintptr // webkit_user_content_manager_remove_all_scripts
	WebkitUserContentManagerRemoveAllStyleSheets           uintptr // webkit_user_content_manager_remove_all_style_sheets
	WebkitUserContentManagerUnregisterScriptMessageHandler uintptr // webkit_user_content_manager_unregister_script_message_handler
	WebkitUserMediaPermissionIsForAudioDevice              uintptr // webkit_user_media_permission_is_for_audio_device
	WebkitUserMediaPermissionIsForDisplayDevice            uintptr // webkit_user_media_permission_is_for_display_device
	WebkitUserMediaPermissionIsForVideoDevice              uintptr // webkit_user_media_permission_is_for_video_device
	WebkitUserMediaPermissionRequestGetType                uintptr // webkit_user_media_permission_request_get_type
	WebkitUserScriptNew                                    uintptr // webkit_user_script_new
	WebkitUserScriptUnref                                  uintptr // webkit_user_script_unref
	WebkitUserStyleSheetNew                                uintptr // webkit_user_style_sheet_new
	WebkitUserStyleSheetUnref                              uintptr // webkit_user_style_sheet_unref
	WebkitWebContextGetSecurityManager                     uintptr // webkit_web_context_get_security_manager
	WebkitWebContextRegisterUriScheme                      uintptr // webkit_web_context_register_uri_scheme
	WebkitWebViewCanGoBack                                 uintptr // webkit_web_view_can_go_back
	WebkitWebViewCanGoForward                              uintptr // webkit_web_view_can_go_forward
	WebkitWebViewEvaluateJavascript                        uintptr // webkit_web_view_evaluate_javascript
	WebkitWebViewEvaluateJavascriptFinish                  uintptr // webkit_web_view_evaluate_javascript_finish
	WebkitWebViewExecuteEditingCommand                     uintptr // webkit_web_view_execute_editing_command
	WebkitWebViewExecuteEditingCommandWithArgument         uintptr // webkit_web_view_execute_editing_command_with_argument
	WebkitWebViewGetBackForwardList                        uintptr // webkit_web_view_get_back_forward_list
	WebkitWebViewGetBackgroundColor                        uintptr // webkit_web_view_get_background_color
	WebkitWebViewGetContext                                uintptr // webkit_web_view_get_context
	WebkitWebViewGetIsMuted                                uintptr // webkit_web_view_get_is_muted
	WebkitWebViewGetMainResource                           uintptr // webkit_web_view_get_main_resource
	WebkitWebViewGetSettings                               uintptr // webkit_web_view_get_settings
	WebkitWebViewGetSnapshot                               uintptr // webkit_web_view_get_snapshot
	WebkitWebViewGetSnapshotFinish                         uintptr // webkit_web_view_get_snapshot_finish
	WebkitWebViewGetTitle                                  uintptr // webkit_web_view_get_title
	WebkitWebViewGetType                                   uintptr // webkit_web_view_get_type
	WebkitWebViewGetUri                                    uintptr // webkit_web_view_get_uri
	WebkitWebViewGetUserContentManager                     uintptr // webkit_web_view_get_user_content_manager
	WebkitWebViewGetZoomLevel                              uintptr // webkit_web_view_get_zoom_level
	WebkitWebViewGoBack                                    uintptr // webkit_web_view_go_back
	WebkitWebViewGoForward                                 uintptr // webkit_web_view_go_forward
	WebkitWebViewGoToBackForwardListItem                   uintptr // webkit_web_view_go_to_back_forward_list_item
	WebkitWebViewIsLoading                                 uintptr // webkit_web_view_is_loading
	WebkitWebViewLoadHtml                                  uintptr // webkit_web_view_load_html
	WebkitWebViewLoadRequest                               uintptr // webkit_web_view_load_request
	WebkitWebViewLoadUri                                   uintptr // webkit_web_view_load_uri
	WebkitWebViewReload                                    uintptr // webkit_web_view_reload
	WebkitWebViewSetBackgroundColor                        uintptr // webkit_web_view_set_background_color
	WebkitWebViewSetIsMuted                                uintptr // webkit_web_view_set_is_muted
	WebkitWebViewStopLoading                               uintptr // webkit_web_view_stop_loading
	WebkitWebViewTerminateWebProcess                       uintptr // webkit_web_view_terminate_web_process
	WebkitWebsiteDataManagerClear                          uintptr // webkit_website_data_manager_clear
	WebkitWebsiteDataManagerClearFinish                    uintptr // webkit_website_data_manager_clear_finish
}

// webkitCalls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type webkitCalls interface {
	//c0:fn Sym.JscValueToString
	JscValueToString(a0 uintptr) uintptr
	//c0:fn Sym.SoupCookieFree
	SoupCookieFree(cookie uintptr)
	//c0:fn Sym.SoupCookieGetDomain
	SoupCookieGetDomain(cookie uintptr) uintptr
	//c0:fn Sym.SoupCookieGetExpires
	SoupCookieGetExpires(cookie uintptr) uintptr
	//c0:fn Sym.SoupCookieGetHttpOnly
	SoupCookieGetHttpOnly(cookie uintptr) int32
	//c0:fn Sym.SoupCookieGetName
	SoupCookieGetName(cookie uintptr) uintptr
	//c0:fn Sym.SoupCookieGetPath
	SoupCookieGetPath(cookie uintptr) uintptr
	//c0:fn Sym.SoupCookieGetSameSitePolicy
	SoupCookieGetSameSitePolicy(cookie uintptr) int32
	//c0:fn Sym.SoupCookieGetSecure
	SoupCookieGetSecure(cookie uintptr) int32
	//c0:fn Sym.SoupCookieGetValue
	SoupCookieGetValue(cookie uintptr) uintptr
	//c0:fn Sym.SoupCookieNew
	SoupCookieNew(name *byte, value *byte, domain *byte, path *byte, maxAge int32) uintptr
	//c0:fn Sym.SoupCookieSetExpires
	SoupCookieSetExpires(cookie uintptr, dateTime uintptr)
	//c0:fn Sym.SoupCookieSetHttpOnly
	SoupCookieSetHttpOnly(cookie uintptr, on int32)
	//c0:fn Sym.SoupCookieSetSameSitePolicy
	SoupCookieSetSameSitePolicy(cookie uintptr, policy int32)
	//c0:fn Sym.SoupCookieSetSecure
	SoupCookieSetSecure(cookie uintptr, on int32)
	//c0:fn Sym.SoupMessageGetRequestHeaders
	SoupMessageGetRequestHeaders(msg uintptr) uintptr
	//c0:fn Sym.SoupMessageGetResponseHeaders
	SoupMessageGetResponseHeaders(msg uintptr) uintptr
	//c0:fn Sym.SoupMessageGetStatus
	SoupMessageGetStatus(msg uintptr) uint32
	//c0:fn Sym.SoupMessageHeadersAppend
	SoupMessageHeadersAppend(headers uintptr, name *byte, value *byte)
	//c0:fn Sym.SoupMessageHeadersIterInit
	SoupMessageHeadersIterInit(iter *[4]uintptr, headers uintptr)
	//c0:fn Sym.SoupMessageHeadersIterNext
	SoupMessageHeadersIterNext(iter *[4]uintptr, name *uintptr, value *uintptr) int32
	//c0:fn Sym.SoupMessageHeadersNew
	SoupMessageHeadersNew(a0 int32) uintptr
	//c0:fn Sym.SoupMessageNew
	SoupMessageNew(method *byte, uri *byte) uintptr
	//c0:fn Sym.SoupMessageSetFlags
	SoupMessageSetFlags(msg uintptr, flags uint32)
	//c0:fn Sym.SoupSessionNew
	SoupSessionNew() uintptr
	//c0:fn Sym.SoupSessionSend
	SoupSessionSend(session uintptr, msg uintptr, cancellable uintptr, gerr *uintptr) uintptr
	//c0:fn Sym.SoupSessionSetTimeout
	SoupSessionSetTimeout(session uintptr, timeout uint32)
	//c0:fn Sym.SoupTldDomainIsPublicSuffix
	SoupTldDomainIsPublicSuffix(domain *byte) int32
	//c0:fn Sym.WebkitBackForwardListGetBackItem
	WebkitBackForwardListGetBackItem(a0 uintptr) uintptr
	//c0:fn Sym.WebkitBackForwardListGetCurrentItem
	WebkitBackForwardListGetCurrentItem(a0 uintptr) uintptr
	//c0:fn Sym.WebkitBackForwardListGetForwardItem
	WebkitBackForwardListGetForwardItem(a0 uintptr) uintptr
	//c0:fn Sym.WebkitBackForwardListGetNthItem
	WebkitBackForwardListGetNthItem(a0 uintptr, a1 int32) uintptr
	//c0:fn Sym.WebkitBackForwardListItemGetUri
	WebkitBackForwardListItemGetUri(a0 uintptr) uintptr
	//c0:fn Sym.WebkitCookieManagerAddCookie
	WebkitCookieManagerAddCookie(manager uintptr, cookie uintptr, cancellable uintptr, callback uintptr, data uintptr)
	//c0:fn Sym.WebkitCookieManagerAddCookieFinish
	WebkitCookieManagerAddCookieFinish(manager uintptr, result uintptr, gerr uintptr) int32
	//c0:fn Sym.WebkitCookieManagerGetAllCookies
	WebkitCookieManagerGetAllCookies(manager uintptr, cancellable uintptr, callback uintptr, data uintptr)
	//c0:fn Sym.WebkitCookieManagerGetAllCookiesFinish
	WebkitCookieManagerGetAllCookiesFinish(manager uintptr, result uintptr, gerr uintptr) uintptr
	//c0:fn Sym.WebkitCookieManagerSetPersistentStorage
	WebkitCookieManagerSetPersistentStorage(a0 uintptr, a1 *byte, a2 int32)
	//c0:fn Sym.WebkitDownloadCancel
	WebkitDownloadCancel(a0 uintptr)
	//c0:fn Sym.WebkitDownloadGetDestination
	WebkitDownloadGetDestination(a0 uintptr) uintptr
	//c0:fn Sym.WebkitDownloadGetReceivedDataLength
	WebkitDownloadGetReceivedDataLength(a0 uintptr) uint64
	//c0:fn Sym.WebkitDownloadGetRequest
	WebkitDownloadGetRequest(a0 uintptr) uintptr
	//c0:fn Sym.WebkitDownloadGetWebView
	WebkitDownloadGetWebView(a0 uintptr) uintptr
	//c0:fn Sym.WebkitDownloadSetDestination
	WebkitDownloadSetDestination(a0 uintptr, a1 *byte)
	//c0:fn Sym.WebkitNavigationActionGetNavigationType
	WebkitNavigationActionGetNavigationType(a0 uintptr) uint32
	//c0:fn Sym.WebkitNavigationActionGetRequest
	WebkitNavigationActionGetRequest(a0 uintptr) uintptr
	//c0:fn Sym.WebkitNavigationActionIsUserGesture
	WebkitNavigationActionIsUserGesture(a0 uintptr) int32
	//c0:fn Sym.WebkitNavigationPolicyDecisionGetNavigationAction
	WebkitNavigationPolicyDecisionGetNavigationAction(a0 uintptr) uintptr
	//c0:fn Sym.WebkitNetworkErrorQuark
	WebkitNetworkErrorQuark() uint32
	//c0:fn Sym.WebkitNetworkProxySettingsFree
	WebkitNetworkProxySettingsFree(a0 uintptr)
	//c0:fn Sym.WebkitNetworkProxySettingsNew
	WebkitNetworkProxySettingsNew(a0 *byte, a1 uintptr) uintptr
	//c0:fn Sym.WebkitNetworkSessionGetCookieManager
	WebkitNetworkSessionGetCookieManager(a0 uintptr) uintptr
	//c0:fn Sym.WebkitNetworkSessionGetWebsiteDataManager
	WebkitNetworkSessionGetWebsiteDataManager(session uintptr) uintptr
	//c0:fn Sym.WebkitNetworkSessionNew
	WebkitNetworkSessionNew(a0 *byte, a1 *byte) uintptr
	//c0:fn Sym.WebkitNetworkSessionNewEphemeral
	WebkitNetworkSessionNewEphemeral() uintptr
	//c0:fn Sym.WebkitNetworkSessionSetProxySettings
	WebkitNetworkSessionSetProxySettings(a0 uintptr, a1 int32, a2 uintptr)
	//c0:fn Sym.WebkitPermissionRequestAllow
	WebkitPermissionRequestAllow(a0 uintptr)
	//c0:fn Sym.WebkitPermissionRequestDeny
	WebkitPermissionRequestDeny(a0 uintptr)
	//c0:fn Sym.WebkitPolicyDecisionIgnore
	WebkitPolicyDecisionIgnore(a0 uintptr)
	//c0:fn Sym.WebkitPolicyErrorQuark
	WebkitPolicyErrorQuark() uint32
	//c0:fn Sym.WebkitResponsePolicyDecisionGetRequest
	WebkitResponsePolicyDecisionGetRequest(a0 uintptr) uintptr
	//c0:fn Sym.WebkitResponsePolicyDecisionIsMainFrameMainResource
	WebkitResponsePolicyDecisionIsMainFrameMainResource(a0 uintptr) int32
	//c0:fn Sym.WebkitSecurityManagerRegisterUriSchemeAsCorsEnabled
	WebkitSecurityManagerRegisterUriSchemeAsCorsEnabled(a0 uintptr, a1 *byte)
	//c0:fn Sym.WebkitSettingsGetUserAgent
	WebkitSettingsGetUserAgent(a0 uintptr) uintptr
	//c0:fn Sym.WebkitSettingsSetEnableBackForwardNavigationGestures
	WebkitSettingsSetEnableBackForwardNavigationGestures(a0 uintptr, a1 int32)
	//c0:fn Sym.WebkitSettingsSetEnableJavascriptMarkup
	WebkitSettingsSetEnableJavascriptMarkup(a0 uintptr, a1 int32)
	//c0:fn Sym.WebkitSettingsSetEnableMediaStream
	WebkitSettingsSetEnableMediaStream(a0 uintptr, a1 int32)
	//c0:fn Sym.WebkitSettingsSetUserAgent
	WebkitSettingsSetUserAgent(a0 uintptr, a1 *byte)
	//c0:fn Sym.WebkitUriRequestGetHttpHeaders
	WebkitUriRequestGetHttpHeaders(a0 uintptr) uintptr
	//c0:fn Sym.WebkitUriRequestGetUri
	WebkitUriRequestGetUri(a0 uintptr) uintptr
	//c0:fn Sym.WebkitUriRequestNew
	WebkitUriRequestNew(a0 *byte) uintptr
	//c0:fn Sym.WebkitUriSchemeRequestFinishError
	WebkitUriSchemeRequestFinishError(a0 uintptr, a1 uintptr)
	//c0:fn Sym.WebkitUriSchemeRequestFinishWithResponse
	WebkitUriSchemeRequestFinishWithResponse(a0 uintptr, a1 uintptr)
	//c0:fn Sym.WebkitUriSchemeRequestGetHttpHeaders
	WebkitUriSchemeRequestGetHttpHeaders(a0 uintptr) uintptr
	//c0:fn Sym.WebkitUriSchemeRequestGetHttpMethod
	WebkitUriSchemeRequestGetHttpMethod(a0 uintptr) uintptr
	//c0:fn Sym.WebkitUriSchemeRequestGetUri
	WebkitUriSchemeRequestGetUri(a0 uintptr) uintptr
	//c0:fn Sym.WebkitUriSchemeRequestGetWebView
	WebkitUriSchemeRequestGetWebView(a0 uintptr) uintptr
	//c0:fn Sym.WebkitUriSchemeResponseNew
	WebkitUriSchemeResponseNew(a0 uintptr, a1 int64) uintptr
	//c0:fn Sym.WebkitUriSchemeResponseSetContentType
	WebkitUriSchemeResponseSetContentType(a0 uintptr, a1 *byte)
	//c0:fn Sym.WebkitUriSchemeResponseSetHttpHeaders
	WebkitUriSchemeResponseSetHttpHeaders(a0 uintptr, a1 uintptr)
	//c0:fn Sym.WebkitUriSchemeResponseSetStatus
	WebkitUriSchemeResponseSetStatus(a0 uintptr, a1 int32, a2 *byte)
	//c0:fn Sym.WebkitUserContentFilterStoreNew
	WebkitUserContentFilterStoreNew(path *byte) uintptr
	//c0:fn Sym.WebkitUserContentFilterStoreRemove
	WebkitUserContentFilterStoreRemove(store uintptr, id *byte, cancellable uintptr, callback uintptr, data uintptr)
	//c0:fn Sym.WebkitUserContentFilterStoreSave
	WebkitUserContentFilterStoreSave(store uintptr, id *byte, source uintptr, cancellable uintptr, callback uintptr, data uintptr)
	//c0:fn Sym.WebkitUserContentFilterStoreSaveFinish
	WebkitUserContentFilterStoreSaveFinish(store uintptr, result uintptr, gerr uintptr) uintptr
	//c0:fn Sym.WebkitUserContentFilterUnref
	WebkitUserContentFilterUnref(filter uintptr)
	//c0:fn Sym.WebkitUserContentManagerAddFilter
	WebkitUserContentManagerAddFilter(content uintptr, filter uintptr)
	//c0:fn Sym.WebkitUserContentManagerAddScript
	WebkitUserContentManagerAddScript(a0 uintptr, a1 uintptr)
	//c0:fn Sym.WebkitUserContentManagerAddStyleSheet
	WebkitUserContentManagerAddStyleSheet(a0 uintptr, a1 uintptr)
	//c0:fn Sym.WebkitUserContentManagerRegisterScriptMessageHandler
	WebkitUserContentManagerRegisterScriptMessageHandler(a0 uintptr, a1 *byte, a2 *byte) int32
	//c0:fn Sym.WebkitUserContentManagerRemoveAllScripts
	WebkitUserContentManagerRemoveAllScripts(a0 uintptr)
	//c0:fn Sym.WebkitUserContentManagerRemoveAllStyleSheets
	WebkitUserContentManagerRemoveAllStyleSheets(a0 uintptr)
	//c0:fn Sym.WebkitUserContentManagerUnregisterScriptMessageHandler
	WebkitUserContentManagerUnregisterScriptMessageHandler(a0 uintptr, a1 *byte, a2 *byte)
	//c0:fn Sym.WebkitUserMediaPermissionIsForAudioDevice
	WebkitUserMediaPermissionIsForAudioDevice(a0 uintptr) int32
	//c0:fn Sym.WebkitUserMediaPermissionIsForDisplayDevice
	WebkitUserMediaPermissionIsForDisplayDevice(a0 uintptr) int32
	//c0:fn Sym.WebkitUserMediaPermissionIsForVideoDevice
	WebkitUserMediaPermissionIsForVideoDevice(a0 uintptr) int32
	//c0:fn Sym.WebkitUserMediaPermissionRequestGetType
	WebkitUserMediaPermissionRequestGetType() uintptr
	//c0:fn Sym.WebkitUserScriptNew
	WebkitUserScriptNew(a0 *byte, a1 int32, a2 int32, a3 uintptr, a4 uintptr) uintptr
	//c0:fn Sym.WebkitUserScriptUnref
	WebkitUserScriptUnref(a0 uintptr)
	//c0:fn Sym.WebkitUserStyleSheetNew
	WebkitUserStyleSheetNew(a0 *byte, a1 int32, a2 int32, a3 uintptr, a4 uintptr) uintptr
	//c0:fn Sym.WebkitUserStyleSheetUnref
	WebkitUserStyleSheetUnref(a0 uintptr)
	//c0:fn Sym.WebkitWebContextGetSecurityManager
	WebkitWebContextGetSecurityManager(a0 uintptr) uintptr
	//c0:fn Sym.WebkitWebContextRegisterUriScheme
	WebkitWebContextRegisterUriScheme(a0 uintptr, a1 *byte, a2 uintptr, a3 uintptr, a4 uintptr)
	//c0:fn Sym.WebkitWebViewCanGoBack
	WebkitWebViewCanGoBack(a0 uintptr) int32
	//c0:fn Sym.WebkitWebViewCanGoForward
	WebkitWebViewCanGoForward(a0 uintptr) int32
	//c0:fn Sym.WebkitWebViewEvaluateJavascript
	WebkitWebViewEvaluateJavascript(a0 uintptr, a1 *byte, a2 int, a3 *byte, a4 *byte, a5 uintptr, a6 uintptr, a7 uintptr)
	//c0:fn Sym.WebkitWebViewEvaluateJavascriptFinish
	WebkitWebViewEvaluateJavascriptFinish(view uintptr, result uintptr, gerr uintptr) uintptr
	//c0:fn Sym.WebkitWebViewExecuteEditingCommand
	WebkitWebViewExecuteEditingCommand(a0 uintptr, a1 *byte)
	//c0:fn Sym.WebkitWebViewExecuteEditingCommandWithArgument
	WebkitWebViewExecuteEditingCommandWithArgument(a0 uintptr, a1 *byte, a2 *byte)
	//c0:fn Sym.WebkitWebViewGetBackForwardList
	WebkitWebViewGetBackForwardList(a0 uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetBackgroundColor
	WebkitWebViewGetBackgroundColor(a0 uintptr, a1 *[4]float32)
	//c0:fn Sym.WebkitWebViewGetContext
	WebkitWebViewGetContext(a0 uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetIsMuted
	WebkitWebViewGetIsMuted(a0 uintptr) int32
	//c0:fn Sym.WebkitWebViewGetMainResource
	WebkitWebViewGetMainResource(a0 uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetSettings
	WebkitWebViewGetSettings(a0 uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetSnapshot
	WebkitWebViewGetSnapshot(view uintptr, region int32, options int32, cancellable uintptr, callback uintptr, data uintptr)
	//c0:fn Sym.WebkitWebViewGetSnapshotFinish
	WebkitWebViewGetSnapshotFinish(view uintptr, result uintptr, gerr uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetTitle
	WebkitWebViewGetTitle(a0 uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetType
	WebkitWebViewGetType() uintptr
	//c0:fn Sym.WebkitWebViewGetUri
	WebkitWebViewGetUri(a0 uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetUserContentManager
	WebkitWebViewGetUserContentManager(a0 uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetZoomLevel
	WebkitWebViewGetZoomLevel(a0 uintptr) float64
	//c0:fn Sym.WebkitWebViewGoBack
	WebkitWebViewGoBack(a0 uintptr)
	//c0:fn Sym.WebkitWebViewGoForward
	WebkitWebViewGoForward(a0 uintptr)
	//c0:fn Sym.WebkitWebViewGoToBackForwardListItem
	WebkitWebViewGoToBackForwardListItem(a0 uintptr, a1 uintptr)
	//c0:fn Sym.WebkitWebViewIsLoading
	WebkitWebViewIsLoading(a0 uintptr) int32
	//c0:fn Sym.WebkitWebViewLoadHtml
	WebkitWebViewLoadHtml(a0 uintptr, a1 *byte, a2 *byte)
	//c0:fn Sym.WebkitWebViewLoadRequest
	WebkitWebViewLoadRequest(a0 uintptr, a1 uintptr)
	//c0:fn Sym.WebkitWebViewLoadUri
	WebkitWebViewLoadUri(a0 uintptr, a1 *byte)
	//c0:fn Sym.WebkitWebViewReload
	WebkitWebViewReload(a0 uintptr)
	//c0:fn Sym.WebkitWebViewSetBackgroundColor
	WebkitWebViewSetBackgroundColor(a0 uintptr, a1 *[4]float32)
	//c0:fn Sym.WebkitWebViewSetIsMuted
	WebkitWebViewSetIsMuted(a0 uintptr, a1 int32)
	//c0:fn Sym.WebkitWebViewStopLoading
	WebkitWebViewStopLoading(a0 uintptr)
	//c0:fn Sym.WebkitWebViewTerminateWebProcess
	WebkitWebViewTerminateWebProcess(a0 uintptr)
	//c0:fn Sym.WebkitWebsiteDataManagerClear
	WebkitWebsiteDataManagerClear(manager uintptr, types uint32, timespan int64, cancellable uintptr, callback uintptr, data uintptr)
	//c0:fn Sym.WebkitWebsiteDataManagerClearFinish
	WebkitWebsiteDataManagerClearFinish(manager uintptr, result uintptr, gerr uintptr) int32
}
