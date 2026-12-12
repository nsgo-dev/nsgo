### Fixed

- Report a Windows web view that WebView2 cannot create, such as in a session whose desktop shell is not running, to `OnError` and the log with its HRESULT, instead of leaving the page blank with no error (#4219).
