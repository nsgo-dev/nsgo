// Command notificationsounds shows and schedules notifications that play a sound file from a subdirectory of its resources, or a sound the platform names, for checking on devices that the system plays them (#3026).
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

// file is the fixture's sound, in a subdirectory of resources/ to check that each platform finds it there.
const file = "sounds/chime/approval.wav"

func main() {
	phase := flag.String("phase", os.Getenv("NSGO_NOTIFICATION_PHASE"), "show, schedule, inspect or clear")
	name := flag.String("name", os.Getenv("NSGO_NOTIFICATION_SOUND_NAME"), "a sound the platform names, played instead of the file")
	flag.Parse()
	nsgo.Run(func(cx *core.Scope) core.Node {
		write := func(phase, text string) {
			if err := os.MkdirAll(cx.DataDir(), 0700); err != nil {
				log.Print(err)
				return
			}
			if err := os.WriteFile(filepath.Join(cx.DataDir(), phase+".txt"), []byte(text), 0600); err != nil {
				log.Print(err)
			}
		}
		sound := core.NotificationSound{File: file}
		if *name != "" {
			sound = core.NotificationSound{Name: *name}
		}
		post := func(phase string, at time.Time) {
			cx.RequestNotificationPermission(func(p core.NotificationPermission) {
				if p != core.NotificationsGranted {
					write(phase, "permission: "+p.String())
					return
				}
				id := "sound3026-" + phase
				now := time.Now()
				n := core.Notification{ID: id, Title: "NSGo 3026 " + phase, Body: fmt.Sprintf("Sound %+v", sound), Sound: sound, At: at}
				err := cx.ShowNotification(n, func(ok bool) {
					write(phase, fmt.Sprintf("accepted: %t\nsound supported: %t\nsound: %+v\nposted %s\ndue %s\n", ok, cx.Env().CanNotificationSound(), sound, now.Format(time.RFC3339Nano), at.Format(time.RFC3339Nano)))
				})
				if err != nil {
					write(phase, "FAIL: "+err.Error())
				}
			})
		}
		show := func() { post("show", time.Time{}) }
		schedule := func() { post("schedule", time.Now().Add(45*time.Second)) }
		switch *phase {
		case "show":
			show()
		case "schedule":
			schedule()
		case "inspect":
			go func() { write("inspect", inspect()) }()
		case "clear":
			cx.CloseNotifications()
			write("clear", "cleared this fixture's notifications")
		}
		return core.View{Style: core.Style{Padding: core.All(24), Gap: 16}, Children: []core.Node{
			core.Text{Content: "NSGo 3026 notification sound fixture"},
			ui.Button{Text: "Show with the sound", OnPress: show},
			ui.Button{Text: "Schedule in 45 seconds", OnPress: schedule},
			ui.Button{Text: "Clear owned notifications", OnPress: cx.CloseNotifications},
		}}
	})
}
