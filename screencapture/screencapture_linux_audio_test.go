//go:build linux && !android && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"encoding/binary"
	"encoding/hex"
	"testing"
)

func TestLinuxPWFormat(t *testing.T) {
	const want = "a00000000f0000000300040003000000010000000000000004000000030000000100000000000000020000000000000004000000030000000100000000000000010001000000000004000000030000001b010000000000000300010000000000040000000400000080bb0000000000000400010000000000040000000400000002000000000000000500010000000000100000000d00000004000000030000000300000004000000"
	pod := linuxPipeWireAudioFormatPOD(linuxAudioSampleRate, linuxAudioChannels)
	raw, err := binary.Append(nil, binary.LittleEndian, pod)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(raw) != want {
		t.Fatalf("EnumFormat: %x", raw)
	}
}

func TestLinuxPWEligibility(t *testing.T) {
	for _, tc := range []struct {
		name, app, sec, clientApp, clientSec string
		want                                 bool
	}{
		{"node app", "42", "51", "52", "53", false},
		{"node sec", "51", "42", "52", "53", false},
		{"client app", "51", "52", "42", "53", false},
		{"client sec", "51", "52", "53", "42", false},
		{"unknown", "", "", "", "", false},
		{"invalid", "bad", "0", "", "", false},
		{"client only", "", "", "", "53", true},
		{"node only", "51", "", "", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newLinuxPWGraph("42")
			g.add(1, pwClient, map[string]string{"application.process.id": tc.clientApp, "pipewire.sec.pid": tc.clientSec})
			g.add(2, pwNode, map[string]string{"media.class": "Stream/Output/Audio", "client.id": "1", "application.process.id": tc.app, "pipewire.sec.pid": tc.sec})
			if g.eligible(2) != tc.want {
				t.Fatalf("want eligible=%v", tc.want)
			}
			g.capture = 2
			if g.eligible(2) {
				t.Fatal("captured own node")
			}
			g.add(3, pwNode, map[string]string{"media.class": "Audio/Sink", "application.process.id": "51"})
			if g.eligible(3) {
				t.Fatal("captured sink")
			}
		})
	}
}

func TestLinuxPWChannels(t *testing.T) {
	for _, tc := range []struct {
		channel     string
		index       uint32
		left, right bool
	}{
		{"MONO", 0, true, true}, {"FL", 0, true, false}, {"FR", 1, false, true},
		{"FC", 2, true, true}, {"LFE", 3, false, false}, {"RL", 4, true, false}, {"RR", 5, false, true},
		{"SL", 6, true, false}, {"SR", 7, false, true}, {"", 2, true, false}, {"", 3, false, true},
		{"AUX0", 1, false, true}, {"AUX1", 2, true, false}, {"", pwAny, false, false},
	} {
		p := linuxPWPort{channel: tc.channel, index: tc.index}
		if p.routesTo("FL") != tc.left || p.routesTo("FR") != tc.right || p.routesTo("FC") {
			t.Errorf("wrong route: %+v", tc)
		}
	}
}

func TestLinuxPWReconcile(t *testing.T) {
	g := newLinuxPWGraph("42")
	live := map[uintptr]linuxPWLink{}
	var seq uintptr
	check := func(want int) {
		t.Helper()
		g.reconcile(func(l linuxPWLink) uintptr { seq++; live[seq] = l; return seq }, func(proxy uintptr) {
			if _, ok := live[proxy]; !ok {
				t.Fatalf("unknown proxy %d", proxy)
			}
			delete(live, proxy)
		})
		if len(live) != want {
			t.Fatalf("live=%v want %d links", live, want)
		}
	}
	g.add(11, pwPort, map[string]string{"node.id": "10", "port.direction": "in", "audio.channel": "FL"})
	g.add(12, pwPort, map[string]string{"node.id": "10", "port.direction": "in", "audio.channel": "FR"})
	g.capture = 10
	check(0)
	g.add(21, pwPort, map[string]string{"node.id": "20", "port.direction": "out", "audio.channel": "MONO"})
	g.add(20, pwNode, map[string]string{"media.class": "Stream/Output/Audio", "client.id": "30"})
	check(0)
	g.add(30, pwClient, map[string]string{"application.process.id": "99"})
	check(2)
	check(2)
	if seq != 2 || g.links[linuxPWLink{20, 21, 10, 11}] == 0 || g.links[linuxPWLink{20, 21, 10, 12}] == 0 {
		t.Fatal(g.links)
	}
	g.remove(30)
	check(0)
	g.add(30, pwClient, map[string]string{"pipewire.sec.pid": "42"})
	check(0)
	g.remove(30)
	g.add(30, pwClient, map[string]string{"pipewire.sec.pid": "99"})
	check(2)
	g.remove(11)
	check(1)
	g.remove(21)
	check(0)
	g.add(22, pwPort, map[string]string{"node.id": "20", "port.direction": "out", "audio.channel": "FR"})
	check(1)
	g.remove(20)
	check(0)
}

func TestLinuxPWSamples(t *testing.T) {
	raw := []byte{0, 0, 0, 192, 0, 0, 128, 63}
	chunk := linuxSPAChunk{offset: 12, size: 8}
	b := linuxSPABuffer{dataCount: 1, data: &linuxSPAData{data: &raw[0], maxSize: 8, chunk: &chunk}}
	samples, ok := linuxPWSamples(&b)
	clear(raw)
	if !ok || len(samples) != 2 || samples[0] != 1 || samples[1] != -2 {
		t.Fatal(samples)
	}
	for _, flags := range []int32{1, 2} {
		chunk.flags = flags
		if _, ok := linuxPWSamples(&b); ok {
			t.Fatalf("accepted flags %d", flags)
		}
	}
}
