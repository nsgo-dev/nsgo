//go:build !nsgo_release || nsgodev || nsgoautomation || nsgotest || nsgodevtools

package devtools

import (
	"sync"

	"github.com/nsgo-dev/nsgo/core"
)

type lazySVG struct {
	once sync.Once
	svg  *core.SVG
	src  string
}

func (l *lazySVG) get() *core.SVG {
	l.once.Do(func() {
		l.svg = core.MustParseSVG([]byte(l.src))
	})
	return l.svg
}

func strokeSVG(body string) lazySVG {
	return lazySVG{
		src: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`,
	}
}

var (
	icoTerminal   = strokeSVG(`<polyline points="4 17 10 11 4 5"/><line x1="12" y1="19" x2="20" y2="19"/>`)
	icoPick       = strokeSVG(`<path d="M12 2v4"/><path d="M12 18v4"/><path d="M2 12h4"/><path d="M18 12h4"/><circle cx="12" cy="12" r="5"/>`)
	icoHighlight  = strokeSVG(`<path d="M13 2 3 14h9l-1 8 10-12h-9l1-8z"/>`)
	icoLayout     = strokeSVG(`<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18"/><path d="M9 21V9"/>`)
	icoSearch     = strokeSVG(`<circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/>`)
	icoCommand    = strokeSVG(`<path d="M15 6v12a3 3 0 1 0 3-3H6a3 3 0 1 0 3 3V6a3 3 0 1 0-3 3h12a3 3 0 1 0-3-3"/>`)
	icoDockBottom = strokeSVG(`<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 15h18"/>`)
	icoDockRight  = strokeSVG(`<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M15 3v18"/>`)
	icoClose      = strokeSVG(`<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`)
	icoRefresh    = strokeSVG(`<path d="M21 12a9 9 0 1 1-2.64-6.36"/><path d="M21 3v6h-6"/>`)
	icoTrash      = strokeSVG(`<path d="M3 6h18"/><path d="M8 6V4h8v2"/><path d="M19 6l-1 14H6L5 6"/>`)
	icoLayers     = strokeSVG(`<path d="m12 3 9 4.5-9 4.5-9-4.5L12 3z"/><path d="m3 12 9 4.5 9-4.5"/><path d="m3 16.5 9 4.5 9-4.5"/>`)
	icoSliders    = strokeSVG(`<line x1="4" y1="7" x2="20" y2="7"/><circle cx="9" cy="7" r="2.2" fill="currentColor"/><line x1="4" y1="17" x2="20" y2="17"/><circle cx="15" cy="17" r="2.2" fill="currentColor"/>`)
	icoActivity   = strokeSVG(`<path d="M22 12h-4l-3 8-6-16-3 8H2"/>`)
	icoBranch     = strokeSVG(`<circle cx="6" cy="6" r="2.5"/><circle cx="18" cy="8" r="2.5"/><circle cx="6" cy="18" r="2.5"/><path d="M6 8.5v7"/><path d="M18 10.5c0 4-3 5.5-9.5 5.5"/>`)
	icoPuzzle     = strokeSVG(`<rect x="4" y="4" width="16" height="16" rx="3"/><path d="M9 12h6"/><path d="M12 9v6"/>`)
	icoPause      = strokeSVG(`<rect x="6" y="4" width="4" height="16" rx="1"/><rect x="14" y="4" width="4" height="16" rx="1"/>`)
	icoPlay       = strokeSVG(`<polygon points="6 4 20 12 6 20 6 4"/>`)
)

func dockIconSVG(id string) *core.SVG {
	switch id {
	case dockElements:
		return icoLayers.get()
	case dockState:
		return icoSliders.get()
	case dockProfiler:
		return icoActivity.get()
	case dockCausal:
		return icoBranch.get()
	case dockLogs:
		return icoTerminal.get()
	default:
		return icoPuzzle.get()
	}
}

func smallIcon(svg *core.SVG, size core.Points, col func() core.Color) core.Node {
	return core.Icon{
		SVG: svg,
		StyleFunc: func() core.Style {
			return core.Style{
				Width:      core.Pt(size),
				Height:     core.Pt(size),
				Color:      col(),
				FlexShrink: core.NoShrink,
			}
		},
	}
}
