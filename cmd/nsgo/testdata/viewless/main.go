// Command viewless is the app of TestAndroidNativePackagedView/process_services: it uses the system's services while its host shows no view of it. The test writes a file named after one of steps into the app's data directory, and the app answers with a report beside it, a line for each service.
package main

import (
	"context"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/camera"
	"github.com/nsgo-dev/nsgo/cloud"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gameservices"
	"github.com/nsgo-dev/nsgo/microphone"
)

// patience is how long a service gets to answer, longer than any takes.
const patience = 10 * time.Second

func main() { nsgo.Run(app) }

type step struct {
	name string
	// run answers once; it runs on a goroutine of its own, ui on the app's.
	run func(cx *core.Scope, answer func(string))
}

var steps = map[string][]step{
	"ungranted": {
		{"authorize", authorize},
		{"capture", capture},
		{"frames", frames},
		{"ask notifications", ui(func(cx *core.Scope, answer func(string)) {
			cx.RequestNotificationPermission(func(p core.NotificationPermission) { answer(p.String()) })
		})},
		{"notification", notification(core.Notification{ID: "refused", Title: "Refused"})},
	},
	"granted": {
		{"video frame", func(cx *core.Scope, answer func(string)) {
			f, err := core.ExtractVideoFrame(context.Background(), filepath.Join(cx.DataDir(), "clip.mp4"), core.VideoFrameOptions{})
			answer(result(err, fmt.Sprintf("%dx%d", f.Width, f.Height)))
		}},
		{"notification permission", ui(func(cx *core.Scope, answer func(string)) {
			cx.NotificationPermission(func(p core.NotificationPermission) { answer(p.String()) })
		})},
		{"notification", notification(core.Notification{ID: "plain", Title: "Plain Viewless"})},
		{"picture", notification(core.Notification{ID: "picture", Title: "Pictured Viewless", Image: core.ImageSource{Pixels: image.NewRGBA(image.Rect(0, 0, 8, 8))}})},
		{"scheduled", notification(core.Notification{ID: "later", Title: "Later", At: time.Now().Add(time.Hour)})},
		{"now playing", ui(func(cx *core.Scope, answer func(string)) {
			cx.SetNowPlaying(core.NowPlaying{Title: "Viewless Track", Duration: time.Minute, Commands: []core.MediaCommandKind{core.MediaPause}})
			answer("set")
		})},
		{"authorize", authorize},
		{"capture", capture},
		{"cameras", ui(func(cx *core.Scope, answer func(string)) {
			camera.Devices(cx, func(_ []camera.Device, err error) { answer(result(err, "listed")) })
		})},
		{"audio output", output},
		{"game services", ui(func(cx *core.Scope, answer func(string)) {
			gameservices.Authenticate(cx, func(_ gameservices.Player, err error) { answer(result(err, "signed in")) })
		})},
		{"cloud", ui(func(cx *core.Scope, answer func(string)) {
			cloud.Get(cx, "key", func(_ []byte, err error) { answer(result(err, "got")) })
		})},
		{"network", ui(func(cx *core.Scope, answer func(string)) {
			answer(fmt.Sprintf("online %v", core.Untracked(cx, cx.Env().Network).Online))
		})},
	},
	"offline": {
		{"network", func(cx *core.Scope, answer func(string)) {
			for range 20 {
				online := make(chan bool, 1)
				cx.Post(func() { online <- core.Untracked(cx, cx.Env().Network).Online })
				if !<-online {
					answer("online false")
					return
				}
				time.Sleep(patience / 25)
			}
			answer("online true")
		}},
	},
}

func app(cx *core.Scope) {
	nsgo.SetMainView(cx, func(*core.Scope) core.Node { return core.Text{Content: "viewless"} })
	go func() {
		for {
			for name, list := range steps {
				path := filepath.Join(cx.DataDir(), name)
				if _, err := os.Stat(path); err != nil {
					continue
				}
				os.Remove(path)
				var report strings.Builder
				for _, s := range list {
					fmt.Fprintf(&report, "%s: %s\n", s.name, run(cx, s))
				}
				// Whole at once, for the test to read.
				if os.WriteFile(path+".part", []byte(report.String()), 0o600) == nil {
					os.Rename(path+".part", path+".report")
				}
			}
			time.Sleep(200 * time.Millisecond)
		}
	}()
}

// run answers with how often the service answered where that is not once.
func run(cx *core.Scope, s step) string {
	answers := make(chan string, 8)
	start := time.Now()
	go s.run(cx, func(a string) { answers <- a })
	select {
	case a := <-answers:
		late := time.Since(start) > patience/2
		time.Sleep(200 * time.Millisecond)
		if n := len(answers); n > 0 {
			return fmt.Sprintf("%s, and %d more answers", a, n)
		}
		if late && s.name != "network" {
			return a + ", late"
		}
		return a
	case <-time.After(patience):
		return "no answer"
	}
}

func ui(fn func(cx *core.Scope, answer func(string))) func(*core.Scope, func(string)) {
	return func(cx *core.Scope, answer func(string)) { cx.Post(func() { fn(cx, answer) }) }
}

func result(err error, ok string) string {
	if err != nil {
		return "error: " + err.Error()
	}
	return ok
}

func notification(n core.Notification) func(*core.Scope, func(string)) {
	return ui(func(cx *core.Scope, answer func(string)) {
		if err := cx.ShowNotification(n, func(shown bool) { answer(fmt.Sprintf("shown %v", shown)) }); err != nil {
			answer("error: " + err.Error())
		}
	})
}

func authorize(_ *core.Scope, answer func(string)) {
	answer(result(microphone.Authorize(), "authorized"))
}

func capture(_ *core.Scope, answer func(string)) {
	s, err := microphone.Capture(16000, func([]int16) {})
	if err != nil {
		answer(result(err, ""))
		return
	}
	s.Stop()
	answer("captured")
}

func frames(cx *core.Scope, answer func(string)) {
	cx.Post(func() {
		camera.Frames(cx, camera.Options{}, func(camera.Frame) {}, func(err error) { answer(result(err, "ended")) })
	})
}

// output plays silence until the device has heard some of it.
func output(cx *core.Scope, answer func(string)) {
	opened := make(chan *audio.Output, 1)
	cx.Post(func() {
		o, err := audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: func(buf []float32) int {
			clear(buf)
			return len(buf) / 2
		}})
		if err == nil {
			err = o.Start()
		}
		if err != nil {
			answer(result(err, ""))
			return
		}
		opened <- o
	})
	o := <-opened
	for {
		if n, _ := o.Position(); n > 0 {
			o.Close()
			answer("played")
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}
