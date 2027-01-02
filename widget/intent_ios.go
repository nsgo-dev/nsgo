//go:build ios

package widget

import (
	"encoding/json"
	"sync"

	"github.com/ebitengine/purego"
)

var intentListening sync.Once

// listenIntents has the library report intents (widgets/Intents.swift), which it keeps until then: the one that started the app in the background waits for it. Embedded hosts link NSGoIntents into the host binary (RTLD_DEFAULT); standalone apps carry NSGoWidgetKit.framework in Frameworks.
func listenIntents() {
	intentListening.Do(func() {
		lib, listen, ok := intentLibrary()
		if !ok {
			return
		}
		var reply func(run int64, text string, failed int32)
		purego.RegisterLibFunc(&reply, lib, "nsgo_intent_answer")
		purego.SyscallN(listen, purego.NewCallback(func(run int64, id, values, language uintptr) {
			in := Intent{ID: cString(id), Language: cString(language)}
			_ = json.Unmarshal([]byte(cString(values)), &in.Values)
			go func() {
				text, err := answerIntent(in)
				if err != nil {
					reply(run, err.Error(), 1)
					return
				}
				reply(run, text, 0)
			}()
		}))
	})
}

func intentLibrary() (lib, listen uintptr, ok bool) {
	if listen, err := purego.Dlsym(purego.RTLD_DEFAULT, "nsgo_intent_listen"); err == nil {
		if _, err := purego.Dlsym(purego.RTLD_DEFAULT, "nsgo_intent_answer"); err == nil {
			return purego.RTLD_DEFAULT, listen, true
		}
	}
	lib, err := kit()
	if err != nil {
		return 0, 0, false
	}
	listen, err = purego.Dlsym(lib, "nsgo_intent_listen")
	if err != nil {
		return 0, 0, false
	}
	if _, err := purego.Dlsym(lib, "nsgo_intent_answer"); err != nil {
		return 0, 0, false
	}
	return lib, listen, true
}
