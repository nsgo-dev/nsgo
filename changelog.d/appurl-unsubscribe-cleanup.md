### Fixed

- Detach the owner cleanup, release the callback reference, and cancel pending in-flight dispatch immediately when unsubscribing a `Scope.OnAppURLChange` observer (#4319).
