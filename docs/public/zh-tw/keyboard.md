---
title: 鍵盤與指標
description: 鍵盤快捷鍵、快捷鍵錄製、輪詢按鍵、滑鼠按鍵和指標鎖定。
group: 平台功能
order: 64
---

## 快捷鍵

`cx.OnKey` 在所屬內容顯示時繫結快捷鍵。多鍵序列也可以：

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` 在 Apple 平台上是 Command，其他平台是 Control。
- `cx.OnKeyWith` 接受選項，比如 `Title` 會把快捷鍵列入 iPad 的鍵盤選單。
- `cx.KeyLabel` 按平台的方式寫出快捷鍵，比如 `⌘K` 或 `Ctrl+K`。
- 應用程式選單中的編輯項作用於聚焦的文字欄位。

## 錄製快捷鍵

`Focusable` 檢視的 `OnKeyDown` 最先收到每個按鍵；返回 `true` 就不會交給應用程式的快捷鍵。`KeyEvent.Shortcut()` 按 `OnKey` 接受的格式寫出按鍵：

```go
core.View{
	Focusable: func() bool { return true },
	OnKeyDown: func(e core.KeyEvent) bool {
		if s := e.Shortcut(); s != "" {
			shortcut.Set(s)
		}
		return true
	},
	OnKeyUp: func(core.KeyEvent) { recording.Set(false) },
	Children: []core.Node{core.Text{ContentFunc: shortcut.Get}},
}
```

取得焦點的文字輸入框會把 Tab 與 Shift+Tab（僅單行輸入框）以及 F1–F24 交給外層視圖的 `OnKeyDown`，由近而遠，先於它自己的 Tab 移動焦點。其他按鍵仍歸輸入框，輸入法組字期間不傳遞任何按鍵。

## 按鍵與滑鼠按鍵

遊戲改為輪詢按鍵：在幀迴圈中用 `core.KeyHeld(cx, "left")` 和 `core.KeysDown(cx)` 讀取按住的鍵：

```go
var loop func(time.Time)
loop = func(time.Time) {
	if core.KeyHeld(cx, "left") {
		x.Update(func(x float32) float32 { return x - 4 })
	}
	if core.KeyHeld(cx, "right") {
		x.Update(func(x float32) float32 { return x + 4 })
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

- `core.KeyCodeHeld(cx, "KeyW")` 讀取物理位置，與鍵盤版面配置無關；`core.KeyCodeLabel` 給出它在使用者鍵盤上的標籤。
- `View.OnMouseDown` 和 `OnMouseUp` 在桌面和 Web 上報告每個滑鼠按鍵；`core.MouseButtonHeld` 輪詢它們。
- `View.OnAuxClick` 在 `OnMouseUp` 之後收到右鍵、中鍵、上一頁、下一頁或其他按鍵的點按，除非情境選單接手。

## 指標鎖定

做遊戲視角時，在按下時呼叫 `ref.LockPointer()`。指標會隱藏並停住，`OnPointerDelta(dx, dy)` 報告移動。呼叫返回的函式釋放鎖定；按 Esc 也會釋放並呼叫 `OnPointerUnlock`。`cx.Env().CanLockPointer()` 說明是否支援。
