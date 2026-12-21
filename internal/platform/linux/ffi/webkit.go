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
	JscValueToString(value uintptr) uintptr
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
	SoupMessageHeadersNew(typ int32) uintptr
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
	WebkitBackForwardListGetBackItem(backForwardList uintptr) uintptr
	//c0:fn Sym.WebkitBackForwardListGetCurrentItem
	WebkitBackForwardListGetCurrentItem(backForwardList uintptr) uintptr
	//c0:fn Sym.WebkitBackForwardListGetForwardItem
	WebkitBackForwardListGetForwardItem(backForwardList uintptr) uintptr
	//c0:fn Sym.WebkitBackForwardListGetNthItem
	WebkitBackForwardListGetNthItem(backForwardList uintptr, index int32) uintptr
	//c0:fn Sym.WebkitBackForwardListItemGetUri
	WebkitBackForwardListItemGetUri(listItem uintptr) uintptr
	//c0:fn Sym.WebkitCookieManagerAddCookie
	WebkitCookieManagerAddCookie(cookieManager uintptr, cookie uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.WebkitCookieManagerAddCookieFinish
	WebkitCookieManagerAddCookieFinish(cookieManager uintptr, result uintptr, errorArg uintptr) int32
	//c0:fn Sym.WebkitCookieManagerGetAllCookies
	WebkitCookieManagerGetAllCookies(cookieManager uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.WebkitCookieManagerGetAllCookiesFinish
	WebkitCookieManagerGetAllCookiesFinish(cookieManager uintptr, result uintptr, errorArg uintptr) uintptr
	//c0:fn Sym.WebkitCookieManagerSetPersistentStorage
	WebkitCookieManagerSetPersistentStorage(cookieManager uintptr, filename *byte, storage int32)
	//c0:fn Sym.WebkitDownloadCancel
	WebkitDownloadCancel(download uintptr)
	//c0:fn Sym.WebkitDownloadGetDestination
	WebkitDownloadGetDestination(download uintptr) uintptr
	//c0:fn Sym.WebkitDownloadGetReceivedDataLength
	WebkitDownloadGetReceivedDataLength(download uintptr) uint64
	//c0:fn Sym.WebkitDownloadGetRequest
	WebkitDownloadGetRequest(download uintptr) uintptr
	//c0:fn Sym.WebkitDownloadGetWebView
	WebkitDownloadGetWebView(download uintptr) uintptr
	//c0:fn Sym.WebkitDownloadSetDestination
	WebkitDownloadSetDestination(download uintptr, destination *byte)
	//c0:fn Sym.WebkitNavigationActionGetNavigationType
	WebkitNavigationActionGetNavigationType(navigation uintptr) uint32
	//c0:fn Sym.WebkitNavigationActionGetRequest
	WebkitNavigationActionGetRequest(navigation uintptr) uintptr
	//c0:fn Sym.WebkitNavigationActionIsUserGesture
	WebkitNavigationActionIsUserGesture(navigation uintptr) int32
	//c0:fn Sym.WebkitNavigationPolicyDecisionGetNavigationAction
	WebkitNavigationPolicyDecisionGetNavigationAction(decision uintptr) uintptr
	//c0:fn Sym.WebkitNetworkErrorQuark
	WebkitNetworkErrorQuark() uint32
	//c0:fn Sym.WebkitNetworkProxySettingsFree
	WebkitNetworkProxySettingsFree(proxySettings uintptr)
	//c0:fn Sym.WebkitNetworkProxySettingsNew
	WebkitNetworkProxySettingsNew(defaultProxyUri *byte, ignoreHosts uintptr) uintptr
	//c0:fn Sym.WebkitNetworkSessionGetCookieManager
	WebkitNetworkSessionGetCookieManager(session uintptr) uintptr
	//c0:fn Sym.WebkitNetworkSessionGetWebsiteDataManager
	WebkitNetworkSessionGetWebsiteDataManager(session uintptr) uintptr
	//c0:fn Sym.WebkitNetworkSessionNew
	WebkitNetworkSessionNew(dataDirectory *byte, cacheDirectory *byte) uintptr
	//c0:fn Sym.WebkitNetworkSessionNewEphemeral
	WebkitNetworkSessionNewEphemeral() uintptr
	//c0:fn Sym.WebkitNetworkSessionSetProxySettings
	WebkitNetworkSessionSetProxySettings(session uintptr, proxyMode int32, proxySettings uintptr)
	//c0:fn Sym.WebkitPermissionRequestAllow
	WebkitPermissionRequestAllow(request uintptr)
	//c0:fn Sym.WebkitPermissionRequestDeny
	WebkitPermissionRequestDeny(request uintptr)
	//c0:fn Sym.WebkitPolicyDecisionIgnore
	WebkitPolicyDecisionIgnore(decision uintptr)
	//c0:fn Sym.WebkitPolicyErrorQuark
	WebkitPolicyErrorQuark() uint32
	//c0:fn Sym.WebkitResponsePolicyDecisionGetRequest
	WebkitResponsePolicyDecisionGetRequest(decision uintptr) uintptr
	//c0:fn Sym.WebkitResponsePolicyDecisionIsMainFrameMainResource
	WebkitResponsePolicyDecisionIsMainFrameMainResource(decision uintptr) int32
	//c0:fn Sym.WebkitSecurityManagerRegisterUriSchemeAsCorsEnabled
	WebkitSecurityManagerRegisterUriSchemeAsCorsEnabled(securityManager uintptr, scheme *byte)
	//c0:fn Sym.WebkitSettingsGetUserAgent
	WebkitSettingsGetUserAgent(settings uintptr) uintptr
	//c0:fn Sym.WebkitSettingsSetEnableBackForwardNavigationGestures
	WebkitSettingsSetEnableBackForwardNavigationGestures(settings uintptr, enabled int32)
	//c0:fn Sym.WebkitSettingsSetEnableJavascriptMarkup
	WebkitSettingsSetEnableJavascriptMarkup(settings uintptr, enabled int32)
	//c0:fn Sym.WebkitSettingsSetEnableMediaStream
	WebkitSettingsSetEnableMediaStream(settings uintptr, enabled int32)
	//c0:fn Sym.WebkitSettingsSetUserAgent
	WebkitSettingsSetUserAgent(settings uintptr, userAgent *byte)
	//c0:fn Sym.WebkitUriRequestGetHttpHeaders
	WebkitUriRequestGetHttpHeaders(request uintptr) uintptr
	//c0:fn Sym.WebkitUriRequestGetUri
	WebkitUriRequestGetUri(request uintptr) uintptr
	//c0:fn Sym.WebkitUriRequestNew
	WebkitUriRequestNew(uri *byte) uintptr
	//c0:fn Sym.WebkitUriSchemeRequestFinishError
	WebkitUriSchemeRequestFinishError(request uintptr, errorArg uintptr)
	//c0:fn Sym.WebkitUriSchemeRequestFinishWithResponse
	WebkitUriSchemeRequestFinishWithResponse(request uintptr, response uintptr)
	//c0:fn Sym.WebkitUriSchemeRequestGetHttpHeaders
	WebkitUriSchemeRequestGetHttpHeaders(request uintptr) uintptr
	//c0:fn Sym.WebkitUriSchemeRequestGetHttpMethod
	WebkitUriSchemeRequestGetHttpMethod(request uintptr) uintptr
	//c0:fn Sym.WebkitUriSchemeRequestGetUri
	WebkitUriSchemeRequestGetUri(request uintptr) uintptr
	//c0:fn Sym.WebkitUriSchemeRequestGetWebView
	WebkitUriSchemeRequestGetWebView(request uintptr) uintptr
	//c0:fn Sym.WebkitUriSchemeResponseNew
	WebkitUriSchemeResponseNew(inputStream uintptr, streamLength int64) uintptr
	//c0:fn Sym.WebkitUriSchemeResponseSetContentType
	WebkitUriSchemeResponseSetContentType(response uintptr, contentType *byte)
	//c0:fn Sym.WebkitUriSchemeResponseSetHttpHeaders
	WebkitUriSchemeResponseSetHttpHeaders(response uintptr, headers uintptr)
	//c0:fn Sym.WebkitUriSchemeResponseSetStatus
	WebkitUriSchemeResponseSetStatus(response uintptr, statusCode int32, reasonPhrase *byte)
	//c0:fn Sym.WebkitUserContentFilterStoreNew
	WebkitUserContentFilterStoreNew(storagePath *byte) uintptr
	//c0:fn Sym.WebkitUserContentFilterStoreRemove
	WebkitUserContentFilterStoreRemove(store uintptr, identifier *byte, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.WebkitUserContentFilterStoreSave
	WebkitUserContentFilterStoreSave(store uintptr, identifier *byte, source uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.WebkitUserContentFilterStoreSaveFinish
	WebkitUserContentFilterStoreSaveFinish(store uintptr, result uintptr, errorArg uintptr) uintptr
	//c0:fn Sym.WebkitUserContentFilterUnref
	WebkitUserContentFilterUnref(userContentFilter uintptr)
	//c0:fn Sym.WebkitUserContentManagerAddFilter
	WebkitUserContentManagerAddFilter(manager uintptr, filter uintptr)
	//c0:fn Sym.WebkitUserContentManagerAddScript
	WebkitUserContentManagerAddScript(manager uintptr, script uintptr)
	//c0:fn Sym.WebkitUserContentManagerAddStyleSheet
	WebkitUserContentManagerAddStyleSheet(manager uintptr, stylesheet uintptr)
	//c0:fn Sym.WebkitUserContentManagerRegisterScriptMessageHandler
	WebkitUserContentManagerRegisterScriptMessageHandler(manager uintptr, name *byte, worldName *byte) int32
	//c0:fn Sym.WebkitUserContentManagerRemoveAllScripts
	WebkitUserContentManagerRemoveAllScripts(manager uintptr)
	//c0:fn Sym.WebkitUserContentManagerRemoveAllStyleSheets
	WebkitUserContentManagerRemoveAllStyleSheets(manager uintptr)
	//c0:fn Sym.WebkitUserContentManagerUnregisterScriptMessageHandler
	WebkitUserContentManagerUnregisterScriptMessageHandler(manager uintptr, name *byte, worldName *byte)
	//c0:fn Sym.WebkitUserMediaPermissionIsForAudioDevice
	WebkitUserMediaPermissionIsForAudioDevice(request uintptr) int32
	//c0:fn Sym.WebkitUserMediaPermissionIsForDisplayDevice
	WebkitUserMediaPermissionIsForDisplayDevice(request uintptr) int32
	//c0:fn Sym.WebkitUserMediaPermissionIsForVideoDevice
	WebkitUserMediaPermissionIsForVideoDevice(request uintptr) int32
	//c0:fn Sym.WebkitUserMediaPermissionRequestGetType
	WebkitUserMediaPermissionRequestGetType() uintptr
	//c0:fn Sym.WebkitUserScriptNew
	WebkitUserScriptNew(source *byte, injectedFrames int32, injectionTime int32, allowList uintptr, blockList uintptr) uintptr
	//c0:fn Sym.WebkitUserScriptUnref
	WebkitUserScriptUnref(userScript uintptr)
	//c0:fn Sym.WebkitUserStyleSheetNew
	WebkitUserStyleSheetNew(source *byte, injectedFrames int32, level int32, allowList uintptr, blockList uintptr) uintptr
	//c0:fn Sym.WebkitUserStyleSheetUnref
	WebkitUserStyleSheetUnref(userStyleSheet uintptr)
	//c0:fn Sym.WebkitWebContextGetSecurityManager
	WebkitWebContextGetSecurityManager(context uintptr) uintptr
	//c0:fn Sym.WebkitWebContextRegisterUriScheme
	WebkitWebContextRegisterUriScheme(context uintptr, scheme *byte, callback uintptr, userData uintptr, userDataDestroyFunc uintptr)
	//c0:fn Sym.WebkitWebViewCanGoBack
	WebkitWebViewCanGoBack(webView uintptr) int32
	//c0:fn Sym.WebkitWebViewCanGoForward
	WebkitWebViewCanGoForward(webView uintptr) int32
	//c0:fn Sym.WebkitWebViewEvaluateJavascript
	WebkitWebViewEvaluateJavascript(webView uintptr, script *byte, length int, worldName *byte, sourceUri *byte, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.WebkitWebViewEvaluateJavascriptFinish
	WebkitWebViewEvaluateJavascriptFinish(webView uintptr, result uintptr, errorArg uintptr) uintptr
	//c0:fn Sym.WebkitWebViewExecuteEditingCommand
	WebkitWebViewExecuteEditingCommand(webView uintptr, command *byte)
	//c0:fn Sym.WebkitWebViewExecuteEditingCommandWithArgument
	WebkitWebViewExecuteEditingCommandWithArgument(webView uintptr, command *byte, argument *byte)
	//c0:fn Sym.WebkitWebViewGetBackForwardList
	WebkitWebViewGetBackForwardList(webView uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetBackgroundColor
	WebkitWebViewGetBackgroundColor(webView uintptr, rgba *[4]float32)
	//c0:fn Sym.WebkitWebViewGetContext
	WebkitWebViewGetContext(webView uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetIsMuted
	WebkitWebViewGetIsMuted(webView uintptr) int32
	//c0:fn Sym.WebkitWebViewGetMainResource
	WebkitWebViewGetMainResource(webView uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetSettings
	WebkitWebViewGetSettings(webView uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetSnapshot
	WebkitWebViewGetSnapshot(webView uintptr, region int32, options int32, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.WebkitWebViewGetSnapshotFinish
	WebkitWebViewGetSnapshotFinish(webView uintptr, result uintptr, errorArg uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetTitle
	WebkitWebViewGetTitle(webView uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetType
	WebkitWebViewGetType() uintptr
	//c0:fn Sym.WebkitWebViewGetUri
	WebkitWebViewGetUri(webView uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetUserContentManager
	WebkitWebViewGetUserContentManager(webView uintptr) uintptr
	//c0:fn Sym.WebkitWebViewGetZoomLevel
	WebkitWebViewGetZoomLevel(webView uintptr) float64
	//c0:fn Sym.WebkitWebViewGoBack
	WebkitWebViewGoBack(webView uintptr)
	//c0:fn Sym.WebkitWebViewGoForward
	WebkitWebViewGoForward(webView uintptr)
	//c0:fn Sym.WebkitWebViewGoToBackForwardListItem
	WebkitWebViewGoToBackForwardListItem(webView uintptr, listItem uintptr)
	//c0:fn Sym.WebkitWebViewIsLoading
	WebkitWebViewIsLoading(webView uintptr) int32
	//c0:fn Sym.WebkitWebViewLoadHtml
	WebkitWebViewLoadHtml(webView uintptr, content *byte, baseUri *byte)
	//c0:fn Sym.WebkitWebViewLoadRequest
	WebkitWebViewLoadRequest(webView uintptr, request uintptr)
	//c0:fn Sym.WebkitWebViewLoadUri
	WebkitWebViewLoadUri(webView uintptr, uri *byte)
	//c0:fn Sym.WebkitWebViewReload
	WebkitWebViewReload(webView uintptr)
	//c0:fn Sym.WebkitWebViewSetBackgroundColor
	WebkitWebViewSetBackgroundColor(webView uintptr, rgba *[4]float32)
	//c0:fn Sym.WebkitWebViewSetIsMuted
	WebkitWebViewSetIsMuted(webView uintptr, muted int32)
	//c0:fn Sym.WebkitWebViewStopLoading
	WebkitWebViewStopLoading(webView uintptr)
	//c0:fn Sym.WebkitWebViewTerminateWebProcess
	WebkitWebViewTerminateWebProcess(webView uintptr)
	//c0:fn Sym.WebkitWebsiteDataManagerClear
	WebkitWebsiteDataManagerClear(manager uintptr, types uint32, timespan int64, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.WebkitWebsiteDataManagerClearFinish
	WebkitWebsiteDataManagerClearFinish(manager uintptr, result uintptr, errorArg uintptr) int32
}
