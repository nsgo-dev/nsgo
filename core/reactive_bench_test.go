package core

import "testing"

func BenchmarkSignalSteadyRerun(b *testing.B) {
	root := NewRoot(RootOptions{})
	defer root.Dispose()

	a := NewSignal(root, 0)
	bSig := NewSignal(root, 1)
	cSig := NewSignal(root, 2)
	var sink int
	root.renderEffect(func() {
		sink = a.Get() + bSig.Get() + cSig.Get() + a.Get()
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		a.Set(i + 1)
	}
	_ = sink
}

func BenchmarkSignalHighFanout(b *testing.B) {
	root := NewRoot(RootOptions{})
	defer root.Dispose()

	shared := NewSignal(root, 1)
	tick := NewSignal(root, 0)

	var sink int
	for range 1000 {
		root.renderEffect(func() {
			sink += shared.Get()
		})
	}
	root.renderEffect(func() {
		sink = shared.Get() + tick.Get()
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		tick.Set(i + 1)
	}
	_ = sink
}

func BenchmarkMemoDiamond(b *testing.B) {
	root := NewRoot(RootOptions{})
	defer root.Dispose()

	src := NewSignal(root, 0)
	left := NewMemo(root, func() int { return src.Get() + 1 })
	right := NewMemo(root, func() int { return src.Get() * 2 })
	join := NewMemo(root, func() int { return left.Get() + right.Get() })

	var sink int
	root.Effect(func() {
		sink = join.Get()
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		src.Set(i + 1)
	}
	_ = sink
}

func BenchmarkLazyMemoUnused(b *testing.B) {
	root := NewRoot(RootOptions{})
	defer root.Dispose()

	src := NewSignal(root, 0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		sc := root.Child()
		_ = NewMemo(sc, func() int { return src.Get() * 2 })
		src.Set(i + 1)
		sc.Dispose()
	}
}

func BenchmarkStaticRenderEffectMount(b *testing.B) {
	root := NewRoot(RootOptions{})
	defer root.Dispose()

	var sink int
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		sc := root.Child()
		for range 16 {
			sc.renderEffect(func() { sink++ })
		}
		sc.Dispose()
	}
	_ = sink
}

func BenchmarkSignalMultiDepRerun(b *testing.B) {
	root := NewRoot(RootOptions{})
	defer root.Dispose()

	var sigs [16]*Signal[int]
	for i := range sigs {
		sigs[i] = NewSignal(root, i)
	}
	var sink int
	root.renderEffect(func() {
		sum := 0
		for i := range sigs {
			sum += sigs[i].Get()
		}
		sum += sigs[0].Get() + sigs[15].Get()
		sink = sum
	})

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		sigs[0].Set(i + 1)
	}
	_ = sink
}

func BenchmarkSignalFanoutHeadTick(b *testing.B) {
	root := NewRoot(RootOptions{})
	defer root.Dispose()

	shared := NewSignal(root, 1)
	tick := NewSignal(root, 0)

	var sink int
	root.renderEffect(func() {
		sink = shared.Get() + tick.Get()
	})
	for range 1000 {
		root.renderEffect(func() {
			sink += shared.Get()
		})
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		tick.Set(i + 1)
	}
	_ = sink
}

func BenchmarkSleepingMemosWrite(b *testing.B) {
	root := NewRoot(RootOptions{})
	defer root.Dispose()

	src := NewSignal(root, 0)
	memos := make([]*Memo[int], 256)
	for i := range memos {
		offset := i
		memos[i] = NewMemo(root, func() int { return src.Get() + offset })
	}
	readers := root.Child()
	var sink int
	for _, m := range memos {
		memo := m
		readers.renderEffect(func() {
			sink += memo.Get()
		})
	}
	readers.Dispose()
	src.Set(1)

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		src.Set(i + 2)
	}
	_ = sink
}
