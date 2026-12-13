---
title: 範例：待辦事項應用程式
description: 用 訊號、清單和測試做一個小小的待辦事項應用程式。
group: 快速開始
order: 11
---

做一個待辦事項應用程式：新增條目、勾選完成、刪除。完成[環境設定](../getting-started.md)後，大約十分鐘。

## 建立應用程式

```sh
nsgo init -module example.com/todo todo
cd todo
nsgo dev
```

## 編寫應用程式

把 `app.go` 替換為：

```go program height=480
package main

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type todo struct {
	id   int
	text string
	done bool
}

func main() { nsgo.Run(Root) }

func Root(cx *core.Scope) core.Node {
	items := core.NewSignalFunc(cx, []todo{}, nil)
	draft := core.NewSignal(cx, "")
	nextID := core.NewSignal(cx, 1)
	colors := ui.ColorsOf(cx)

	add := func() {
		text := strings.TrimSpace(draft.Get())
		if text == "" {
			return
		}
		id := nextID.Get()
		nextID.Set(id + 1)
		items.Update(func(list []todo) []todo {
			return append(list, todo{id: id, text: text})
		})
		draft.Set("")
	}
	setDone := func(id int, done bool) {
		items.Update(func(list []todo) []todo {
			next := append([]todo(nil), list...)
			for i := range next {
				if next[i].id == id {
					next[i].done = done
				}
			}
			return next
		})
	}
	remove := func(id int) {
		items.Update(func(list []todo) []todo {
			out := list[:0:0]
			for _, it := range list {
				if it.id != id {
					out = append(out, it)
				}
			}
			return out
		})
	}
	left := func() int {
		n := 0
		for _, it := range items.Get() {
			if !it.done {
				n++
			}
		}
		return n
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, Padding: core.All(24), PaddingEnv: core.EnvAll(core.EnvSafeArea), Gap: 16},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background()}
		},
		Children: []core.Node{
			ui.Text("待辦", 28, ui.Bold, colors.Text),
			core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: []core.Node{
				ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "要做什麼？",
					OnSubmit: func(string) { add() }, TestID: "draft", Style: core.Style{FlexGrow: 1}},
				ui.Button{Text: "新增", Icon: lucide.Plus, OnPress: add, TestID: "add"},
			}},
			ui.Textf(func() string { return fmt.Sprintf("%d 項未完成", left()) }, 13, ui.Regular, colors.Muted),
			core.List{
				Count:         func() int { return len(items.Get()) },
				Key:           func(i int) any { return items.Get()[i].id },
				EstimatedSize: 44,
				Style:         core.Style{FlexGrow: 1},
				Empty:         ui.Text("還沒有待辦，在上方新增一項。", 13, ui.Regular, colors.Muted),
				Row: func(cx *core.Scope, row core.ListRow) core.Node {
					current := func() todo { return items.Get()[row.Index()] }
					return core.View{
						TestIDFunc: func() string { return fmt.Sprintf("todo-%d", current().id) },
						Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Padding: core.Symmetric(8, 0)},
						Children: []core.Node{
							ui.Checkbox{
								Checked:  func() bool { return current().done },
								OnChange: func(done bool) { setDone(current().id, done) },
								TextFunc: func() string { return current().text },
								Style:    core.Style{FlexGrow: 1},
							},
							ui.IconButton{Icon: lucide.Trash, Label: "刪除", Variant: ui.IconButtonGhost,
								OnPress: func() { remove(current().id) }},
						},
					}
				},
			},
		},
	}
}
```

儲存後應用程式會重新啟動。輸入一項任務，點選**新增**，再勾選它。

## 原理

- **狀態放在 訊號 裡**：`items`、`draft` 和 `nextID` 都是 訊號。某個 訊號 變化時，只有讀取它的地方會更新。切片要用 `core.NewSignalFunc`，因為 `core.NewSignal` 用 `==` 比較。
- 新增或刪除待辦時，`Key` 用各項的 `id` 識別它。
- **檢視按 flexbox 版面配置**：根 `core.View` 用 `FlexGrow: 1` 填滿視窗；輸入行設定 `Direction: core.Row`。
- **輸入框是受控的**：`draft.Get` 是它的值，`draft.Set` 接收每次變化。按回車時 `OnSubmit` 新增任務。
- `core.List` 會重複使用儲存格。文字、勾選狀態、測試 ID 和操作都透過 `current()` 讀取目前的待辦。清單為空時顯示 `Empty`。
- **外觀來自 `ui`**：它的控制項跟隨主題的淺色或深色。`ui.ColorsOf(cx)` 給應用程式自己繪製的部分提供同樣的顏色。

## 測試

把 `app_test.go` 替換為：

```go
package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestAddCompleteAndDelete(t *testing.T) {
	app := nsgotest.Start(t, Root)
	app.Find("text:還沒有待辦，在上方新增一項。")
	for i, task := range []string{"買牛奶", "買茶葉"} {
		app.Type("id:draft", task)
		app.Press("id:add")
		row := fmt.Sprintf("id:todo-%d >> ", i+1)
		app.WaitFor(row+"text:"+task, time.Second)
		app.Press(row + "role:checkbox")
		app.WaitFor("text:0 項未完成", time.Second)
		app.Press(row + "role:button 刪除")
		app.WaitFor("text:還沒有待辦，在上方新增一項。", time.Second)
	}
}
```

```sh
nsgo test
```

測試在無視窗模式下啟動應用程式，按文字或測試 ID 找到元素，像使用者一樣操作。`nsgo test -target ios_simulator` 在模擬器中執行同樣的測試。

## 發佈

```sh
nsgo build
```

它為 `nsgo.yaml` 中的每個目標建置發佈套件，放在 `dist/` 下。安裝程式、簽署和應用程式商店見[建置](../building/index.md)。

## 下一步

- [筆記應用程式](notes.md)和[GitHub 熱門儲存庫](repos.md)：另外兩個應用程式。
- [元件與狀態](../components.md)、[版面配置](../layout.md)和[樣式](../styles.md)。
- [測試](../testing.md)。
