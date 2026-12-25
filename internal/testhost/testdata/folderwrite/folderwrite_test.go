package folderwrite_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/nsgo-dev/nsgo"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

// receive does what an app receiving a file does: a .part file created and written in pieces, renamed once complete over a stale copy, then a second file removed and an empty folder made and removed.
func receive(d core.Directory, payload []byte) error {
	if w, err := d.Create("a"); err != nil {
		return fmt.Errorf("create stale: %w", err)
	} else {
		io.WriteString(w, "stale")
		if err := w.Close(); err != nil {
			return err
		}
	}
	w, err := d.Create("a.part")
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	for p := payload; len(p) > 0; {
		n := min(len(p), 300_000)
		if _, err := w.Write(p[:n]); err != nil {
			return fmt.Errorf("write: %w", err)
		}
		p = p[n:]
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("close: %w", err)
	}
	if err := d.Rename("a.part", "a"); err != nil {
		return fmt.Errorf("rename: %w", err)
	}
	got, err := fs.ReadFile(d, "a")
	if err != nil {
		return fmt.Errorf("read back: %w", err)
	}
	if !bytes.Equal(got, payload) {
		return fmt.Errorf("read back %d bytes, want %d", len(got), len(payload))
	}
	if _, err := d.Stat("a.part"); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("a.part after rename: %v", err)
	}
	if w, err := d.Create("b"); err != nil {
		return err
	} else if err := w.Close(); err != nil {
		return err
	}
	if err := d.Remove("b"); err != nil {
		return fmt.Errorf("remove: %w", err)
	}
	if err := d.Mkdir("sub"); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}
	if err := d.Remove("sub"); err != nil {
		return fmt.Errorf("remove folder: %w", err)
	}
	entries, err := d.ReadDir(".")
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if strings.Join(names, ",") != "a" {
		return fmt.Errorf("the folder holds %q, want only a", names)
	}
	return nil
}

func folderApp(payload []byte, report func(string)) func(*core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		status := core.NewSignal(cx, "none")
		var token string
		set := func(s string) {
			report(s)
			cx.Post(func() { status.Set(s) })
		}
		return core.View{Children: []core.Node{
			core.View{Role: core.RoleButton, Label: "Pick", TestID: "pick", Style: core.Style{Width: core.Pt(120), Height: core.Pt(40)},
				OnPress: func(core.PressEvent) {
					cx.PickDirectories(core.PickDirectoriesOptions{Persist: true, Write: true}, func(dirs []core.Directory, err error) {
						if err != nil || len(dirs) != 1 {
							set(fmt.Sprintf("picked %d %v", len(dirs), err))
							return
						}
						d := dirs[0]
						token = d.Token
						go func() {
							if !d.Writable || !strings.HasPrefix(d.Token, "rw:content://") {
								set(fmt.Sprintf("not writable %+v", d))
								return
							}
							if err := receive(d, payload); err != nil {
								set("failed " + err.Error())
								return
							}
							report("picked " + d.Name + " " + d.Token)
							set("written")
						}()
					})
				}},
			core.View{Role: core.RoleButton, Label: "Reopen", TestID: "reopen", Style: core.Style{Width: core.Pt(120), Height: core.Pt(40)},
				OnPress: func(core.PressEvent) {
					cx.OpenDirectory(token, func(d core.Directory, err error) {
						if err != nil {
							set("reopen failed " + err.Error())
							return
						}
						go func() {
							info, err := d.Stat("a")
							if err != nil || info.Size() != int64(len(payload)) || !d.Writable || d.Token != token {
								set(fmt.Sprintf("wrong after reopen %+v %v %v", d, info, err))
								return
							}
							if w, err := d.Create("c"); err != nil {
								set("create after reopen failed " + err.Error())
								return
							} else {
								w.Close()
							}
							if err := d.Remove("c"); err != nil {
								set("remove after reopen failed " + err.Error())
								return
							}
							set("reopened")
						}()
					})
				}},
			core.View{Role: core.RoleButton, Label: "Read only", TestID: "readonly", Style: core.Style{Width: core.Pt(120), Height: core.Pt(40)},
				OnPress: func(core.PressEvent) {
					// The token without its write mark is the folder reopened without Write.
					raw, _ := driver.ParseDirectoryToken(token)
					cx.OpenDirectory(raw, func(d core.Directory, err error) {
						if err != nil {
							set("readonly reopen failed " + err.Error())
							return
						}
						go func() {
							if _, err := d.Create("x"); !errors.Is(err, fs.ErrPermission) || d.Writable {
								set(fmt.Sprintf("readonly wrong %v %v", d.Writable, err))
								return
							}
							if _, err := d.Stat("a"); err != nil {
								set("readonly stat failed " + err.Error())
								return
							}
							set("readonly refused")
						}()
					})
				}},
			core.View{Role: core.RoleButton, Label: "Release", TestID: "release", Style: core.Style{Width: core.Pt(120), Height: core.Pt(40)},
				OnPress: func(core.PressEvent) {
					cx.ReleaseDirectory(token, func(err error) {
						if err != nil {
							set("release failed " + err.Error())
							return
						}
						cx.OpenDirectory(token, func(_ core.Directory, err error) {
							if err == nil {
								set("the grant outlived its release")
								return
							}
							set("released")
						})
					})
				}},
			core.Text{ContentFunc: status.Get},
		}}
	}
}

// TestAndroidPickedFolderWrites needs someone, or adb, to pick a folder in the document tree picker when it shows: set NSGO_FOLDER_WRITE_PICK=1.
func TestAndroidPickedFolderWrites(t *testing.T) {
	if nsgotest.Target() != "android" || os.Getenv("NSGO_FOLDER_WRITE_PICK") != "1" {
		t.Skip("picks a folder on an Android device; set NSGO_FOLDER_WRITE_PICK=1")
	}
	payload := bytes.Repeat([]byte("0123456789abcdef"), 3<<20/16+7)
	app := nsgotest.Start(t, folderApp(payload, func(s string) { t.Log(s) }))
	app.Press("id:pick")
	t.Log("NSGO_PICKER_OPEN")
	app.WaitFor("text:written", 3*time.Minute)
	app.Press("id:reopen")
	app.WaitFor("text:reopened", 30*time.Second)
	app.Press("id:readonly")
	app.WaitFor("text:readonly refused", 30*time.Second)
	if os.Getenv("NSGO_FOLDER_WRITE_RELEASE") == "1" {
		app.Press("id:release")
		app.WaitFor("text:released", 30*time.Second)
	}
}
