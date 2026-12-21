//go:build linux && !android

package ffi

import "unsafe"

// gtkSymbols holds the addresses of GTK's functions.
type gtkSymbols struct {
	GtkAccessibleAnnounce                     uintptr // gtk_accessible_announce
	GtkAccessibleGetAccessibleRole            uintptr // gtk_accessible_get_accessible_role
	GtkAccessibleGetType                      uintptr // gtk_accessible_get_type
	GtkAccessibleListGetType                  uintptr // gtk_accessible_list_get_type
	GtkAccessibleListNewFromList              uintptr // gtk_accessible_list_new_from_list
	GtkAccessiblePropertyGetType              uintptr // gtk_accessible_property_get_type
	GtkAccessibleRangeGetType                 uintptr // gtk_accessible_range_get_type
	GtkAccessibleRelationGetType              uintptr // gtk_accessible_relation_get_type
	GtkAccessibleResetProperty                uintptr // gtk_accessible_reset_property
	GtkAccessibleResetRelation                uintptr // gtk_accessible_reset_relation
	GtkAccessibleResetState                   uintptr // gtk_accessible_reset_state
	GtkAccessibleRoleGetType                  uintptr // gtk_accessible_role_get_type
	GtkAccessibleStateGetType                 uintptr // gtk_accessible_state_get_type
	GtkAccessibleTextUpdateCaretPosition      uintptr // gtk_accessible_text_update_caret_position
	GtkAccessibleTextUpdateContents           uintptr // gtk_accessible_text_update_contents
	GtkAccessibleTextUpdateSelectionBound     uintptr // gtk_accessible_text_update_selection_bound
	GtkAccessibleTristateGetType              uintptr // gtk_accessible_tristate_get_type
	GtkAccessibleUpdatePropertyValue          uintptr // gtk_accessible_update_property_value
	GtkAccessibleUpdateRelationValue          uintptr // gtk_accessible_update_relation_value
	GtkAccessibleUpdateStateValue             uintptr // gtk_accessible_update_state_value
	GtkAdjustmentGetLower                     uintptr // gtk_adjustment_get_lower
	GtkAdjustmentGetPageSize                  uintptr // gtk_adjustment_get_page_size
	GtkAdjustmentGetUpper                     uintptr // gtk_adjustment_get_upper
	GtkAdjustmentGetValue                     uintptr // gtk_adjustment_get_value
	GtkAdjustmentSetValue                     uintptr // gtk_adjustment_set_value
	GtkAlertDialogChoose                      uintptr // gtk_alert_dialog_choose
	GtkAlertDialogChooseFinish                uintptr // gtk_alert_dialog_choose_finish
	GtkAlertDialogNew                         uintptr // gtk_alert_dialog_new
	GtkAlertDialogSetButtons                  uintptr // gtk_alert_dialog_set_buttons
	GtkAlertDialogSetCancelButton             uintptr // gtk_alert_dialog_set_cancel_button
	GtkAlertDialogSetDefaultButton            uintptr // gtk_alert_dialog_set_default_button
	GtkAlertDialogSetDetail                   uintptr // gtk_alert_dialog_set_detail
	GtkAlertDialogSetMessage                  uintptr // gtk_alert_dialog_set_message
	GtkBoxAppend                              uintptr // gtk_box_append
	GtkBoxNew                                 uintptr // gtk_box_new
	GtkBoxPrepend                             uintptr // gtk_box_prepend
	GtkBoxRemove                              uintptr // gtk_box_remove
	GtkButtonGetChild                         uintptr // gtk_button_get_child
	GtkButtonGetIconName                      uintptr // gtk_button_get_icon_name
	GtkButtonGetLabel                         uintptr // gtk_button_get_label
	GtkButtonGetType                          uintptr // gtk_button_get_type
	GtkButtonNewWithLabel                     uintptr // gtk_button_new_with_label
	GtkCssProviderLoadFromString              uintptr // gtk_css_provider_load_from_string
	GtkCssProviderNew                         uintptr // gtk_css_provider_new
	GtkCssProviderToString                    uintptr // gtk_css_provider_to_string
	GtkDialogAddButton                        uintptr // gtk_dialog_add_button
	GtkDialogErrorQuark                       uintptr // gtk_dialog_error_quark
	GtkDialogGetContentArea                   uintptr // gtk_dialog_get_content_area
	GtkDialogResponse                         uintptr // gtk_dialog_response
	GtkDragIconSetFromPaintable               uintptr // gtk_drag_icon_set_from_paintable
	GtkDragSourceGetActions                   uintptr // gtk_drag_source_get_actions
	GtkDragSourceNew                          uintptr // gtk_drag_source_new
	GtkDragSourceSetActions                   uintptr // gtk_drag_source_set_actions
	GtkDropTargetAsyncNew                     uintptr // gtk_drop_target_async_new
	GtkDropTargetNew                          uintptr // gtk_drop_target_new
	GtkDropTargetSetGtypes                    uintptr // gtk_drop_target_set_gtypes
	GtkEditableDeleteSelection                uintptr // gtk_editable_delete_selection
	GtkEditableGetDelegate                    uintptr // gtk_editable_get_delegate
	GtkEditableGetPosition                    uintptr // gtk_editable_get_position
	GtkEditableGetSelectionBounds             uintptr // gtk_editable_get_selection_bounds
	GtkEditableGetText                        uintptr // gtk_editable_get_text
	GtkEditableInsertText                     uintptr // gtk_editable_insert_text
	GtkEditableSelectRegion                   uintptr // gtk_editable_select_region
	GtkEditableSetEditable                    uintptr // gtk_editable_set_editable
	GtkEditableSetPosition                    uintptr // gtk_editable_set_position
	GtkEditableSetText                        uintptr // gtk_editable_set_text
	GtkEntryGrabFocusWithoutSelecting         uintptr // gtk_entry_grab_focus_without_selecting
	GtkEntryNew                               uintptr // gtk_entry_new
	GtkEntrySetAlignment                      uintptr // gtk_entry_set_alignment
	GtkEntrySetAttributes                     uintptr // gtk_entry_set_attributes
	GtkEntrySetInputHints                     uintptr // gtk_entry_set_input_hints
	GtkEntrySetInputPurpose                   uintptr // gtk_entry_set_input_purpose
	GtkEntrySetPlaceholderText                uintptr // gtk_entry_set_placeholder_text
	GtkEntrySetVisibility                     uintptr // gtk_entry_set_visibility
	GtkEventControllerFocusNew                uintptr // gtk_event_controller_focus_new
	GtkEventControllerGetCurrentEvent         uintptr // gtk_event_controller_get_current_event
	GtkEventControllerGetCurrentEventState    uintptr // gtk_event_controller_get_current_event_state
	GtkEventControllerKeyGetImContext         uintptr // gtk_event_controller_key_get_im_context
	GtkEventControllerKeyGetType              uintptr // gtk_event_controller_key_get_type
	GtkEventControllerKeyNew                  uintptr // gtk_event_controller_key_new
	GtkEventControllerLegacyNew               uintptr // gtk_event_controller_legacy_new
	GtkEventControllerMotionNew               uintptr // gtk_event_controller_motion_new
	GtkEventControllerScrollGetUnit           uintptr // gtk_event_controller_scroll_get_unit
	GtkEventControllerScrollNew               uintptr // gtk_event_controller_scroll_new
	GtkEventControllerScrollSetFlags          uintptr // gtk_event_controller_scroll_set_flags
	GtkEventControllerSetPropagationPhase     uintptr // gtk_event_controller_set_propagation_phase
	GtkFileChooserDialogNew                   uintptr // gtk_file_chooser_dialog_new
	GtkFileChooserGetAction                   uintptr // gtk_file_chooser_get_action
	GtkFileChooserGetCurrentFolder            uintptr // gtk_file_chooser_get_current_folder
	GtkFileChooserGetFile                     uintptr // gtk_file_chooser_get_file
	GtkFileChooserSetCurrentFolder            uintptr // gtk_file_chooser_set_current_folder
	GtkFileChooserSetCurrentName              uintptr // gtk_file_chooser_set_current_name
	GtkFileChooserSetFile                     uintptr // gtk_file_chooser_set_file
	GtkFileDialogNew                          uintptr // gtk_file_dialog_new
	GtkFileDialogOpen                         uintptr // gtk_file_dialog_open
	GtkFileDialogOpenFinish                   uintptr // gtk_file_dialog_open_finish
	GtkFileDialogOpenMultiple                 uintptr // gtk_file_dialog_open_multiple
	GtkFileDialogOpenMultipleFinish           uintptr // gtk_file_dialog_open_multiple_finish
	GtkFileDialogSave                         uintptr // gtk_file_dialog_save
	GtkFileDialogSaveFinish                   uintptr // gtk_file_dialog_save_finish
	GtkFileDialogSelectFolder                 uintptr // gtk_file_dialog_select_folder
	GtkFileDialogSelectFolderFinish           uintptr // gtk_file_dialog_select_folder_finish
	GtkFileDialogSelectMultipleFolders        uintptr // gtk_file_dialog_select_multiple_folders
	GtkFileDialogSelectMultipleFoldersFinish  uintptr // gtk_file_dialog_select_multiple_folders_finish
	GtkFileDialogSetAcceptLabel               uintptr // gtk_file_dialog_set_accept_label
	GtkFileDialogSetDefaultFilter             uintptr // gtk_file_dialog_set_default_filter
	GtkFileDialogSetInitialFolder             uintptr // gtk_file_dialog_set_initial_folder
	GtkFileDialogSetInitialName               uintptr // gtk_file_dialog_set_initial_name
	GtkFileDialogSetModal                     uintptr // gtk_file_dialog_set_modal
	GtkFileDialogSetTitle                     uintptr // gtk_file_dialog_set_title
	GtkFileFilterAddMimeType                  uintptr // gtk_file_filter_add_mime_type
	GtkFileFilterAddSuffix                    uintptr // gtk_file_filter_add_suffix
	GtkFileFilterNew                          uintptr // gtk_file_filter_new
	GtkFileFilterSetName                      uintptr // gtk_file_filter_set_name
	GtkFileLauncherLaunch                     uintptr // gtk_file_launcher_launch
	GtkFileLauncherLaunchFinish               uintptr // gtk_file_launcher_launch_finish
	GtkFileLauncherNew                        uintptr // gtk_file_launcher_new
	GtkFileLauncherOpenContainingFolder       uintptr // gtk_file_launcher_open_containing_folder
	GtkFileLauncherOpenContainingFolderFinish uintptr // gtk_file_launcher_open_containing_folder_finish
	GtkGestureClickNew                        uintptr // gtk_gesture_click_new
	GtkGestureDragNew                         uintptr // gtk_gesture_drag_new
	GtkGestureGetBoundingBoxCenter            uintptr // gtk_gesture_get_bounding_box_center
	GtkGestureGetDevice                       uintptr // gtk_gesture_get_device
	GtkGestureRotateNew                       uintptr // gtk_gesture_rotate_new
	GtkGestureSetState                        uintptr // gtk_gesture_set_state
	GtkGestureSingleGetCurrentButton          uintptr // gtk_gesture_single_get_current_button
	GtkGestureSingleSetButton                 uintptr // gtk_gesture_single_set_button
	GtkGestureZoomNew                         uintptr // gtk_gesture_zoom_new
	GtkGetMinorVersion                        uintptr // gtk_get_minor_version
	GtkGlAreaGetContext                       uintptr // gtk_gl_area_get_context
	GtkGlAreaGetError                         uintptr // gtk_gl_area_get_error
	GtkGlAreaMakeCurrent                      uintptr // gtk_gl_area_make_current
	GtkGlAreaNew                              uintptr // gtk_gl_area_new
	GtkGlAreaQueueRender                      uintptr // gtk_gl_area_queue_render
	GtkGlAreaSetAllowedApis                   uintptr // gtk_gl_area_set_allowed_apis
	GtkGlAreaSetAutoRender                    uintptr // gtk_gl_area_set_auto_render
	GtkGlAreaSetHasDepthBuffer                uintptr // gtk_gl_area_set_has_depth_buffer
	GtkGlAreaSetHasStencilBuffer              uintptr // gtk_gl_area_set_has_stencil_buffer
	GtkHeaderBarGetDecorationLayout           uintptr // gtk_header_bar_get_decoration_layout
	GtkHeaderBarNew                           uintptr // gtk_header_bar_new
	GtkHeaderBarSetDecorationLayout           uintptr // gtk_header_bar_set_decoration_layout
	GtkIconPaintableGetIconName               uintptr // gtk_icon_paintable_get_icon_name
	GtkIconThemeGetForDisplay                 uintptr // gtk_icon_theme_get_for_display
	GtkIconThemeGetResourcePath               uintptr // gtk_icon_theme_get_resource_path
	GtkIconThemeGetSearchPath                 uintptr // gtk_icon_theme_get_search_path
	GtkIconThemeLookupIcon                    uintptr // gtk_icon_theme_lookup_icon
	GtkIconThemeSetResourcePath               uintptr // gtk_icon_theme_set_resource_path
	GtkIconThemeSetSearchPath                 uintptr // gtk_icon_theme_set_search_path
	GtkImContextReset                         uintptr // gtk_im_context_reset
	GtkImageGetGicon                          uintptr // gtk_image_get_gicon
	GtkImageGetType                           uintptr // gtk_image_get_type
	GtkInitCheck                              uintptr // gtk_init_check
	GtkLabelGetText                           uintptr // gtk_label_get_text
	GtkLabelGetType                           uintptr // gtk_label_get_type
	GtkLabelGetXalign                         uintptr // gtk_label_get_xalign
	GtkLabelGetYalign                         uintptr // gtk_label_get_yalign
	GtkLabelNew                               uintptr // gtk_label_new
	GtkLabelSetAttributes                     uintptr // gtk_label_set_attributes
	GtkLabelSetEllipsize                      uintptr // gtk_label_set_ellipsize
	GtkLabelSetJustify                        uintptr // gtk_label_set_justify
	GtkLabelSetLines                          uintptr // gtk_label_set_lines
	GtkLabelSetMarkup                         uintptr // gtk_label_set_markup
	GtkLabelSetText                           uintptr // gtk_label_set_text
	GtkLabelSetWrap                           uintptr // gtk_label_set_wrap
	GtkLabelSetXalign                         uintptr // gtk_label_set_xalign
	GtkLabelSetYalign                         uintptr // gtk_label_set_yalign
	GtkLayerInitForWindow                     uintptr // gtk_layer_init_for_window
	GtkLayerIsLayerWindow                     uintptr // gtk_layer_is_layer_window
	GtkLayerIsSupported                       uintptr // gtk_layer_is_supported
	GtkLayerSetAnchor                         uintptr // gtk_layer_set_anchor
	GtkLayerSetExclusiveZone                  uintptr // gtk_layer_set_exclusive_zone
	GtkLayerSetKeyboardMode                   uintptr // gtk_layer_set_keyboard_mode
	GtkLayerSetLayer                          uintptr // gtk_layer_set_layer
	GtkLayerSetMargin                         uintptr // gtk_layer_set_margin
	GtkLayerSetMonitor                        uintptr // gtk_layer_set_monitor
	GtkLayerSetNamespace                      uintptr // gtk_layer_set_namespace
	GtkLayerSetRespectClose                   uintptr // gtk_layer_set_respect_close
	GtkMediaFileClear                         uintptr // gtk_media_file_clear
	GtkMediaFileNewForFile                    uintptr // gtk_media_file_new_for_file
	GtkMediaStreamGerror                      uintptr // gtk_media_stream_gerror
	GtkMediaStreamGetDuration                 uintptr // gtk_media_stream_get_duration
	GtkMediaStreamGetEnded                    uintptr // gtk_media_stream_get_ended
	GtkMediaStreamGetError                    uintptr // gtk_media_stream_get_error
	GtkMediaStreamGetLoop                     uintptr // gtk_media_stream_get_loop
	GtkMediaStreamGetPlaying                  uintptr // gtk_media_stream_get_playing
	GtkMediaStreamGetTimestamp                uintptr // gtk_media_stream_get_timestamp
	GtkMediaStreamGetType                     uintptr // gtk_media_stream_get_type
	GtkMediaStreamHasAudio                    uintptr // gtk_media_stream_has_audio
	GtkMediaStreamHasVideo                    uintptr // gtk_media_stream_has_video
	GtkMediaStreamIsPrepared                  uintptr // gtk_media_stream_is_prepared
	GtkMediaStreamIsSeekable                  uintptr // gtk_media_stream_is_seekable
	GtkMediaStreamIsSeeking                   uintptr // gtk_media_stream_is_seeking
	GtkMediaStreamSeek                        uintptr // gtk_media_stream_seek
	GtkMediaStreamSeekSuccess                 uintptr // gtk_media_stream_seek_success
	GtkMediaStreamSetLoop                     uintptr // gtk_media_stream_set_loop
	GtkMediaStreamSetMuted                    uintptr // gtk_media_stream_set_muted
	GtkMediaStreamSetPlaying                  uintptr // gtk_media_stream_set_playing
	GtkMediaStreamSetVolume                   uintptr // gtk_media_stream_set_volume
	GtkMediaStreamStreamEnded                 uintptr // gtk_media_stream_stream_ended
	GtkMediaStreamStreamPrepared              uintptr // gtk_media_stream_stream_prepared
	GtkMediaStreamUpdate                      uintptr // gtk_media_stream_update
	GtkNativeGetRenderer                      uintptr // gtk_native_get_renderer
	GtkNativeGetSurface                       uintptr // gtk_native_get_surface
	GtkNativeGetSurfaceTransform              uintptr // gtk_native_get_surface_transform
	GtkPictureNew                             uintptr // gtk_picture_new
	GtkPictureSetCanShrink                    uintptr // gtk_picture_set_can_shrink
	GtkPictureSetContentFit                   uintptr // gtk_picture_set_content_fit
	GtkPictureSetPaintable                    uintptr // gtk_picture_set_paintable
	GtkPopoverGetType                         uintptr // gtk_popover_get_type
	GtkPopoverMenuBarNewFromModel             uintptr // gtk_popover_menu_bar_new_from_model
	GtkPopoverMenuNewFromModel                uintptr // gtk_popover_menu_new_from_model
	GtkPopoverMenuNewFromModelFull            uintptr // gtk_popover_menu_new_from_model_full
	GtkPopoverNew                             uintptr // gtk_popover_new
	GtkPopoverPopdown                         uintptr // gtk_popover_popdown
	GtkPopoverPopup                           uintptr // gtk_popover_popup
	GtkPopoverPresent                         uintptr // gtk_popover_present
	GtkPopoverSetAutohide                     uintptr // gtk_popover_set_autohide
	GtkPopoverSetCascadePopdown               uintptr // gtk_popover_set_cascade_popdown
	GtkPopoverSetChild                        uintptr // gtk_popover_set_child
	GtkPopoverSetHasArrow                     uintptr // gtk_popover_set_has_arrow
	GtkPopoverSetOffset                       uintptr // gtk_popover_set_offset
	GtkPopoverSetPointingTo                   uintptr // gtk_popover_set_pointing_to
	GtkPopoverSetPosition                     uintptr // gtk_popover_set_position
	GtkRecentInfoCreateAppInfo                uintptr // gtk_recent_info_create_app_info
	GtkRecentInfoUnref                        uintptr // gtk_recent_info_unref
	GtkRecentManagerAddFull                   uintptr // gtk_recent_manager_add_full
	GtkRecentManagerGetDefault                uintptr // gtk_recent_manager_get_default
	GtkRecentManagerLookupItem                uintptr // gtk_recent_manager_lookup_item
	GtkScrolledWindowGetVadjustment           uintptr // gtk_scrolled_window_get_vadjustment
	GtkScrolledWindowNew                      uintptr // gtk_scrolled_window_new
	GtkScrolledWindowSetChild                 uintptr // gtk_scrolled_window_set_child
	GtkScrolledWindowSetPolicy                uintptr // gtk_scrolled_window_set_policy
	GtkSettingsGetDefault                     uintptr // gtk_settings_get_default
	GtkSettingsResetProperty                  uintptr // gtk_settings_reset_property
	GtkSnapshotAppendBorder                   uintptr // gtk_snapshot_append_border
	GtkSnapshotAppendCairo                    uintptr // gtk_snapshot_append_cairo
	GtkSnapshotAppendColor                    uintptr // gtk_snapshot_append_color
	GtkSnapshotAppendConicGradient            uintptr // gtk_snapshot_append_conic_gradient
	GtkSnapshotAppendFill                     uintptr // gtk_snapshot_append_fill
	GtkSnapshotAppendInsetShadow              uintptr // gtk_snapshot_append_inset_shadow
	GtkSnapshotAppendLayout                   uintptr // gtk_snapshot_append_layout
	GtkSnapshotAppendLinearGradient           uintptr // gtk_snapshot_append_linear_gradient
	GtkSnapshotAppendNode                     uintptr // gtk_snapshot_append_node
	GtkSnapshotAppendOutsetShadow             uintptr // gtk_snapshot_append_outset_shadow
	GtkSnapshotAppendRadialGradient           uintptr // gtk_snapshot_append_radial_gradient
	GtkSnapshotAppendScaledTexture            uintptr // gtk_snapshot_append_scaled_texture
	GtkSnapshotAppendStroke                   uintptr // gtk_snapshot_append_stroke
	GtkSnapshotAppendTexture                  uintptr // gtk_snapshot_append_texture
	GtkSnapshotFreeToNode                     uintptr // gtk_snapshot_free_to_node
	GtkSnapshotNew                            uintptr // gtk_snapshot_new
	GtkSnapshotPop                            uintptr // gtk_snapshot_pop
	GtkSnapshotPushBlend                      uintptr // gtk_snapshot_push_blend
	GtkSnapshotPushBlur                       uintptr // gtk_snapshot_push_blur
	GtkSnapshotPushClip                       uintptr // gtk_snapshot_push_clip
	GtkSnapshotPushColorMatrix                uintptr // gtk_snapshot_push_color_matrix
	GtkSnapshotPushFill                       uintptr // gtk_snapshot_push_fill
	GtkSnapshotPushMask                       uintptr // gtk_snapshot_push_mask
	GtkSnapshotPushOpacity                    uintptr // gtk_snapshot_push_opacity
	GtkSnapshotPushRoundedClip                uintptr // gtk_snapshot_push_rounded_clip
	GtkSnapshotPushShadow                     uintptr // gtk_snapshot_push_shadow
	GtkSnapshotRestore                        uintptr // gtk_snapshot_restore
	GtkSnapshotSave                           uintptr // gtk_snapshot_save
	GtkSnapshotScale                          uintptr // gtk_snapshot_scale
	GtkSnapshotTransform                      uintptr // gtk_snapshot_transform
	GtkSnapshotTranslate                      uintptr // gtk_snapshot_translate
	GtkStyleContextAddProvider                uintptr // gtk_style_context_add_provider
	GtkStyleContextAddProviderForDisplay      uintptr // gtk_style_context_add_provider_for_display
	GtkStyleContextLookupColor                uintptr // gtk_style_context_lookup_color
	GtkStyleContextRemoveProviderForDisplay   uintptr // gtk_style_context_remove_provider_for_display
	GtkSwitchNew                              uintptr // gtk_switch_new
	GtkSymbolicPaintableSnapshotSymbolic      uintptr // gtk_symbolic_paintable_snapshot_symbolic
	GtkTextBufferApplyTag                     uintptr // gtk_text_buffer_apply_tag
	GtkTextBufferBeginUserAction              uintptr // gtk_text_buffer_begin_user_action
	GtkTextBufferDelete                       uintptr // gtk_text_buffer_delete
	GtkTextBufferDeleteSelection              uintptr // gtk_text_buffer_delete_selection
	GtkTextBufferEndUserAction                uintptr // gtk_text_buffer_end_user_action
	GtkTextBufferGetBounds                    uintptr // gtk_text_buffer_get_bounds
	GtkTextBufferGetCanRedo                   uintptr // gtk_text_buffer_get_can_redo
	GtkTextBufferGetCanUndo                   uintptr // gtk_text_buffer_get_can_undo
	GtkTextBufferGetInsert                    uintptr // gtk_text_buffer_get_insert
	GtkTextBufferGetIterAtOffset              uintptr // gtk_text_buffer_get_iter_at_offset
	GtkTextBufferGetSelectionBounds           uintptr // gtk_text_buffer_get_selection_bounds
	GtkTextBufferGetTagTable                  uintptr // gtk_text_buffer_get_tag_table
	GtkTextBufferGetText                      uintptr // gtk_text_buffer_get_text
	GtkTextBufferInsert                       uintptr // gtk_text_buffer_insert
	GtkTextBufferInsertAtCursor               uintptr // gtk_text_buffer_insert_at_cursor
	GtkTextBufferRemoveTag                    uintptr // gtk_text_buffer_remove_tag
	GtkTextBufferSelectRange                  uintptr // gtk_text_buffer_select_range
	GtkTextBufferSetText                      uintptr // gtk_text_buffer_set_text
	GtkTextBufferUndo                         uintptr // gtk_text_buffer_undo
	GtkTextComputeCursorExtents               uintptr // gtk_text_compute_cursor_extents
	GtkTextIterGetOffset                      uintptr // gtk_text_iter_get_offset
	GtkTextTagNew                             uintptr // gtk_text_tag_new
	GtkTextTagTableAdd                        uintptr // gtk_text_tag_table_add
	GtkTextViewBufferToWindowCoords           uintptr // gtk_text_view_buffer_to_window_coords
	GtkTextViewGetBuffer                      uintptr // gtk_text_view_get_buffer
	GtkTextViewGetCursorLocations             uintptr // gtk_text_view_get_cursor_locations
	GtkTextViewGetJustification               uintptr // gtk_text_view_get_justification
	GtkTextViewGetLineYrange                  uintptr // gtk_text_view_get_line_yrange
	GtkTextViewNew                            uintptr // gtk_text_view_new
	GtkTextViewResetImContext                 uintptr // gtk_text_view_reset_im_context
	GtkTextViewScrollMarkOnscreen             uintptr // gtk_text_view_scroll_mark_onscreen
	GtkTextViewSetAcceptsTab                  uintptr // gtk_text_view_set_accepts_tab
	GtkTextViewSetBottomMargin                uintptr // gtk_text_view_set_bottom_margin
	GtkTextViewSetCursorVisible               uintptr // gtk_text_view_set_cursor_visible
	GtkTextViewSetEditable                    uintptr // gtk_text_view_set_editable
	GtkTextViewSetInputHints                  uintptr // gtk_text_view_set_input_hints
	GtkTextViewSetInputPurpose                uintptr // gtk_text_view_set_input_purpose
	GtkTextViewSetJustification               uintptr // gtk_text_view_set_justification
	GtkTextViewSetLeftMargin                  uintptr // gtk_text_view_set_left_margin
	GtkTextViewSetRightMargin                 uintptr // gtk_text_view_set_right_margin
	GtkTextViewSetTopMargin                   uintptr // gtk_text_view_set_top_margin
	GtkTextViewSetWrapMode                    uintptr // gtk_text_view_set_wrap_mode
	GtkToggleButtonGetActive                  uintptr // gtk_toggle_button_get_active
	GtkUriLauncherLaunch                      uintptr // gtk_uri_launcher_launch
	GtkUriLauncherLaunchFinish                uintptr // gtk_uri_launcher_launch_finish
	GtkUriLauncherNew                         uintptr // gtk_uri_launcher_new
	GtkVideoNew                               uintptr // gtk_video_new
	GtkVideoSetAutoplay                       uintptr // gtk_video_set_autoplay
	GtkVideoSetLoop                           uintptr // gtk_video_set_loop
	GtkVideoSetMediaStream                    uintptr // gtk_video_set_media_stream
	GtkWidgetActionSetEnabled                 uintptr // gtk_widget_action_set_enabled
	GtkWidgetActivate                         uintptr // gtk_widget_activate
	GtkWidgetActivateAction                   uintptr // gtk_widget_activate_action
	GtkWidgetAddController                    uintptr // gtk_widget_add_controller
	GtkWidgetAddCssClass                      uintptr // gtk_widget_add_css_class
	GtkWidgetAddTickCallback                  uintptr // gtk_widget_add_tick_callback
	GtkWidgetAllocate                         uintptr // gtk_widget_allocate
	GtkWidgetComputeBounds                    uintptr // gtk_widget_compute_bounds
	GtkWidgetComputePoint                     uintptr // gtk_widget_compute_point
	GtkWidgetGetCanTarget                     uintptr // gtk_widget_get_can_target
	GtkWidgetGetChildVisible                  uintptr // gtk_widget_get_child_visible
	GtkWidgetGetClipboard                     uintptr // gtk_widget_get_clipboard
	GtkWidgetGetColor                         uintptr // gtk_widget_get_color
	GtkWidgetGetCssName                       uintptr // gtk_widget_get_css_name
	GtkWidgetGetCursor                        uintptr // gtk_widget_get_cursor
	GtkWidgetGetDefaultDirection              uintptr // gtk_widget_get_default_direction
	GtkWidgetGetDirection                     uintptr // gtk_widget_get_direction
	GtkWidgetGetDisplay                       uintptr // gtk_widget_get_display
	GtkWidgetGetFirstChild                    uintptr // gtk_widget_get_first_child
	GtkWidgetGetFocusable                     uintptr // gtk_widget_get_focusable
	GtkWidgetGetFrameClock                    uintptr // gtk_widget_get_frame_clock
	GtkWidgetGetHeight                        uintptr // gtk_widget_get_height
	GtkWidgetGetMapped                        uintptr // gtk_widget_get_mapped
	GtkWidgetGetNative                        uintptr // gtk_widget_get_native
	GtkWidgetGetNextSibling                   uintptr // gtk_widget_get_next_sibling
	GtkWidgetGetParent                        uintptr // gtk_widget_get_parent
	GtkWidgetGetPreferredSize                 uintptr // gtk_widget_get_preferred_size
	GtkWidgetGetRealized                      uintptr // gtk_widget_get_realized
	GtkWidgetGetRoot                          uintptr // gtk_widget_get_root
	GtkWidgetGetScaleFactor                   uintptr // gtk_widget_get_scale_factor
	GtkWidgetGetSensitive                     uintptr // gtk_widget_get_sensitive
	GtkWidgetGetStyleContext                  uintptr // gtk_widget_get_style_context
	GtkWidgetGetType                          uintptr // gtk_widget_get_type
	GtkWidgetGetVisible                       uintptr // gtk_widget_get_visible
	GtkWidgetGetWidth                         uintptr // gtk_widget_get_width
	GtkWidgetGrabFocus                        uintptr // gtk_widget_grab_focus
	GtkWidgetHasCssClass                      uintptr // gtk_widget_has_css_class
	GtkWidgetHasFocus                         uintptr // gtk_widget_has_focus
	GtkWidgetInsertActionGroup                uintptr // gtk_widget_insert_action_group
	GtkWidgetInsertBefore                     uintptr // gtk_widget_insert_before
	GtkWidgetMap                              uintptr // gtk_widget_map
	GtkWidgetMeasure                          uintptr // gtk_widget_measure
	GtkWidgetObserveControllers               uintptr // gtk_widget_observe_controllers
	GtkWidgetPaintableNew                     uintptr // gtk_widget_paintable_new
	GtkWidgetPick                             uintptr // gtk_widget_pick
	GtkWidgetQueueAllocate                    uintptr // gtk_widget_queue_allocate
	GtkWidgetQueueDraw                        uintptr // gtk_widget_queue_draw
	GtkWidgetQueueResize                      uintptr // gtk_widget_queue_resize
	GtkWidgetRealize                          uintptr // gtk_widget_realize
	GtkWidgetRemoveController                 uintptr // gtk_widget_remove_controller
	GtkWidgetRemoveCssClass                   uintptr // gtk_widget_remove_css_class
	GtkWidgetRemoveTickCallback               uintptr // gtk_widget_remove_tick_callback
	GtkWidgetSetCanFocus                      uintptr // gtk_widget_set_can_focus
	GtkWidgetSetCanTarget                     uintptr // gtk_widget_set_can_target
	GtkWidgetSetChildVisible                  uintptr // gtk_widget_set_child_visible
	GtkWidgetSetCursor                        uintptr // gtk_widget_set_cursor
	GtkWidgetSetCursorFromName                uintptr // gtk_widget_set_cursor_from_name
	GtkWidgetSetDefaultDirection              uintptr // gtk_widget_set_default_direction
	GtkWidgetSetDirection                     uintptr // gtk_widget_set_direction
	GtkWidgetSetFocusable                     uintptr // gtk_widget_set_focusable
	GtkWidgetSetHalign                        uintptr // gtk_widget_set_halign
	GtkWidgetSetHexpand                       uintptr // gtk_widget_set_hexpand
	GtkWidgetSetMarginBottom                  uintptr // gtk_widget_set_margin_bottom
	GtkWidgetSetMarginEnd                     uintptr // gtk_widget_set_margin_end
	GtkWidgetSetMarginStart                   uintptr // gtk_widget_set_margin_start
	GtkWidgetSetMarginTop                     uintptr // gtk_widget_set_margin_top
	GtkWidgetSetName                          uintptr // gtk_widget_set_name
	GtkWidgetSetOverflow                      uintptr // gtk_widget_set_overflow
	GtkWidgetSetParent                        uintptr // gtk_widget_set_parent
	GtkWidgetSetSensitive                     uintptr // gtk_widget_set_sensitive
	GtkWidgetSetSizeRequest                   uintptr // gtk_widget_set_size_request
	GtkWidgetSetValign                        uintptr // gtk_widget_set_valign
	GtkWidgetSetVexpand                       uintptr // gtk_widget_set_vexpand
	GtkWidgetSetVisible                       uintptr // gtk_widget_set_visible
	GtkWidgetShow                             uintptr // gtk_widget_show
	GtkWidgetSnapshotChild                    uintptr // gtk_widget_snapshot_child
	GtkWidgetUnparent                         uintptr // gtk_widget_unparent
	GtkWidgetUnrealize                        uintptr // gtk_widget_unrealize
	GtkWindowClose                            uintptr // gtk_window_close
	GtkWindowControlsNew                      uintptr // gtk_window_controls_new
	GtkWindowDestroy                          uintptr // gtk_window_destroy
	GtkWindowFullscreen                       uintptr // gtk_window_fullscreen
	GtkWindowFullscreenOnMonitor              uintptr // gtk_window_fullscreen_on_monitor
	GtkWindowGetDecorated                     uintptr // gtk_window_get_decorated
	GtkWindowGetDefaultSize                   uintptr // gtk_window_get_default_size
	GtkWindowGetFocus                         uintptr // gtk_window_get_focus
	GtkWindowGetModal                         uintptr // gtk_window_get_modal
	GtkWindowGetResizable                     uintptr // gtk_window_get_resizable
	GtkWindowGetTitle                         uintptr // gtk_window_get_title
	GtkWindowGetTitlebar                      uintptr // gtk_window_get_titlebar
	GtkWindowGetToplevels                     uintptr // gtk_window_get_toplevels
	GtkWindowGetTransientFor                  uintptr // gtk_window_get_transient_for
	GtkWindowIsActive                         uintptr // gtk_window_is_active
	GtkWindowIsFullscreen                     uintptr // gtk_window_is_fullscreen
	GtkWindowIsMaximized                      uintptr // gtk_window_is_maximized
	GtkWindowMaximize                         uintptr // gtk_window_maximize
	GtkWindowMinimize                         uintptr // gtk_window_minimize
	GtkWindowNew                              uintptr // gtk_window_new
	GtkWindowPresent                          uintptr // gtk_window_present
	GtkWindowSetChild                         uintptr // gtk_window_set_child
	GtkWindowSetDecorated                     uintptr // gtk_window_set_decorated
	GtkWindowSetDefaultSize                   uintptr // gtk_window_set_default_size
	GtkWindowSetFocus                         uintptr // gtk_window_set_focus
	GtkWindowSetModal                         uintptr // gtk_window_set_modal
	GtkWindowSetResizable                     uintptr // gtk_window_set_resizable
	GtkWindowSetTitle                         uintptr // gtk_window_set_title
	GtkWindowSetTitlebar                      uintptr // gtk_window_set_titlebar
	GtkWindowSetTransientFor                  uintptr // gtk_window_set_transient_for
	GtkWindowUnfullscreen                     uintptr // gtk_window_unfullscreen
	GtkWindowUnmaximize                       uintptr // gtk_window_unmaximize
}

