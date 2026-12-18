package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func main() {
	show := flag.Bool("show", os.Getenv("NSGO_NOTIFICATION_SHOW") != "", "show the notification as the app starts")
	flag.Parse()
	nsgo.Run(func(cx *core.Scope) core.Node {
		record := func(line string) {
			if err := os.MkdirAll(cx.DataDir(), 0o700); err != nil {
				log.Print(err)
				return
			}
			f, err := os.OpenFile(filepath.Join(cx.DataDir(), "responses.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
			if err != nil {
				log.Print(err)
				return
			}
			defer f.Close()
			fmt.Fprintf(f, "%s %s %s\n", time.Now().Format(time.RFC3339Nano), cx.Env().Lifecycle(), line)
		}
		cx.OnNotificationAction(func(r core.NotificationResponse) {
			record(fmt.Sprintf("action id=%q action=%q text=%q", r.NotificationID, r.ActionID, r.Text))
		})
		cx.OnNotificationPress(func(id string) { record(fmt.Sprintf("press id=%q", id)) })
		notify := func() {
			cx.RequestNotificationPermission(func(p core.NotificationPermission) {
				if p != core.NotificationsGranted {
					record("permission " + p.String())
					return
				}
				env := cx.Env()
				cx.ShowNotification(core.Notification{
					ID: "ask4924", Title: "NSGo 4924 actions", Body: "Allow, deny or reply", Silent: true,
					Actions: []core.NotificationAction{
						{ID: "allow", Title: "Allow"},
						{ID: "deny", Title: "Deny", Destructive: true},
						{ID: "reply", Title: "Reply", Reply: true, ReplyPlaceholder: "Say something"},
					},
				}, func(ok bool) {
					record(fmt.Sprintf("shown %v actions=%v reply=%v", ok, env.CanNotificationActions(), env.CanNotificationReply()))
				})
			})
		}
		if *show {
			notify()
		}
		return core.View{Style: core.Style{Padding: core.All(24), Gap: 16}, Children: []core.Node{
			core.Text{Content: "NSGo 4924 notification actions fixture"},
			ui.Button{Text: "Show a notification with actions", OnPress: notify},
			ui.Button{Text: "Clear owned notifications", OnPress: func() { cx.CloseNotifications() }},
		}}
	})
}
