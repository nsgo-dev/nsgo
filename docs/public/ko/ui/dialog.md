---
title: 대화상자
description: 모달, 시트, 알림.
group: 컴포넌트
order: 51
---

`ui.Dialog`는 앱 위에 면을 띄우며, [`ui.SetAdapt`](../ui.md)를 쓰면 작은 창에서는 아래에서 올라오는 시트입니다.

```go preview=dialog/basic height=360
open := core.NewSignal(cx, false)
ui.Dialog{
	Open:         open.Get,
	OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) },
	Title:        "Rename the file",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { open.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

## 열고 닫기

열림 여부는 앱이 갖습니다. `OnOpenChange`는 Esc나 바깥 탭 같은 닫기 요청을 이유와 함께 받습니다.

- `NoCloseOnEscape`와 `NoCloseOnBackdropPress`로 열린 채 둡니다.
- `Title`, `Description`, `Footer`로 채우고, `Bare`는 면 전체를 `Children`에 맡깁니다.
- `Description`과 `Children`이 창보다 높으면 제목과 푸터 사이에서 스크롤됩니다. 그 안의 `core.Scroll`이나 `core.List`는 남은 공간을 차지하고 스스로 스크롤합니다.
- `Leading`과 `Trailing`은 제목 옆에 취소, 완료 같은 버튼을 둡니다.
- `Style`과 `StyleFunc`로 면의 스타일을 바꿉니다.

## 시트

`ui.Sheet`는 아래에서 올라오는 패널입니다. 바깥 탭, Esc, 뒤로가 `OnClose`를 호출하고, `CloseOnSwipe`로 아래로 스와이프해도 닫힙니다.

`Detents`(`base.DetentMedium`, `DetentLarge`, `DetentHeight`, `DetentFraction`)로 시트와 `ui.Dialog`의 시트 형태를 그 높이에 머물게 합니다. `DefaultDetent`는 처음 높이를 고르고, `Detent`와 `OnDetentChange`로 제어하며, 스크린 리더로 조절할 수 있는 그래버가 그 사이를 오갑니다. `NoGrabber`는 `ui.Dialog`의 그래버를 숨깁니다.

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## 알림

`ui.AlertDialog`는 확인을 받습니다. 어느 동작이든 닫히며, 바깥 탭으로는 닫히지 않습니다.

```go preview=dialog/alert height=320
ui.AlertDialog{
	Open:         confirm.Get,
	OnOpenChange: func(v bool, _ base.Reason) { confirm.Set(v) },
	Title:        "Delete the note?",
	Description:  "This cannot be undone.",
	Actions: []ui.AlertAction{
		{Text: "Cancel", Variant: ui.ButtonSecondary, Role: core.AlertCancel},
		{Text: "Delete", Variant: ui.ButtonDanger, Role: core.AlertDestructive, Default: true, OnPress: remove},
	},
}
```

- `Role: core.AlertCancel`은 Esc나 뒤로에서 실행됩니다.
- `Default: true`는 Return에서 실행되고 포커스를 받습니다.

시스템 자체 알림에는 `cx.ShowAlert`를 쓰세요([플랫폼 서비스](../services.md#알림창과-클립보드)).

## 접근성

대화상자는 열릴 때 제목과 설명을 읽어 줍니다. 포커스가 안으로 이동하고 닫히면 돌아갑니다.

자신만의 외형이나 iOS의 표시 방식이 필요하면 [`base.Dialog`와 `base.Sheet`](../authoring/base.md#dialog)를 쓰세요.
