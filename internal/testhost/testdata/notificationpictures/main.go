// Command notificationpictures shows and schedules notifications carrying both an Icon (avatar) and an Image (large picture) for checking on devices and desktop sessions (#5195).
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// makeIcon draws a 128x128 emerald-green square with a white inner diamond so it stands out in the app-icon slot.
func makeIcon() *image.RGBA {
	const size = 128
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	bg := color.RGBA{R: 16, G: 185, B: 129, A: 255}
	fg := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	border := color.RGBA{R: 6, G: 95, B: 70, A: 255}
	c := size / 2
	for y := range size {
		for x := range size {
			switch {
			case x < 10 || x >= size-10 || y < 10 || y >= size-10:
				img.SetRGBA(x, y, border)
			case abs(x-c)+abs(y-c) < 34:
				img.SetRGBA(x, y, fg)
			default:
				img.SetRGBA(x, y, bg)
			}
		}
	}
	return img
}

// makeImage draws a 364x180 orange-and-blue split landscape banner with a yellow sun so it stands out as the large inline/big picture.
func makeImage() *image.RGBA {
	const w, h = 364, 180
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	sky := color.RGBA{R: 37, G: 99, B: 235, A: 255}
	ground := color.RGBA{R: 234, G: 88, B: 12, A: 255}
	sun := color.RGBA{R: 250, G: 204, B: 21, A: 255}
	for y := range h {
		for x := range w {
			dx, dy := x-w/2, y-h/2
			switch {
			case dx*dx+dy*dy <= 38*38:
				img.SetRGBA(x, y, sun)
			case y < h/2:
				img.SetRGBA(x, y, sky)
			default:
				img.SetRGBA(x, y, ground)
			}
		}
	}
	return img
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func main() {
	phase := flag.String("phase", os.Getenv("NSGO_NOTIFICATION_PHASE"), "show, schedule or clear")
	delay := flag.Duration("delay", 15*time.Second, "delay for scheduled notification")
	flag.Parse()
	icon := makeIcon()
	picture := makeImage()
	nsgo.Run(func(cx *core.Scope) core.Node {
		write := func(name, text string) {
			if err := os.MkdirAll(cx.DataDir(), 0o700); err != nil {
				log.Print(err)
				return
			}
			if err := os.WriteFile(filepath.Join(cx.DataDir(), name+".txt"), []byte(text), 0o600); err != nil {
				log.Print(err)
			}
		}
		post := func(name string, at time.Time) {
			cx.RequestNotificationPermission(func(p core.NotificationPermission) {
				if p != core.NotificationsGranted {
					write(name, "permission: "+p.String()+"\n")
					return
				}
				env := cx.Env()
				id := "pic5195-" + name
				now := time.Now()
				n := core.Notification{
					ID:     id,
					Title:  "NSGo 5195 " + name,
					Body:   "Green diamond Icon, blue/orange Image",
					Icon:   core.ImageSource{Pixels: icon},
					Image:  core.ImageSource{Pixels: picture},
					Silent: true,
					At:     at,
				}
				err := cx.ShowNotification(n, func(ok bool) {
					write(name, fmt.Sprintf("accepted: %t\ncan_icon: %t\ncan_image: %t\ncan_schedule: %t\nposted: %s\ndue: %s\n",
						ok, env.CanNotificationIcon(), env.CanNotificationImage(), env.CanScheduleNotifications(),
						now.Format(time.RFC3339Nano), at.Format(time.RFC3339Nano)))
				})
				if err != nil {
					write(name, "FAIL: "+err.Error()+"\n")
				}
			})
		}
		show := func() { post("show", time.Time{}) }
		schedule := func() { post("schedule", time.Now().Add(*delay)) }
		switch *phase {
		case "show":
			show()
		case "schedule":
			schedule()
		case "clear":
			cx.CloseNotifications()
			write("clear", "cleared this fixture's notifications\n")
		}
		return core.View{Style: core.Style{Padding: core.All(24), Gap: 16}, Children: []core.Node{
			core.Text{Content: "NSGo 5195 notification pictures fixture"},
			ui.Button{Text: "Show with Icon and Image", OnPress: show},
			ui.Button{Text: "Schedule with Icon and Image", OnPress: schedule},
			ui.Button{Text: "Clear owned notifications", OnPress: cx.CloseNotifications},
		}}
	})
}
