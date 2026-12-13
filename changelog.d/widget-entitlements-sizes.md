### Fixed

- Let iOS simulator builds reach the app group they share with their widgets, so `widget.Available` is true there (#4342 by @oneo-me).
- Answer `RequestNotificationPermission` on Android, which the code scanner's prompt took, and refresh Live Updates' state with it, when the user changes notifications in the system's settings and when the user dismisses one, so `widget.StartActivity` works once they are allowed and an update right after a start is not refused as ended (#4342 by @oneo-me).
- Draw an Android widget's family from its width and height together, falling back to the nearest declared family, and size each kind's widgets by its smallest declared family, so a kind of small and medium can be two rows tall and shows its medium view (#4342 by @oneo-me).
- Answer speech recognition's microphone prompt on Android, which the system permissions' took (#4342 by @oneo-me).
