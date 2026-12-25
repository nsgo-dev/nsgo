//go:build darwin

package apple

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Effects owns a surface's effects, including captures made before a
// transition is installed. Its zero value is ready to use.
type Effects[V comparable] struct {
	entries        map[V]*Effect
	active         map[V]bool
	sharedBackdrop Picture
}

// EffectHost supplies the native views and animation graph of one surface.
type EffectHost[V comparable] struct {
	Root      V
	Scale     float64
	Actions   objc.ID
	Animator  *driver.Animator
	ID        func(V) driver.NodeID
	Native    func(V) objc.ID
	Container func(V) objc.ID
	Current   func(V) bool
	Ready     func(V)
}

// Get returns the effect of v, including an uninstalled transition capture.
func (effects *Effects[V]) Get(v V) *Effect { return effects.entries[v] }

func (effects *Effects[V]) ensure(v V, host EffectHost[V]) *Effect {
	if fx := effects.Get(v); fx != nil {
		return fx
	}
	if effects.entries == nil {
		effects.entries = make(map[V]*Effect)
	}
	ready := host.Ready
	fx := NewEffect(func() { ready(v) })
	effects.entries[v] = fx
	return fx
}

// Set installs a shader and its animated lanes, or releases a removed effect.
func (effects *Effects[V]) Set(v V, sh *driver.Shader, host EffectHost[V]) {
	if sh == nil || sh.Program == nil {
		effects.End(v)
		return
	}
	if effects.ensure(v, host).Set(sh, host.Scale, host.Actions) {
		host.Animator.BindShader(host.ID(v), sh.Nodes)
		if effects.active == nil {
			effects.active = make(map[V]bool)
		}
		effects.active[v] = true
		host.Ready(v)
	}
}

func (effects *Effects[V]) target(v V, host EffectHost[V]) EffectTarget {
	target := EffectTarget{
		Scale: host.Scale,
		Lanes: func(lanes []float64) { host.Animator.ShaderLanes(host.ID(v), lanes) },
	}
	var zero V
	if host.Root != zero {
		target.Root = host.Native(host.Root)
	}
	view := v
	if effects.Get(v).Covers() {
		view = host.Root
	}
	if view != zero {
		target.View = host.Native(view)
		target.Holder = func() objc.ID { return host.Container(view) }
	}
	return target
}

// CaptureStart preserves the pixels before a transition's batch applies.
func (effects *Effects[V]) CaptureStart(v V, host EffectHost[V]) {
	fx := effects.ensure(v, host)
	fx.CaptureStart(effects.target(v, host))
}

// Draw refreshes installed effects and forgets views replaced in the surface.
// Nearby backdrop readers whose areas align on whole pixels and leave no
// conflicting layers over one another share a single backdrop picture.
func (effects *Effects[V]) Draw(host EffectHost[V]) {
	type reader struct {
		fx        *Effect
		area      driver.BackdropArea
		hostLayer objc.ID
	}
	var readers []reader
	var rootLayer objc.ID
	var targets map[V]EffectTarget
	for v := range effects.active {
		if !host.Current(v) {
			effects.End(v)
			continue
		}
		target := effects.target(v, host)
		if targets == nil {
			targets = make(map[V]EffectTarget, len(effects.active))
		}
		targets[v] = target
		fx := effects.Get(v)
		if area, rl, hl, ok := fx.backdropArea(target); ok && rl != 0 {
			if rootLayer == 0 || rootLayer == rl {
				rootLayer = rl
				readers = append(readers, reader{fx: fx, area: area, hostLayer: hl})
			}
		}
	}
	if len(readers) >= 2 && rootLayer != 0 && host.Scale > 0 {
		areas := make([]driver.BackdropArea, len(readers))
		for i, r := range readers {
			areas[i] = r.area
		}
		var shareGroup func(group []reader)
		shareGroup = func(group []reader) {
			kept, hide := keepShareableLayers(group, rootLayer, func(r reader) (driver.BackdropRect, objc.ID) {
				return r.area.Rect, r.hostLayer
			})
			if len(kept) < 2 {
				return
			}
			keptAreas := make([]driver.BackdropArea, len(kept))
			for i, r := range kept {
				keptAreas[i] = r.area
			}
			cut, ok := driver.CutBackdrops(keptAreas, host.Scale, maxPictureSide)
			if !ok {
				return
			}
			if !driver.FitsBackdropSlack(keptAreas, cut.PW, cut.PH) {
				for _, sub := range driver.ClusterBackdrops(keptAreas, host.Scale, maxPictureSide) {
					subGroup := make([]reader, len(sub))
					for i, idx := range sub {
						subGroup[i] = kept[idx]
					}
					shareGroup(subGroup)
				}
				return
			}
			if !effects.sharedBackdrop.TakeBitmapMany(rootLayer, cut.Union.X, cut.Union.Y, cut.Union.W, cut.Union.H, host.Scale, hide) {
				return
			}
			for i, r := range kept {
				off := cut.Offsets[i]
				if r.fx.pics[1].UploadSubRect(&effects.sharedBackdrop, off[0], off[1], r.area.PW, r.area.PH) {
					r.fx.backdropReady = true
				}
			}
		}
		for _, cluster := range driver.ClusterBackdrops(areas, host.Scale, maxPictureSide) {
			group := make([]reader, len(cluster))
			for i, idx := range cluster {
				group[i] = readers[idx]
			}
			shareGroup(group)
		}
	}
	for v, target := range targets {
		if fx := effects.Get(v); fx != nil {
			fx.Draw(target)
		}
	}
}

// Invalidate marks installed effects for capture on the next draw.
func (effects *Effects[V]) Invalidate() {
	for v := range effects.active {
		effects.Get(v).Invalidate()
	}
}

// Trim lets go of the installed effects' pictures until their next draw
// (Effect.Trim).
func (effects *Effects[V]) Trim() {
	effects.sharedBackdrop.Release()
	for v := range effects.active {
		effects.Get(v).Trim()
	}
}

// End releases an effect and any capture it retained before installation.
func (effects *Effects[V]) End(v V) {
	if fx := effects.Get(v); fx != nil {
		delete(effects.entries, v)
		delete(effects.active, v)
		fx.Close()
		if len(effects.active) == 0 {
			effects.sharedBackdrop.Release()
		}
	}
}