// gtkCalls can run Go on the calling goroutine, through signals, vfuncs, main-loop sources or finalizers NSGo implements, or are not shown not to: they reenter.
//
//c0:c
type gtkCalls interface {
	//c0:fn Sym.GtkAccessibleAnnounce
	GtkAccessibleAnnounce(self uintptr, message *byte, priority int32)
	//c0:fn Sym.GtkAccessibleGetAccessibleRole
	GtkAccessibleGetAccessibleRole(self uintptr) int32
	//c0:fn Sym.GtkAccessibleGetType
	GtkAccessibleGetType() uintptr
	//c0:fn Sym.GtkAccessibleListGetType
	GtkAccessibleListGetType() uintptr
	//c0:fn Sym.GtkAccessibleListNewFromList
	GtkAccessibleListNewFromList(list uintptr) uintptr
	//c0:fn Sym.GtkAccessiblePropertyGetType
	GtkAccessiblePropertyGetType() uintptr
	//c0:fn Sym.GtkAccessibleRangeGetType
	GtkAccessibleRangeGetType() uintptr
	//c0:fn Sym.GtkAccessibleRelationGetType
	GtkAccessibleRelationGetType() uintptr
	//c0:fn Sym.GtkAccessibleResetProperty
	GtkAccessibleResetProperty(self uintptr, property int32)
	//c0:fn Sym.GtkAccessibleResetRelation
	GtkAccessibleResetRelation(self uintptr, relation int32)
	//c0:fn Sym.GtkAccessibleResetState
	GtkAccessibleResetState(self uintptr, state int32)
	//c0:fn Sym.GtkAccessibleRoleGetType
	GtkAccessibleRoleGetType() uintptr
	//c0:fn Sym.GtkAccessibleStateGetType
	GtkAccessibleStateGetType() uintptr
	//c0:fn Sym.GtkAccessibleTextUpdateCaretPosition
	GtkAccessibleTextUpdateCaretPosition(self uintptr)
	//c0:fn Sym.GtkAccessibleTextUpdateContents
	GtkAccessibleTextUpdateContents(self uintptr, change int32, start uint32, end uint32)
	//c0:fn Sym.GtkAccessibleTextUpdateSelectionBound
	GtkAccessibleTextUpdateSelectionBound(self uintptr)
	//c0:fn Sym.GtkAccessibleTristateGetType
	GtkAccessibleTristateGetType() uintptr
	//c0:fn Sym.GtkAccessibleUpdatePropertyValue
	GtkAccessibleUpdatePropertyValue(self uintptr, nProperties int32, properties *int32, values unsafe.Pointer)
	//c0:fn Sym.GtkAccessibleUpdateRelationValue
	GtkAccessibleUpdateRelationValue(self uintptr, nRelations int32, relations *int32, values unsafe.Pointer)
	//c0:fn Sym.GtkAccessibleUpdateStateValue
	GtkAccessibleUpdateStateValue(self uintptr, nStates int32, states *int32, values unsafe.Pointer)
	//c0:fn Sym.GtkAdjustmentGetLower
	GtkAdjustmentGetLower(adjustment uintptr) float64
	//c0:fn Sym.GtkAdjustmentGetPageSize
	GtkAdjustmentGetPageSize(adjustment uintptr) float64
	//c0:fn Sym.GtkAdjustmentGetUpper
	GtkAdjustmentGetUpper(adjustment uintptr) float64
	//c0:fn Sym.GtkAdjustmentGetValue
	GtkAdjustmentGetValue(adjustment uintptr) float64
	//c0:fn Sym.GtkAdjustmentSetValue
	GtkAdjustmentSetValue(adjustment uintptr, value float64)
	//c0:fn Sym.GtkAlertDialogChoose
	GtkAlertDialogChoose(self uintptr, parent uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GtkAlertDialogChooseFinish
	GtkAlertDialogChooseFinish(self uintptr, result uintptr, errorArg uintptr) int32
	//c0:fn Sym.GtkAlertDialogNew
	GtkAlertDialogNew(format *byte) uintptr
	//c0:fn Sym.GtkAlertDialogSetButtons
	GtkAlertDialogSetButtons(self uintptr, labels uintptr)
	//c0:fn Sym.GtkAlertDialogSetCancelButton
	GtkAlertDialogSetCancelButton(self uintptr, button int32)
	//c0:fn Sym.GtkAlertDialogSetDefaultButton
	GtkAlertDialogSetDefaultButton(self uintptr, button int32)
	//c0:fn Sym.GtkAlertDialogSetDetail
	GtkAlertDialogSetDetail(self uintptr, detail *byte)
	//c0:fn Sym.GtkAlertDialogSetMessage
	GtkAlertDialogSetMessage(self uintptr, message *byte)
	//c0:fn Sym.GtkBoxAppend
	GtkBoxAppend(box uintptr, child uintptr)
	//c0:fn Sym.GtkBoxNew
	GtkBoxNew(orientation int32, spacing int32) uintptr
	//c0:fn Sym.GtkBoxPrepend
	GtkBoxPrepend(box uintptr, child uintptr)
	//c0:fn Sym.GtkBoxRemove
	GtkBoxRemove(box uintptr, child uintptr)
	//c0:fn Sym.GtkButtonGetChild
	GtkButtonGetChild(button uintptr) uintptr
	//c0:fn Sym.GtkButtonGetIconName
	GtkButtonGetIconName(button uintptr) uintptr
	//c0:fn Sym.GtkButtonGetLabel
	GtkButtonGetLabel(button uintptr) uintptr
	//c0:fn Sym.GtkButtonGetType
	GtkButtonGetType() uintptr
	//c0:fn Sym.GtkButtonNewWithLabel
	GtkButtonNewWithLabel(label *byte) uintptr
	//c0:fn Sym.GtkCssProviderLoadFromString
	GtkCssProviderLoadFromString(cssProvider uintptr, stringArg *byte)
	//c0:fn Sym.GtkCssProviderNew
	GtkCssProviderNew() uintptr
	//c0:fn Sym.GtkCssProviderToString
	GtkCssProviderToString(provider uintptr) uintptr
	//c0:fn Sym.GtkDialogAddButton
	GtkDialogAddButton(dialog uintptr, buttonText *byte, responseId int32) uintptr
	//c0:fn Sym.GtkDialogErrorQuark
	GtkDialogErrorQuark() uint32
	//c0:fn Sym.GtkDialogGetContentArea
	GtkDialogGetContentArea(dialog uintptr) uintptr
	//c0:fn Sym.GtkDialogResponse
	GtkDialogResponse(dialog uintptr, responseId int32)
	//c0:fn Sym.GtkDragIconSetFromPaintable
	GtkDragIconSetFromPaintable(drag uintptr, paintable uintptr, hotX int32, hotY int32)
	//c0:fn Sym.GtkDragSourceGetActions
	GtkDragSourceGetActions(source uintptr) uint32
	//c0:fn Sym.GtkDragSourceNew
	GtkDragSourceNew() uintptr
	//c0:fn Sym.GtkDragSourceSetActions
	GtkDragSourceSetActions(source uintptr, actions uint32)
	//c0:fn Sym.GtkDropTargetAsyncNew
	GtkDropTargetAsyncNew(formats uintptr, actions uint32) uintptr
	//c0:fn Sym.GtkDropTargetNew
	GtkDropTargetNew(typ uintptr, actions uint32) uintptr
	//c0:fn Sym.GtkDropTargetSetGtypes
	GtkDropTargetSetGtypes(self uintptr, types *uintptr, nTypes uintptr)
	//c0:fn Sym.GtkEditableDeleteSelection
	GtkEditableDeleteSelection(editable uintptr) int32
	//c0:fn Sym.GtkEditableGetDelegate
	GtkEditableGetDelegate(editable uintptr) uintptr
	//c0:fn Sym.GtkEditableGetPosition
	GtkEditableGetPosition(editable uintptr) int32
	//c0:fn Sym.GtkEditableGetSelectionBounds
	GtkEditableGetSelectionBounds(editable uintptr, startPos *int32, endPos *int32) int32
	//c0:fn Sym.GtkEditableGetText
	GtkEditableGetText(editable uintptr) uintptr
	//c0:fn Sym.GtkEditableInsertText
	GtkEditableInsertText(editable uintptr, text *byte, length int32, position *int32)
	//c0:fn Sym.GtkEditableSelectRegion
	GtkEditableSelectRegion(editable uintptr, startPos int32, endPos int32)
	//c0:fn Sym.GtkEditableSetEditable
	GtkEditableSetEditable(editable uintptr, isEditable int32)
	//c0:fn Sym.GtkEditableSetPosition
	GtkEditableSetPosition(editable uintptr, position int32)
	//c0:fn Sym.GtkEditableSetText
	GtkEditableSetText(editable uintptr, text *byte)
	//c0:fn Sym.GtkEntryGrabFocusWithoutSelecting
	GtkEntryGrabFocusWithoutSelecting(entry uintptr) int32
	//c0:fn Sym.GtkEntryNew
	GtkEntryNew() uintptr
	//c0:fn Sym.GtkEntrySetAlignment
	GtkEntrySetAlignment(entry uintptr, xalign float32)
	//c0:fn Sym.GtkEntrySetAttributes
	GtkEntrySetAttributes(entry uintptr, attrs uintptr)
	//c0:fn Sym.GtkEntrySetInputHints
	GtkEntrySetInputHints(entry uintptr, hints int32)
	//c0:fn Sym.GtkEntrySetInputPurpose
	GtkEntrySetInputPurpose(entry uintptr, purpose int32)
	//c0:fn Sym.GtkEntrySetPlaceholderText
	GtkEntrySetPlaceholderText(entry uintptr, text *byte)
	//c0:fn Sym.GtkEntrySetVisibility
	GtkEntrySetVisibility(entry uintptr, visible int32)
	//c0:fn Sym.GtkEventControllerFocusNew
	GtkEventControllerFocusNew() uintptr
	//c0:fn Sym.GtkEventControllerKeyGetImContext
	GtkEventControllerKeyGetImContext(controller uintptr) uintptr
	//c0:fn Sym.GtkEventControllerKeyGetType
	GtkEventControllerKeyGetType() uintptr
	//c0:fn Sym.GtkEventControllerKeyNew
	GtkEventControllerKeyNew() uintptr
	//c0:fn Sym.GtkEventControllerLegacyNew
	GtkEventControllerLegacyNew() uintptr
	//c0:fn Sym.GtkEventControllerMotionNew
	GtkEventControllerMotionNew() uintptr
	//c0:fn Sym.GtkEventControllerScrollNew
	GtkEventControllerScrollNew(flags int32) uintptr
	//c0:fn Sym.GtkEventControllerScrollSetFlags
	GtkEventControllerScrollSetFlags(scroll uintptr, flags int32)
	//c0:fn Sym.GtkEventControllerSetPropagationPhase
	GtkEventControllerSetPropagationPhase(controller uintptr, phase int32)
	//c0:fn Sym.GtkFileChooserDialogNew
	GtkFileChooserDialogNew(title *byte, parent uintptr, action int32, firstButtonText *byte) uintptr
	//c0:fn Sym.GtkFileChooserGetAction
	GtkFileChooserGetAction(chooser uintptr) int32
	//c0:fn Sym.GtkFileChooserGetCurrentFolder
	GtkFileChooserGetCurrentFolder(chooser uintptr) uintptr
	//c0:fn Sym.GtkFileChooserGetFile
	GtkFileChooserGetFile(chooser uintptr) uintptr
	//c0:fn Sym.GtkFileChooserSetCurrentFolder
	GtkFileChooserSetCurrentFolder(chooser uintptr, file uintptr, errorArg uintptr) int32
	//c0:fn Sym.GtkFileChooserSetCurrentName
	GtkFileChooserSetCurrentName(chooser uintptr, name *byte)
	//c0:fn Sym.GtkFileChooserSetFile
	GtkFileChooserSetFile(chooser uintptr, file uintptr, errorArg uintptr) int32
	//c0:fn Sym.GtkFileDialogNew
	GtkFileDialogNew() uintptr
	//c0:fn Sym.GtkFileDialogOpen
	GtkFileDialogOpen(self uintptr, parent uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GtkFileDialogOpenFinish
	GtkFileDialogOpenFinish(self uintptr, result uintptr, errorArg uintptr) uintptr
	//c0:fn Sym.GtkFileDialogOpenMultiple
	GtkFileDialogOpenMultiple(self uintptr, parent uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GtkFileDialogOpenMultipleFinish
	GtkFileDialogOpenMultipleFinish(self uintptr, result uintptr, errorArg uintptr) uintptr
	//c0:fn Sym.GtkFileDialogSave
	GtkFileDialogSave(self uintptr, parent uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GtkFileDialogSaveFinish
	GtkFileDialogSaveFinish(self uintptr, result uintptr, errorArg uintptr) uintptr
	//c0:fn Sym.GtkFileDialogSelectFolder
	GtkFileDialogSelectFolder(self uintptr, parent uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GtkFileDialogSelectFolderFinish
	GtkFileDialogSelectFolderFinish(self uintptr, result uintptr, errorArg uintptr) uintptr
	//c0:fn Sym.GtkFileDialogSelectMultipleFolders
	GtkFileDialogSelectMultipleFolders(self uintptr, parent uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GtkFileDialogSelectMultipleFoldersFinish
	GtkFileDialogSelectMultipleFoldersFinish(self uintptr, result uintptr, errorArg uintptr) uintptr
	//c0:fn Sym.GtkFileDialogSetAcceptLabel
	GtkFileDialogSetAcceptLabel(self uintptr, acceptLabel *byte)
	//c0:fn Sym.GtkFileDialogSetDefaultFilter
	GtkFileDialogSetDefaultFilter(self uintptr, filter uintptr)
	//c0:fn Sym.GtkFileDialogSetInitialFolder
	GtkFileDialogSetInitialFolder(self uintptr, folder uintptr)
	//c0:fn Sym.GtkFileDialogSetInitialName
	GtkFileDialogSetInitialName(self uintptr, name *byte)
	//c0:fn Sym.GtkFileDialogSetModal
	GtkFileDialogSetModal(self uintptr, modal int32)
	//c0:fn Sym.GtkFileDialogSetTitle
	GtkFileDialogSetTitle(self uintptr, title *byte)
	//c0:fn Sym.GtkFileFilterAddMimeType
	GtkFileFilterAddMimeType(filter uintptr, mimeType *byte)
	//c0:fn Sym.GtkFileFilterAddSuffix
	GtkFileFilterAddSuffix(filter uintptr, suffix *byte)
	//c0:fn Sym.GtkFileFilterNew
	GtkFileFilterNew() uintptr
	//c0:fn Sym.GtkFileFilterSetName
	GtkFileFilterSetName(filter uintptr, name *byte)
	//c0:fn Sym.GtkFileLauncherLaunch
	GtkFileLauncherLaunch(self uintptr, parent uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GtkFileLauncherLaunchFinish
	GtkFileLauncherLaunchFinish(self uintptr, result uintptr, errorArg uintptr) int32
	//c0:fn Sym.GtkFileLauncherNew
	GtkFileLauncherNew(file uintptr) uintptr
	//c0:fn Sym.GtkFileLauncherOpenContainingFolder
	GtkFileLauncherOpenContainingFolder(self uintptr, parent uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GtkFileLauncherOpenContainingFolderFinish
	GtkFileLauncherOpenContainingFolderFinish(self uintptr, result uintptr, errorArg uintptr) int32
	//c0:fn Sym.GtkGestureClickNew
	GtkGestureClickNew() uintptr
	//c0:fn Sym.GtkGestureDragNew
	GtkGestureDragNew() uintptr
	//c0:fn Sym.GtkGestureGetDevice
	GtkGestureGetDevice(gesture uintptr) uintptr
	//c0:fn Sym.GtkGestureRotateNew
	GtkGestureRotateNew() uintptr
	//c0:fn Sym.GtkGestureSetState
	GtkGestureSetState(gesture uintptr, state int32) int32
	//c0:fn Sym.GtkGestureSingleSetButton
	GtkGestureSingleSetButton(gesture uintptr, button uint32)
	//c0:fn Sym.GtkGestureZoomNew
	GtkGestureZoomNew() uintptr
	//c0:fn Sym.GtkGlAreaGetContext
	GtkGlAreaGetContext(area uintptr) uintptr
	//c0:fn Sym.GtkGlAreaGetError
	GtkGlAreaGetError(area uintptr) uintptr
	//c0:fn Sym.GtkGlAreaMakeCurrent
	GtkGlAreaMakeCurrent(area uintptr)
	//c0:fn Sym.GtkGlAreaNew
	GtkGlAreaNew() uintptr
	//c0:fn Sym.GtkGlAreaQueueRender
	GtkGlAreaQueueRender(area uintptr)
	//c0:fn Sym.GtkGlAreaSetAllowedApis
	GtkGlAreaSetAllowedApis(area uintptr, apis uint32)
	//c0:fn Sym.GtkGlAreaSetAutoRender
	GtkGlAreaSetAutoRender(area uintptr, autoRender int32)
	//c0:fn Sym.GtkGlAreaSetHasDepthBuffer
	GtkGlAreaSetHasDepthBuffer(area uintptr, hasDepthBuffer int32)
	//c0:fn Sym.GtkGlAreaSetHasStencilBuffer
	GtkGlAreaSetHasStencilBuffer(area uintptr, hasStencilBuffer int32)
	//c0:fn Sym.GtkHeaderBarGetDecorationLayout
	GtkHeaderBarGetDecorationLayout(bar uintptr) uintptr
	//c0:fn Sym.GtkHeaderBarNew
	GtkHeaderBarNew() uintptr
	//c0:fn Sym.GtkHeaderBarSetDecorationLayout
	GtkHeaderBarSetDecorationLayout(bar uintptr, layout *byte)
	//c0:fn Sym.GtkIconPaintableGetIconName
	GtkIconPaintableGetIconName(self uintptr) uintptr
	//c0:fn Sym.GtkIconThemeGetForDisplay
	GtkIconThemeGetForDisplay(display uintptr) uintptr
	//c0:fn Sym.GtkIconThemeGetResourcePath
	GtkIconThemeGetResourcePath(self uintptr) unsafe.Pointer
	//c0:fn Sym.GtkIconThemeGetSearchPath
	GtkIconThemeGetSearchPath(self uintptr) unsafe.Pointer
	//c0:fn Sym.GtkIconThemeLookupIcon
	GtkIconThemeLookupIcon(self uintptr, iconName *byte, fallbacks uintptr, size int32, scale int32, direction int32, flags uint32) uintptr
	//c0:fn Sym.GtkIconThemeSetResourcePath
	GtkIconThemeSetResourcePath(self uintptr, path unsafe.Pointer)
	//c0:fn Sym.GtkIconThemeSetSearchPath
	GtkIconThemeSetSearchPath(self uintptr, path unsafe.Pointer)
	//c0:fn Sym.GtkImContextReset
	GtkImContextReset(context uintptr)
	//c0:fn Sym.GtkImageGetGicon
	GtkImageGetGicon(image uintptr) uintptr
	//c0:fn Sym.GtkImageGetType
	GtkImageGetType() uintptr
	//c0:fn Sym.GtkInitCheck
	GtkInitCheck() int32
	//c0:fn Sym.GtkLabelGetText
	GtkLabelGetText(self uintptr) uintptr
	//c0:fn Sym.GtkLabelGetType
	GtkLabelGetType() uintptr
	//c0:fn Sym.GtkLabelGetXalign
	GtkLabelGetXalign(self uintptr) float32
	//c0:fn Sym.GtkLabelGetYalign
	GtkLabelGetYalign(self uintptr) float32
	//c0:fn Sym.GtkLabelNew
	GtkLabelNew(str *byte) uintptr
	//c0:fn Sym.GtkLabelSetAttributes
	GtkLabelSetAttributes(self uintptr, attrs uintptr)
	//c0:fn Sym.GtkLabelSetEllipsize
	GtkLabelSetEllipsize(self uintptr, mode int32)
	//c0:fn Sym.GtkLabelSetJustify
	GtkLabelSetJustify(self uintptr, jtype int32)
	//c0:fn Sym.GtkLabelSetLines
	GtkLabelSetLines(self uintptr, lines int32)
	//c0:fn Sym.GtkLabelSetMarkup
	GtkLabelSetMarkup(self uintptr, str *byte)
	//c0:fn Sym.GtkLabelSetText
	GtkLabelSetText(self uintptr, str *byte)
	//c0:fn Sym.GtkLabelSetWrap
	GtkLabelSetWrap(self uintptr, wrap int32)
	//c0:fn Sym.GtkLabelSetXalign
	GtkLabelSetXalign(self uintptr, xalign float32)
	//c0:fn Sym.GtkLabelSetYalign
	GtkLabelSetYalign(self uintptr, yalign float32)
	//c0:fn Sym.GtkLayerInitForWindow
	GtkLayerInitForWindow(window uintptr)
	//c0:fn Sym.GtkLayerIsLayerWindow
	GtkLayerIsLayerWindow(window uintptr) int32
	//c0:fn Sym.GtkLayerIsSupported
	GtkLayerIsSupported() int32
	//c0:fn Sym.GtkLayerSetAnchor
	GtkLayerSetAnchor(window uintptr, edge int32, anchorToEdge int32)
	//c0:fn Sym.GtkLayerSetExclusiveZone
	GtkLayerSetExclusiveZone(window uintptr, exclusiveZone int32)
	//c0:fn Sym.GtkLayerSetKeyboardMode
	GtkLayerSetKeyboardMode(window uintptr, mode int32)
	//c0:fn Sym.GtkLayerSetLayer
	GtkLayerSetLayer(window uintptr, layer int32)
	//c0:fn Sym.GtkLayerSetMargin
	GtkLayerSetMargin(window uintptr, edge int32, marginSize int32)
	//c0:fn Sym.GtkLayerSetMonitor
	GtkLayerSetMonitor(window uintptr, monitor uintptr)
	//c0:fn Sym.GtkLayerSetNamespace
	GtkLayerSetNamespace(window uintptr, nameSpace *byte)
	//c0:fn Sym.GtkLayerSetRespectClose
	GtkLayerSetRespectClose(window uintptr, respectClose int32)
	//c0:fn Sym.GtkMediaFileClear
	GtkMediaFileClear(self uintptr)
	//c0:fn Sym.GtkMediaFileNewForFile
	GtkMediaFileNewForFile(file uintptr) uintptr
	//c0:fn Sym.GtkMediaStreamGerror
	GtkMediaStreamGerror(self uintptr, errorArg uintptr)
	//c0:fn Sym.GtkMediaStreamGetDuration
	GtkMediaStreamGetDuration(self uintptr) int64
	//c0:fn Sym.GtkMediaStreamGetEnded
	GtkMediaStreamGetEnded(self uintptr) int32
	//c0:fn Sym.GtkMediaStreamGetError
	GtkMediaStreamGetError(self uintptr) uintptr
	//c0:fn Sym.GtkMediaStreamGetLoop
	GtkMediaStreamGetLoop(self uintptr) int32
	//c0:fn Sym.GtkMediaStreamGetPlaying
	GtkMediaStreamGetPlaying(self uintptr) int32
	//c0:fn Sym.GtkMediaStreamGetTimestamp
	GtkMediaStreamGetTimestamp(self uintptr) int64
	//c0:fn Sym.GtkMediaStreamGetType
	GtkMediaStreamGetType() uintptr
	//c0:fn Sym.GtkMediaStreamHasAudio
	GtkMediaStreamHasAudio(self uintptr) int32
	//c0:fn Sym.GtkMediaStreamHasVideo
	GtkMediaStreamHasVideo(self uintptr) int32
	//c0:fn Sym.GtkMediaStreamIsPrepared
	GtkMediaStreamIsPrepared(self uintptr) int32
	//c0:fn Sym.GtkMediaStreamIsSeekable
	GtkMediaStreamIsSeekable(self uintptr) int32
	//c0:fn Sym.GtkMediaStreamIsSeeking
	GtkMediaStreamIsSeeking(self uintptr) int32
	//c0:fn Sym.GtkMediaStreamSeek
	GtkMediaStreamSeek(self uintptr, timestamp int64)
	//c0:fn Sym.GtkMediaStreamSeekSuccess
	GtkMediaStreamSeekSuccess(self uintptr)
	//c0:fn Sym.GtkMediaStreamSetLoop
	GtkMediaStreamSetLoop(self uintptr, loop int32)
	//c0:fn Sym.GtkMediaStreamSetMuted
	GtkMediaStreamSetMuted(self uintptr, muted int32)
	//c0:fn Sym.GtkMediaStreamSetPlaying
	GtkMediaStreamSetPlaying(self uintptr, playing int32)
	//c0:fn Sym.GtkMediaStreamSetVolume
	GtkMediaStreamSetVolume(self uintptr, volume float64)
	//c0:fn Sym.GtkMediaStreamStreamEnded
	GtkMediaStreamStreamEnded(self uintptr)
	//c0:fn Sym.GtkMediaStreamStreamPrepared
	GtkMediaStreamStreamPrepared(self uintptr, hasAudio int32, hasVideo int32, seekable int32, duration int64)
	//c0:fn Sym.GtkMediaStreamUpdate
	GtkMediaStreamUpdate(self uintptr, timestamp int64)
	//c0:fn Sym.GtkNativeGetRenderer
	GtkNativeGetRenderer(self uintptr) uintptr
	//c0:fn Sym.GtkPictureNew
	GtkPictureNew() uintptr
	//c0:fn Sym.GtkPictureSetCanShrink
	GtkPictureSetCanShrink(self uintptr, canShrink int32)
	//c0:fn Sym.GtkPictureSetContentFit
	GtkPictureSetContentFit(self uintptr, contentFit int32)
	//c0:fn Sym.GtkPictureSetPaintable
	GtkPictureSetPaintable(self uintptr, paintable uintptr)
	//c0:fn Sym.GtkPopoverGetType
	GtkPopoverGetType() uintptr
	//c0:fn Sym.GtkPopoverMenuBarNewFromModel
	GtkPopoverMenuBarNewFromModel(model uintptr) uintptr
	//c0:fn Sym.GtkPopoverMenuNewFromModel
	GtkPopoverMenuNewFromModel(model uintptr) uintptr
	//c0:fn Sym.GtkPopoverMenuNewFromModelFull
	GtkPopoverMenuNewFromModelFull(model uintptr, flags uint32) uintptr
	//c0:fn Sym.GtkPopoverNew
	GtkPopoverNew() uintptr
	//c0:fn Sym.GtkPopoverPopdown
	GtkPopoverPopdown(popover uintptr)
	//c0:fn Sym.GtkPopoverPopup
	GtkPopoverPopup(popover uintptr)
	//c0:fn Sym.GtkPopoverPresent
	GtkPopoverPresent(popover uintptr)
	//c0:fn Sym.GtkPopoverSetAutohide
	GtkPopoverSetAutohide(popover uintptr, autohide int32)
	//c0:fn Sym.GtkPopoverSetCascadePopdown
	GtkPopoverSetCascadePopdown(popover uintptr, cascadePopdown int32)
	//c0:fn Sym.GtkPopoverSetChild
	GtkPopoverSetChild(popover uintptr, child uintptr)
	//c0:fn Sym.GtkPopoverSetHasArrow
	GtkPopoverSetHasArrow(popover uintptr, hasArrow int32)
	//c0:fn Sym.GtkPopoverSetOffset
	GtkPopoverSetOffset(popover uintptr, xOffset int32, yOffset int32)
	//c0:fn Sym.GtkPopoverSetPointingTo
	GtkPopoverSetPointingTo(popover uintptr, rect unsafe.Pointer)
	//c0:fn Sym.GtkPopoverSetPosition
	GtkPopoverSetPosition(popover uintptr, position int32)
	//c0:fn Sym.GtkRecentInfoCreateAppInfo
	GtkRecentInfoCreateAppInfo(info uintptr, appName *byte, errorArg *uintptr) uintptr
	//c0:fn Sym.GtkRecentInfoUnref
	GtkRecentInfoUnref(info uintptr)
	//c0:fn Sym.GtkRecentManagerAddFull
	GtkRecentManagerAddFull(manager uintptr, uri *byte, recentData unsafe.Pointer) int32
	//c0:fn Sym.GtkRecentManagerGetDefault
	GtkRecentManagerGetDefault() uintptr
	//c0:fn Sym.GtkRecentManagerLookupItem
	GtkRecentManagerLookupItem(manager uintptr, uri *byte, errorArg *uintptr) uintptr
	//c0:fn Sym.GtkScrolledWindowGetVadjustment
	GtkScrolledWindowGetVadjustment(scrolledWindow uintptr) uintptr
	//c0:fn Sym.GtkScrolledWindowNew
	GtkScrolledWindowNew() uintptr
	//c0:fn Sym.GtkScrolledWindowSetChild
	GtkScrolledWindowSetChild(scrolledWindow uintptr, child uintptr)
	//c0:fn Sym.GtkScrolledWindowSetPolicy
	GtkScrolledWindowSetPolicy(scrolledWindow uintptr, hscrollbarPolicy int32, vscrollbarPolicy int32)
	//c0:fn Sym.GtkSettingsGetDefault
	GtkSettingsGetDefault() uintptr
	//c0:fn Sym.GtkSettingsResetProperty
	GtkSettingsResetProperty(settings uintptr, name *byte)
	//c0:fn Sym.GtkStyleContextAddProvider
	GtkStyleContextAddProvider(context uintptr, provider uintptr, priority uint32)
	//c0:fn Sym.GtkStyleContextAddProviderForDisplay
	GtkStyleContextAddProviderForDisplay(display uintptr, provider uintptr, priority uint32)
	//c0:fn Sym.GtkStyleContextRemoveProviderForDisplay
	GtkStyleContextRemoveProviderForDisplay(display uintptr, provider uintptr)
	//c0:fn Sym.GtkSwitchNew
	GtkSwitchNew() uintptr
	//c0:fn Sym.GtkSymbolicPaintableSnapshotSymbolic
	GtkSymbolicPaintableSnapshotSymbolic(paintable uintptr, snapshot uintptr, width float64, height float64, colors unsafe.Pointer, nColors uintptr)
	//c0:fn Sym.GtkTextBufferApplyTag
	GtkTextBufferApplyTag(buffer uintptr, tag uintptr, start unsafe.Pointer, end unsafe.Pointer)
	//c0:fn Sym.GtkTextBufferBeginUserAction
	GtkTextBufferBeginUserAction(buffer uintptr)
	//c0:fn Sym.GtkTextBufferDelete
	GtkTextBufferDelete(buffer uintptr, start unsafe.Pointer, end unsafe.Pointer)
	//c0:fn Sym.GtkTextBufferDeleteSelection
	GtkTextBufferDeleteSelection(buffer uintptr, interactive int32, defaultEditable int32) int32
	//c0:fn Sym.GtkTextBufferEndUserAction
	GtkTextBufferEndUserAction(buffer uintptr)
	//c0:fn Sym.GtkTextBufferGetBounds
	GtkTextBufferGetBounds(buffer uintptr, start unsafe.Pointer, end unsafe.Pointer)
	//c0:fn Sym.GtkTextBufferGetCanRedo
	GtkTextBufferGetCanRedo(buffer uintptr) int32
	//c0:fn Sym.GtkTextBufferGetCanUndo
	GtkTextBufferGetCanUndo(buffer uintptr) int32
	//c0:fn Sym.GtkTextBufferGetInsert
	GtkTextBufferGetInsert(buffer uintptr) uintptr
	//c0:fn Sym.GtkTextBufferGetIterAtOffset
	GtkTextBufferGetIterAtOffset(buffer uintptr, iter unsafe.Pointer, charOffset int32)
	//c0:fn Sym.GtkTextBufferGetSelectionBounds
	GtkTextBufferGetSelectionBounds(buffer uintptr, start unsafe.Pointer, end unsafe.Pointer) int32
	//c0:fn Sym.GtkTextBufferGetTagTable
	GtkTextBufferGetTagTable(buffer uintptr) uintptr
	//c0:fn Sym.GtkTextBufferGetText
	GtkTextBufferGetText(buffer uintptr, start unsafe.Pointer, end unsafe.Pointer, includeHiddenChars int32) uintptr
	//c0:fn Sym.GtkTextBufferInsert
	GtkTextBufferInsert(buffer uintptr, iter uintptr, text *byte, lenArg int32)
	//c0:fn Sym.GtkTextBufferInsertAtCursor
	GtkTextBufferInsertAtCursor(buffer uintptr, text *byte, lenArg int32)
	//c0:fn Sym.GtkTextBufferRemoveTag
	GtkTextBufferRemoveTag(buffer uintptr, tag uintptr, start unsafe.Pointer, end unsafe.Pointer)
	//c0:fn Sym.GtkTextBufferSelectRange
	GtkTextBufferSelectRange(buffer uintptr, ins unsafe.Pointer, bound unsafe.Pointer)
	//c0:fn Sym.GtkTextBufferSetText
	GtkTextBufferSetText(buffer uintptr, text *byte, lenArg int32)
	//c0:fn Sym.GtkTextBufferUndo
	GtkTextBufferUndo(buffer uintptr)
	//c0:fn Sym.GtkTextComputeCursorExtents
	GtkTextComputeCursorExtents(self uintptr, position uintptr, strong unsafe.Pointer, weak unsafe.Pointer)
	//c0:fn Sym.GtkTextIterGetOffset
	GtkTextIterGetOffset(iter uintptr) int32
	//c0:fn Sym.GtkTextTagNew
	GtkTextTagNew(name *byte) uintptr
	//c0:fn Sym.GtkTextTagTableAdd
	GtkTextTagTableAdd(table uintptr, tag uintptr) int32
	//c0:fn Sym.GtkTextViewBufferToWindowCoords
	GtkTextViewBufferToWindowCoords(textView uintptr, win int32, bufferX int32, bufferY int32, windowX *int32, windowY *int32)
	//c0:fn Sym.GtkTextViewGetBuffer
	GtkTextViewGetBuffer(textView uintptr) uintptr
	//c0:fn Sym.GtkTextViewGetCursorLocations
	GtkTextViewGetCursorLocations(textView uintptr, iter uintptr, strong unsafe.Pointer, weak unsafe.Pointer)
	//c0:fn Sym.GtkTextViewGetJustification
	GtkTextViewGetJustification(textView uintptr) int32
	//c0:fn Sym.GtkTextViewGetLineYrange
	GtkTextViewGetLineYrange(textView uintptr, iter unsafe.Pointer, y *int32, height *int32)
	//c0:fn Sym.GtkTextViewNew
	GtkTextViewNew() uintptr
	//c0:fn Sym.GtkTextViewResetImContext
	GtkTextViewResetImContext(textView uintptr)
	//c0:fn Sym.GtkTextViewScrollMarkOnscreen
	GtkTextViewScrollMarkOnscreen(textView uintptr, mark uintptr)
	//c0:fn Sym.GtkTextViewSetAcceptsTab
	GtkTextViewSetAcceptsTab(textView uintptr, acceptsTab int32)
	//c0:fn Sym.GtkTextViewSetBottomMargin
	GtkTextViewSetBottomMargin(textView uintptr, bottomMargin int32)
	//c0:fn Sym.GtkTextViewSetCursorVisible
	GtkTextViewSetCursorVisible(textView uintptr, setting int32)
	//c0:fn Sym.GtkTextViewSetEditable
	GtkTextViewSetEditable(textView uintptr, setting int32)
	//c0:fn Sym.GtkTextViewSetInputHints
	GtkTextViewSetInputHints(textView uintptr, hints int32)
	//c0:fn Sym.GtkTextViewSetInputPurpose
	GtkTextViewSetInputPurpose(textView uintptr, purpose int32)
	//c0:fn Sym.GtkTextViewSetJustification
	GtkTextViewSetJustification(textView uintptr, justification int32)
	//c0:fn Sym.GtkTextViewSetLeftMargin
	GtkTextViewSetLeftMargin(textView uintptr, leftMargin int32)
	//c0:fn Sym.GtkTextViewSetRightMargin
	GtkTextViewSetRightMargin(textView uintptr, rightMargin int32)
	//c0:fn Sym.GtkTextViewSetTopMargin
	GtkTextViewSetTopMargin(textView uintptr, topMargin int32)
	//c0:fn Sym.GtkTextViewSetWrapMode
	GtkTextViewSetWrapMode(textView uintptr, wrapMode int32)
	//c0:fn Sym.GtkToggleButtonGetActive
	GtkToggleButtonGetActive(toggleButton uintptr) int32
	//c0:fn Sym.GtkUriLauncherLaunch
	GtkUriLauncherLaunch(self uintptr, parent uintptr, cancellable uintptr, callback uintptr, userData uintptr)
	//c0:fn Sym.GtkUriLauncherLaunchFinish
	GtkUriLauncherLaunchFinish(self uintptr, result uintptr, errorArg uintptr) int32
	//c0:fn Sym.GtkUriLauncherNew
	GtkUriLauncherNew(uri *byte) uintptr
	//c0:fn Sym.GtkVideoNew
	GtkVideoNew() uintptr
	//c0:fn Sym.GtkVideoSetAutoplay
	GtkVideoSetAutoplay(self uintptr, autoplay int32)
	//c0:fn Sym.GtkVideoSetLoop
	GtkVideoSetLoop(self uintptr, loop int32)
	//c0:fn Sym.GtkVideoSetMediaStream
	GtkVideoSetMediaStream(self uintptr, stream uintptr)
	//c0:fn Sym.GtkWidgetActionSetEnabled
	GtkWidgetActionSetEnabled(widget uintptr, actionName *byte, enabled int32)
	//c0:fn Sym.GtkWidgetActivate
	GtkWidgetActivate(widget uintptr) int32
	//c0:fn Sym.GtkWidgetActivateAction
	GtkWidgetActivateAction(widget uintptr, name *byte, formatString uintptr) int32
	//c0:fn Sym.GtkWidgetAddController
	GtkWidgetAddController(widget uintptr, controller uintptr)
	//c0:fn Sym.GtkWidgetAddCssClass
	GtkWidgetAddCssClass(widget uintptr, cssClass *byte)
	//c0:fn Sym.GtkWidgetAddTickCallback
	GtkWidgetAddTickCallback(widget uintptr, callback uintptr, userData uintptr, notify uintptr) uint32
	//c0:fn Sym.GtkWidgetAllocate
	GtkWidgetAllocate(widget uintptr, width int32, height int32, baseline int32, transform uintptr)
	//c0:fn Sym.GtkWidgetGetCanTarget
	GtkWidgetGetCanTarget(widget uintptr) int32
	//c0:fn Sym.GtkWidgetGetChildVisible
	GtkWidgetGetChildVisible(widget uintptr) int32
	//c0:fn Sym.GtkWidgetGetClipboard
	GtkWidgetGetClipboard(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetGetCssName
	GtkWidgetGetCssName(self uintptr) uintptr
	//c0:fn Sym.GtkWidgetGetCursor
	GtkWidgetGetCursor(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetGetDefaultDirection
	GtkWidgetGetDefaultDirection() int32
	//c0:fn Sym.GtkWidgetGetDisplay
	GtkWidgetGetDisplay(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetGetFrameClock
	GtkWidgetGetFrameClock(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetGetPreferredSize
	GtkWidgetGetPreferredSize(widget uintptr, minimumSize unsafe.Pointer, naturalSize unsafe.Pointer)
	//c0:fn Sym.GtkWidgetGrabFocus
	GtkWidgetGrabFocus(widget uintptr) int32
	//c0:fn Sym.GtkWidgetInsertActionGroup
	GtkWidgetInsertActionGroup(widget uintptr, name *byte, group uintptr)
	//c0:fn Sym.GtkWidgetInsertBefore
	GtkWidgetInsertBefore(widget uintptr, parent uintptr, nextSibling uintptr)
	//c0:fn Sym.GtkWidgetMap
	GtkWidgetMap(widget uintptr)
	//c0:fn Sym.GtkWidgetMeasure
	GtkWidgetMeasure(widget uintptr, orientation int32, forSize int32, minimum *int32, natural *int32, minimumBaseline *int32, naturalBaseline *int32)
	//c0:fn Sym.GtkWidgetObserveControllers
	GtkWidgetObserveControllers(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetPaintableNew
	GtkWidgetPaintableNew(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetPick
	GtkWidgetPick(widget uintptr, x float64, y float64, flags int32) uintptr
	//c0:fn Sym.GtkWidgetQueueAllocate
	GtkWidgetQueueAllocate(widget uintptr)
	//c0:fn Sym.GtkWidgetQueueDraw
	GtkWidgetQueueDraw(widget uintptr)
	//c0:fn Sym.GtkWidgetQueueResize
	GtkWidgetQueueResize(widget uintptr)
	//c0:fn Sym.GtkWidgetRealize
	GtkWidgetRealize(widget uintptr)
	//c0:fn Sym.GtkWidgetRemoveController
	GtkWidgetRemoveController(widget uintptr, controller uintptr)
	//c0:fn Sym.GtkWidgetRemoveCssClass
	GtkWidgetRemoveCssClass(widget uintptr, cssClass *byte)
	//c0:fn Sym.GtkWidgetRemoveTickCallback
	GtkWidgetRemoveTickCallback(widget uintptr, id uint32)
	//c0:fn Sym.GtkWidgetSetCanFocus
	GtkWidgetSetCanFocus(widget uintptr, canFocus int32)
	//c0:fn Sym.GtkWidgetSetCanTarget
	GtkWidgetSetCanTarget(widget uintptr, canTarget int32)
	//c0:fn Sym.GtkWidgetSetChildVisible
	GtkWidgetSetChildVisible(widget uintptr, childVisible int32)
	//c0:fn Sym.GtkWidgetSetCursor
	GtkWidgetSetCursor(widget uintptr, cursor uintptr)
	//c0:fn Sym.GtkWidgetSetCursorFromName
	GtkWidgetSetCursorFromName(widget uintptr, name *byte)
	//c0:fn Sym.GtkWidgetSetDefaultDirection
	GtkWidgetSetDefaultDirection(dir int32)
	//c0:fn Sym.GtkWidgetSetDirection
	GtkWidgetSetDirection(widget uintptr, dir int32)
	//c0:fn Sym.GtkWidgetSetFocusable
	GtkWidgetSetFocusable(widget uintptr, focusable int32)
	//c0:fn Sym.GtkWidgetSetHalign
	GtkWidgetSetHalign(widget uintptr, align int32)
	//c0:fn Sym.GtkWidgetSetHexpand
	GtkWidgetSetHexpand(widget uintptr, expand int32)
	//c0:fn Sym.GtkWidgetSetMarginBottom
	GtkWidgetSetMarginBottom(widget uintptr, margin int32)
	//c0:fn Sym.GtkWidgetSetMarginEnd
	GtkWidgetSetMarginEnd(widget uintptr, margin int32)
	//c0:fn Sym.GtkWidgetSetMarginStart
	GtkWidgetSetMarginStart(widget uintptr, margin int32)
	//c0:fn Sym.GtkWidgetSetMarginTop
	GtkWidgetSetMarginTop(widget uintptr, margin int32)
	//c0:fn Sym.GtkWidgetSetName
	GtkWidgetSetName(widget uintptr, name *byte)
	//c0:fn Sym.GtkWidgetSetOverflow
	GtkWidgetSetOverflow(widget uintptr, overflow int32)
	//c0:fn Sym.GtkWidgetSetParent
	GtkWidgetSetParent(widget uintptr, parent uintptr)
	//c0:fn Sym.GtkWidgetSetSensitive
	GtkWidgetSetSensitive(widget uintptr, sensitive int32)
	//c0:fn Sym.GtkWidgetSetSizeRequest
	GtkWidgetSetSizeRequest(widget uintptr, width int32, height int32)
	//c0:fn Sym.GtkWidgetSetValign
	GtkWidgetSetValign(widget uintptr, align int32)
	//c0:fn Sym.GtkWidgetSetVexpand
	GtkWidgetSetVexpand(widget uintptr, expand int32)
	//c0:fn Sym.GtkWidgetSetVisible
	GtkWidgetSetVisible(widget uintptr, visible int32)
	//c0:fn Sym.GtkWidgetShow
	GtkWidgetShow(widget uintptr)
	//c0:fn Sym.GtkWidgetSnapshotChild
	GtkWidgetSnapshotChild(widget uintptr, child uintptr, snapshot uintptr)
	//c0:fn Sym.GtkWidgetUnparent
	GtkWidgetUnparent(widget uintptr)
	//c0:fn Sym.GtkWidgetUnrealize
	GtkWidgetUnrealize(widget uintptr)
	//c0:fn Sym.GtkWindowClose
	GtkWindowClose(window uintptr)
	//c0:fn Sym.GtkWindowControlsNew
	GtkWindowControlsNew(side int32) uintptr
	//c0:fn Sym.GtkWindowDestroy
	GtkWindowDestroy(window uintptr)
	//c0:fn Sym.GtkWindowFullscreen
	GtkWindowFullscreen(window uintptr)
	//c0:fn Sym.GtkWindowFullscreenOnMonitor
	GtkWindowFullscreenOnMonitor(window uintptr, monitor uintptr)
	//c0:fn Sym.GtkWindowGetDecorated
	GtkWindowGetDecorated(window uintptr) int32
	//c0:fn Sym.GtkWindowGetDefaultSize
	GtkWindowGetDefaultSize(window uintptr, width *int32, height *int32)
	//c0:fn Sym.GtkWindowGetFocus
	GtkWindowGetFocus(window uintptr) uintptr
	//c0:fn Sym.GtkWindowGetModal
	GtkWindowGetModal(window uintptr) int32
	//c0:fn Sym.GtkWindowGetResizable
	GtkWindowGetResizable(window uintptr) int32
	//c0:fn Sym.GtkWindowGetTitle
	GtkWindowGetTitle(window uintptr) uintptr
	//c0:fn Sym.GtkWindowGetTitlebar
	GtkWindowGetTitlebar(window uintptr) uintptr
	//c0:fn Sym.GtkWindowGetToplevels
	GtkWindowGetToplevels() uintptr
	//c0:fn Sym.GtkWindowGetTransientFor
	GtkWindowGetTransientFor(window uintptr) uintptr
	//c0:fn Sym.GtkWindowIsActive
	GtkWindowIsActive(window uintptr) int32
	//c0:fn Sym.GtkWindowIsFullscreen
	GtkWindowIsFullscreen(window uintptr) int32
	//c0:fn Sym.GtkWindowIsMaximized
	GtkWindowIsMaximized(window uintptr) int32
	//c0:fn Sym.GtkWindowMaximize
	GtkWindowMaximize(window uintptr)
	//c0:fn Sym.GtkWindowMinimize
	GtkWindowMinimize(window uintptr)
	//c0:fn Sym.GtkWindowNew
	GtkWindowNew() uintptr
	//c0:fn Sym.GtkWindowPresent
	GtkWindowPresent(window uintptr)
	//c0:fn Sym.GtkWindowSetChild
	GtkWindowSetChild(window uintptr, child uintptr)
	//c0:fn Sym.GtkWindowSetDecorated
	GtkWindowSetDecorated(window uintptr, setting int32)
	//c0:fn Sym.GtkWindowSetDefaultSize
	GtkWindowSetDefaultSize(window uintptr, width int32, height int32)
	//c0:fn Sym.GtkWindowSetFocus
	GtkWindowSetFocus(window uintptr, focus uintptr)
	//c0:fn Sym.GtkWindowSetModal
	GtkWindowSetModal(window uintptr, modal int32)
	//c0:fn Sym.GtkWindowSetResizable
	GtkWindowSetResizable(window uintptr, resizable int32)
	//c0:fn Sym.GtkWindowSetTitle
	GtkWindowSetTitle(window uintptr, title *byte)
	//c0:fn Sym.GtkWindowSetTitlebar
	GtkWindowSetTitlebar(window uintptr, titlebar uintptr)
	//c0:fn Sym.GtkWindowSetTransientFor
	GtkWindowSetTransientFor(window uintptr, parent uintptr)
	//c0:fn Sym.GtkWindowUnfullscreen
	GtkWindowUnfullscreen(window uintptr)
	//c0:fn Sym.GtkWindowUnmaximize
	GtkWindowUnmaximize(window uintptr)
}

// gtkGetters are leaves: These read a widget's or controller's state without measuring, allocating or emitting.
//
//c0:c noreenter
type gtkGetters interface {
	//c0:fn Sym.GtkEventControllerGetCurrentEvent
	GtkEventControllerGetCurrentEvent(controller uintptr) uintptr
	//c0:fn Sym.GtkEventControllerGetCurrentEventState
	GtkEventControllerGetCurrentEventState(controller uintptr) uint32
	//c0:fn Sym.GtkEventControllerScrollGetUnit
	GtkEventControllerScrollGetUnit(scroll uintptr) int32
	//c0:fn Sym.GtkGestureGetBoundingBoxCenter
	GtkGestureGetBoundingBoxCenter(gesture uintptr, x *float64, y *float64) int32
	//c0:fn Sym.GtkGestureSingleGetCurrentButton
	GtkGestureSingleGetCurrentButton(gesture uintptr) uint32
	//c0:fn Sym.GtkGetMinorVersion
	GtkGetMinorVersion() uint32
	//c0:fn Sym.GtkNativeGetSurface
	GtkNativeGetSurface(self uintptr) uintptr
	//c0:fn Sym.GtkNativeGetSurfaceTransform
	GtkNativeGetSurfaceTransform(self uintptr, x *float64, y *float64)
	//c0:fn Sym.GtkStyleContextLookupColor
	GtkStyleContextLookupColor(context uintptr, colorName *byte, color unsafe.Pointer) int32
	//c0:fn Sym.GtkWidgetComputeBounds
	GtkWidgetComputeBounds(widget uintptr, target uintptr, outBounds unsafe.Pointer) int32
	//c0:fn Sym.GtkWidgetComputePoint
	GtkWidgetComputePoint(widget uintptr, target uintptr, point unsafe.Pointer, outPoint unsafe.Pointer) int32
	//c0:fn Sym.GtkWidgetGetColor
	GtkWidgetGetColor(widget uintptr, color unsafe.Pointer)
	//c0:fn Sym.GtkWidgetGetDirection
	GtkWidgetGetDirection(widget uintptr) int32
	//c0:fn Sym.GtkWidgetGetFirstChild
	GtkWidgetGetFirstChild(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetGetFocusable
	GtkWidgetGetFocusable(widget uintptr) int32
	//c0:fn Sym.GtkWidgetGetHeight
	GtkWidgetGetHeight(widget uintptr) int32
	//c0:fn Sym.GtkWidgetGetMapped
	GtkWidgetGetMapped(widget uintptr) int32
	//c0:fn Sym.GtkWidgetGetNative
	GtkWidgetGetNative(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetGetNextSibling
	GtkWidgetGetNextSibling(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetGetParent
	GtkWidgetGetParent(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetGetRealized
	GtkWidgetGetRealized(widget uintptr) int32
	//c0:fn Sym.GtkWidgetGetRoot
	GtkWidgetGetRoot(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetGetScaleFactor
	GtkWidgetGetScaleFactor(widget uintptr) int32
	//c0:fn Sym.GtkWidgetGetSensitive
	GtkWidgetGetSensitive(widget uintptr) int32
	//c0:fn Sym.GtkWidgetGetStyleContext
	GtkWidgetGetStyleContext(widget uintptr) uintptr
	//c0:fn Sym.GtkWidgetGetType
	GtkWidgetGetType() uintptr
	//c0:fn Sym.GtkWidgetGetVisible
	GtkWidgetGetVisible(widget uintptr) int32
	//c0:fn Sym.GtkWidgetGetWidth
	GtkWidgetGetWidth(widget uintptr) int32
	//c0:fn Sym.GtkWidgetHasCssClass
	GtkWidgetHasCssClass(widget uintptr, cssClass *byte) int32
	//c0:fn Sym.GtkWidgetHasFocus
	GtkWidgetHasFocus(widget uintptr) int32
}

// gtkSnapshot are leaves: A GtkSnapshot records nodes; only gtk_snapshot_append_paintable, declared with the calls, runs a paintable, which NSGo may implement.
//
//c0:c noreenter
type gtkSnapshot interface {
	//c0:fn Sym.GtkSnapshotAppendBorder
	GtkSnapshotAppendBorder(snapshot uintptr, outline unsafe.Pointer, borderWidth *[4]float32, borderColor unsafe.Pointer)
	//c0:fn Sym.GtkSnapshotAppendCairo
	GtkSnapshotAppendCairo(snapshot uintptr, bounds unsafe.Pointer) uintptr
	//c0:fn Sym.GtkSnapshotAppendColor
	GtkSnapshotAppendColor(snapshot uintptr, color unsafe.Pointer, bounds unsafe.Pointer)
	//c0:fn Sym.GtkSnapshotAppendConicGradient
	GtkSnapshotAppendConicGradient(snapshot uintptr, bounds unsafe.Pointer, center unsafe.Pointer, rotation float32, stops unsafe.Pointer, nStops uintptr)
	//c0:fn Sym.GtkSnapshotAppendFill
	GtkSnapshotAppendFill(snapshot uintptr, path uintptr, fillRule int32, color unsafe.Pointer)
	//c0:fn Sym.GtkSnapshotAppendInsetShadow
	GtkSnapshotAppendInsetShadow(snapshot uintptr, outline unsafe.Pointer, color unsafe.Pointer, dx float32, dy float32, spread float32, blurRadius float32)
	//c0:fn Sym.GtkSnapshotAppendLayout
	GtkSnapshotAppendLayout(snapshot uintptr, layout uintptr, color unsafe.Pointer)
	//c0:fn Sym.GtkSnapshotAppendLinearGradient
	GtkSnapshotAppendLinearGradient(snapshot uintptr, bounds unsafe.Pointer, startPoint unsafe.Pointer, endPoint unsafe.Pointer, stops unsafe.Pointer, nStops uintptr)
	//c0:fn Sym.GtkSnapshotAppendNode
	GtkSnapshotAppendNode(snapshot uintptr, node uintptr)
	//c0:fn Sym.GtkSnapshotAppendOutsetShadow
	GtkSnapshotAppendOutsetShadow(snapshot uintptr, outline unsafe.Pointer, color unsafe.Pointer, dx float32, dy float32, spread float32, blurRadius float32)
	//c0:fn Sym.GtkSnapshotAppendRadialGradient
	GtkSnapshotAppendRadialGradient(snapshot uintptr, bounds unsafe.Pointer, center unsafe.Pointer, hradius float32, vradius float32, start float32, end float32, stops unsafe.Pointer, nStops uintptr)
	//c0:fn Sym.GtkSnapshotAppendScaledTexture
	GtkSnapshotAppendScaledTexture(snapshot uintptr, texture uintptr, filter int32, bounds unsafe.Pointer)
	//c0:fn Sym.GtkSnapshotAppendStroke
	GtkSnapshotAppendStroke(snapshot uintptr, path uintptr, stroke uintptr, color unsafe.Pointer)
	//c0:fn Sym.GtkSnapshotAppendTexture
	GtkSnapshotAppendTexture(snapshot uintptr, texture uintptr, bounds unsafe.Pointer)
	//c0:fn Sym.GtkSnapshotFreeToNode
	GtkSnapshotFreeToNode(snapshot uintptr) uintptr
	//c0:fn Sym.GtkSnapshotNew
	GtkSnapshotNew() uintptr
	//c0:fn Sym.GtkSnapshotPop
	GtkSnapshotPop(snapshot uintptr)
	//c0:fn Sym.GtkSnapshotPushBlend
	GtkSnapshotPushBlend(snapshot uintptr, blendMode int32)
	//c0:fn Sym.GtkSnapshotPushBlur
	GtkSnapshotPushBlur(snapshot uintptr, radius float64)
	//c0:fn Sym.GtkSnapshotPushClip
	GtkSnapshotPushClip(snapshot uintptr, bounds unsafe.Pointer)
	//c0:fn Sym.GtkSnapshotPushColorMatrix
	GtkSnapshotPushColorMatrix(snapshot uintptr, colorMatrix unsafe.Pointer, colorOffset unsafe.Pointer)
	//c0:fn Sym.GtkSnapshotPushFill
	GtkSnapshotPushFill(snapshot uintptr, path uintptr, fillRule int32)
	//c0:fn Sym.GtkSnapshotPushMask
	GtkSnapshotPushMask(snapshot uintptr, maskMode int32)
	//c0:fn Sym.GtkSnapshotPushOpacity
	GtkSnapshotPushOpacity(snapshot uintptr, opacity float64)
	//c0:fn Sym.GtkSnapshotPushRoundedClip
	GtkSnapshotPushRoundedClip(snapshot uintptr, bounds unsafe.Pointer)
	//c0:fn Sym.GtkSnapshotPushShadow
	GtkSnapshotPushShadow(snapshot uintptr, shadow unsafe.Pointer, nShadows uintptr)
	//c0:fn Sym.GtkSnapshotRestore
	GtkSnapshotRestore(snapshot uintptr)
	//c0:fn Sym.GtkSnapshotSave
	GtkSnapshotSave(snapshot uintptr)
	//c0:fn Sym.GtkSnapshotScale
	GtkSnapshotScale(snapshot uintptr, factorX float32, factorY float32)
	//c0:fn Sym.GtkSnapshotTransform
	GtkSnapshotTransform(snapshot uintptr, transform uintptr)
	//c0:fn Sym.GtkSnapshotTranslate
	GtkSnapshotTranslate(snapshot uintptr, point unsafe.Pointer)
}
