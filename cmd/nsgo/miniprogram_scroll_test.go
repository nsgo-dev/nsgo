package main

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

func TestMiniProgramScrollBehaviorTemplatesAndVelocity(t *testing.T) {
	// 1. WeChat WXML binds fast-deceleration, hold-keyboard and inset helpers.
	wxml, err := miniprogramRuntime.ReadFile("miniprogram/wechat/components/nsgo-node/index.wxml")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`fast-deceleration="{{node.sc ? !!node.sc.fast : false}}"`,
		`style="{{m.scrollContent(node)}}"`,
		`style="{{m.scrollInner(node)}}"`,
		`hold-keyboard="{{!!node.fd.hk}}"`,
	} {
		if !strings.Contains(string(wxml), want) {
			t.Errorf("wechat index.wxml missing %s", want)
		}
	}

	// 2. Alipay AXML uses scrollContent and scrollInner helpers.
	axml, err := miniprogramRuntime.ReadFile("miniprogram/alipay/components/nsgo-node/index.axml")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`style="{{m.scrollContent(node)}}"`,
		`style="{{m.scrollInner(node)}}"`,
	} {
		if !strings.Contains(string(axml), want) {
			t.Errorf("alipay index.axml missing %s", want)
		}
	}

	// 3. WeChat WXS scrollContent/scrollInner math with and without ContentInset.
	wxs, err := miniprogramRuntime.ReadFile("miniprogram/wechat/components/nsgo-node/index.wxs")
	if err != nil {
		t.Fatal(err)
	}
	vm := jsvm.New()
	if _, err := vm.RunString("var module = { exports: {} };\n" + string(wxs)); err != nil {
		t.Fatal(err)
	}
	out, err := vm.RunString(`
		var m = module.exports;
		var plain = { f: [0, 0, 300, 400], cs: [300, 1000] };
		var inset = { f: [0, 0, 300, 400], cs: [300, 1000], sc: { in: [20, 10, 30, 5] } };
		[m.scrollContent(plain), m.scrollInner(plain), m.scrollContent(inset), m.scrollInner(inset)].join('|');
	`)
	if err != nil {
		t.Fatal(err)
	}
	wantWXS := "width:300px;height:1000px;|position:relative;width:300px;height:1000px;|width:315px;height:1050px;|position:relative;left:5px;top:20px;width:300px;height:1000px;"
	if out.String() != wantWXS {
		t.Fatalf("wechat WXS = %q, want %q", out.String(), wantWXS)
	}

	// 4. WeChat nsgo-node onDragEnd forwards negated velocity only when sc.snap is set.
	wechatJS, err := miniprogramRuntime.ReadFile("miniprogram/wechat/components/nsgo-node/index.js")
	if err != nil {
		t.Fatal(err)
	}
	vm2 := jsvm.New()
	_, err = vm2.RunString(`
		var spec = null;
		function Component(s) { spec = s; }
		function require() { return { globalOf: function() { return null; } }; }
		function setTimeout() { return 1; }
		function clearTimeout() {}
	` + string(wechatJS) + `
		function run(node, ev) {
			var sent = [];
			var comp = Object.create(spec.methods);
			comp.data = { node: node };
			comp.triggerEvent = function(name, detail) { sent.push(detail); };
			comp.onDragEnd(ev);
			return JSON.stringify(sent);
		}
		var a = run({ id: 5, sc: { h: false } }, { detail: { velocity: { x: 0, y: -1.5 } } });
		var b = run({ id: 5, sc: { h: false, snap: true } }, { detail: { velocity: { x: 0, y: -1.5 } } });
		var c = run({ id: 6, sc: { h: true, snap: true } }, { detail: { velocity: 2.0 } });
		var result = a + '|' + b + '|' + c;
	`)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := vm2.Get("result").String(), `[["dragend",5]]|[["dragend",5,0,1.5]]|[["dragend",6,-2,0]]`; got != want {
		t.Fatalf("wechat onDragEnd = %s, want %s", got, want)
	}

	// 5. Alipay nsgo-node onScrollTouchEnd computes release velocity when sc.snap is set.
	alipayJS, err := miniprogramRuntime.ReadFile("miniprogram/alipay/components/nsgo-node/index.js")
	if err != nil {
		t.Fatal(err)
	}
	vm3 := jsvm.New()
	_, err = vm3.RunString(`
		var spec = null;
		function Component(s) { spec = s; }
		function require() { return {}; }
		function setTimeout() { return 1; }
		function clearTimeout() {}
	` + string(alipayJS) + `
		var sent = [];
		var comp = Object.create(spec.methods);
		comp.props = { node: { id: 9, sc: { h: false, off: false, snap: true } }, onNsgo: function(d) { sent.push(d); } };
		comp.onScrollTouchStart({ type: 'touchstart', timeStamp: 100, touches: [{ identifier: 1, pageX: 50, pageY: 300 }], changedTouches: [{ identifier: 1, pageX: 50, pageY: 300 }] });
		comp.onScrollTouchMove({ type: 'touchmove', timeStamp: 150, touches: [{ identifier: 1, pageX: 50, pageY: 200 }], changedTouches: [{ identifier: 1, pageX: 50, pageY: 200 }] });
		comp.onScrollTouchEnd({ type: 'touchend', timeStamp: 150, touches: [], changedTouches: [{ identifier: 1, pageX: 50, pageY: 200 }] });
		var alipayResult = JSON.stringify(sent);
	`)
	if err != nil {
		t.Fatal(err)
	}
	// Swipe up 100px in 50ms -> velocity +2 px/ms along offset.
	if got, want := vm3.Get("alipayResult").String(), `[["dragstart",9],["dragend",9,0,2]]`; got != want {
		t.Fatalf("alipay snapping dragend = %s, want %s", got, want)
	}
}
