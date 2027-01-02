---
title: Networking
description: Make requests, follow the network's state, discover local services and download in the background.
group: Platform features
order: 66
---

## Requests

Go's `net/http` works on every target. Signals belong to the engine's goroutine, so hand results back with `cx.Post`:

```go
go func() {
	resp, err := http.Get("https://api.example.com/items")
	if err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	defer resp.Body.Close()
	var items []Item
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	cx.Post(func() { list.Set(items) })
}()
```

`core.NewResource` does this for you: it loads on its own goroutine, reloads when its source changes, and cancels a stale request:

```go
items := core.NewResource(cx, func() (string, bool) { return query.Get(), query.Get() != "" },
	func(ctx context.Context, q string, _ core.ResourceInfo) ([]Item, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/items?q="+url.QueryEscape(q), nil)
		if err != nil {
			return nil, err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var list []Item
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			return nil, err
		}
		return list, nil
	})
```

- `items.Get()`, `items.Err()` and `items.Loading()` follow the load.
- `items.Await()` returns the resolved value directly, propagates pending state through derived `core.NewMemo`s and `core.Suspense`, and raises load errors to the nearest `core.Catch`.
- `items.Refetch()` retries; `items.Mutate` sets a value at once, for optimistic updates.

`core.Suspense` shows a fallback while resources or async reads under `Content` are pending, including reads routed through derived `core.NewMemo`s:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## Async memos and transitions

`core.NewAsyncMemo` (`core.NewAsyncMemoFunc` with custom equality) creates a lazy async derived value that waits until first read (or `Refetch`) before evaluating its `source` and starting `fetch`:

```go
user := core.NewAsyncMemo(cx,
	func() (string, bool) { id := userID.Get(); return id, id != "" },
	func(ctx context.Context, id string) (User, error) { return fetchUser(ctx, id) },
)
posts := core.NewAsyncMemo(cx,
	func() (string, bool) { return user.Get().Handle, true },
	func(ctx context.Context, handle string) ([]Post, error) { return fetchPosts(ctx, handle) },
)
summary := core.NewMemo(cx, func() string {
	return fmt.Sprintf("%s (%d posts)", user.Get().Name, len(posts.Get()))
})
```

- Because `source` runs tracked inside the reactive graph, reading `user.Get()` (or `Resource.Await()`) inside `posts`'s `source` chains automatically and waits until `user` resolves before fetching `posts`.
- `Get()` propagates pending state to derived `core.NewMemo`s, `core.Watch`, and `core.Suspense`, and raises load errors to `core.Catch`. `Latest()`, `Pending()`, `Err()`, `Refetch()` and `Mutate()` read or control state without suspending or raising.
- `core.IsPending(cx, func() { _ = summary.Get() })` checks whether any read inside the function hits a pending async source without suspending the caller.
- `core.Latest(cx, func() string { return summary.Get() })` reads the last resolved value during refreshes instead of suspending, returning `ok == false` before the first resolution.

Wrap source updates in a `core.AsyncTransition` (`core.NewAsyncTransition`) so existing UI keeps showing previously resolved values instead of flashing back to `Suspense`'s `Fallback` while chained refreshes load:

```go
tr := core.NewAsyncTransition(cx)

ui.Button{
	TextFunc: func() string {
		if tr.Pending() {
			return "Switching..."
		}
		return "Next user"
	},
	OnPress: func() { tr.Start(func() { userID.Set(nextID) }) },
}
```

## The system's proxy

`net/http` reads proxies only from the environment, which apps started from an icon seldom have. `systemproxy.ForRequest`, from `github.com/nsgo-dev/nsgo/systemproxy`, answers with the proxy of the system's settings on macOS, iOS, Windows, Linux and Android:

```go
transport := http.DefaultTransport.(*http.Transport).Clone()
transport.Proxy = systemproxy.ForRequest
client := &http.Client{Transport: transport}
```

- The settings' exceptions, hosts a PAC file sends `DIRECT`, and loopback addresses are reached directly.
- A change of the settings holds for the next request.
- On desktops `HTTPS_PROXY` and `HTTP_PROXY` win where they are set. On the web the browser applies its own proxy.

## Network state

`cx.Env().Network()` says whether the device is `Online` and whether the connection is `Expensive`. `cx.OnNetworkChange` hears changes. Being online does not mean a given server answers.

## Discovering local services

`cx.AdvertiseService` publishes a service on the local network, and `cx.BrowseServices` finds them, with Bonjour, Android's NSD or Avahi. `cx.Env().CanDiscoverServices()` says whether it works.

On Apple platforms, declare the service types and explain local network access:

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## Background downloads

`cx.Download` keeps downloading while the app is in the background on iOS, macOS and Android, and streams in process with pause/resume and persisted results on Windows and Linux. Start it from a user action; Android also needs `android.background_downloads: true`.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` reports progress; register it again at launch to see transfers that continued.
- `task.Pause()`, `Resume()` and `Cancel()` control it.
- `CertificatePEM` pins a server's certificate, such as a home NAS's. A self-signed certificate also needs an App Transport Security exception on Apple platforms:

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Android dataSync keep-alive

An app with its own transfer code can keep Android from stopping it in the background with `mobile.StartDataSync`. Enable `android.data_sync: true` first.

```go
ds, err := mobile.StartDataSync(mobile.DataSyncOptions{
	Notification: mobile.DataSyncNotification{
		Title:         "Syncing files",
		Body:          "Preparing transfer...",
		Indeterminate: true,
	},
	OnTimeout: func() {
		flushTransferCheckpoints()
	},
})
if err != nil {
	// mobile.ErrDataSyncNotAllowed when started outside an eligible foreground state;
	// mobile.ErrDataSyncUnavailable when android.data_sync is not enabled.
	return err
}
defer ds.Stop()
ds.Update(mobile.DataSyncNotification{
	Title:   "Syncing files",
	Body:    "archive.zip",
	Current: sentBytes,
	Total:   totalBytes,
})
```

Each transfer can start its own session; they share one notification until the last one stops. Elsewhere it does nothing.
