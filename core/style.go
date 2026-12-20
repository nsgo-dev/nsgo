package core

import (
	"encoding/binary"
	"math"
	"slices"
	"strings"
	"sync/atomic"
	"unicode"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Style is a node's layout, look and text. Every field's zero value means
// unset, so styles compose with Merge and text fields inherit from the
// parent as in CSS. A style with nothing set draws nothing: NSGo has no
// look of its own.
type Style struct {
	// Layout: a column flexbox whose ordinary items keep their size while
	// growing items and scroll views (and their auto-sized wrappers) shrink
	// to fit, stretching on the cross axis, with border-box sizes and no
	// automatic minimum sizes. Grid and block layout are CSS's.
	Display        Display
	Position       Position
	Direction      FlexDirection
	Wrap           FlexWrap
	JustifyContent Justify
	AlignItems     Align
	AlignSelf      Align
	AlignContent   Align
	// JustifyItems and JustifySelf align grid items (and block children)
	// along the row.
	JustifyItems Align
	JustifySelf  Align
	FlexGrow     float32
	FlexShrink   FlexShrink
	FlexBasis    Length

	Width, Height       Length
	MinWidth, MinHeight Length
	MaxWidth, MaxHeight Length
	// AspectRatio is width divided by height; 0 is unset.
	AspectRatio float32
	// BoxSizing says whether sizes include padding and borders, which they
	// do unless it is ContentBox.
	BoxSizing BoxSizing

	// Top, Right, Bottom and Left place an absolutely positioned node in
	// its parent, or offset a relative one. Right to left, left and right
	// swap, as in React Native, so they are its start and end, as are the
	// left and right of margins, paddings, borders and corners.
	Top, Right, Bottom, Left Length
	// RowByDefault lays a flex container out in a row unless a Direction
	// says otherwise, as CSS's display: flex, wherever it was written.
	RowByDefault bool
	// PhysicalEdges marks the sides of Margin, Padding and the insets that
	// stay on their sides right to left, as CSS's left and right.
	PhysicalEdges PhysicalEdges
	// LayoutDirection lays the node and what it holds out left to right
	// or right to left, over the app's direction; the zero value inherits
	// the parent's.
	LayoutDirection LayoutDirection
	// ZIndex stacks the node above its siblings with lower ones, keeping
	// the order of equals; it changes neither layout nor what sees the
	// node first in the tree.
	ZIndex int

	Margin Edges
	// AutoMargin makes the margins on those sides auto: they take the free
	// space, centering a node between two of them.
	AutoMargin Sides
	Padding    Edges
	// MarginPercent and PaddingPercent mark the sides whose Margin and
	// Padding are percentages of the containing block's width, as CSS's.
	MarginPercent, PaddingPercent Sides
	// PaddingEnv and MarginEnv add the safe area's insets or the software
	// keyboard's height to the padding and margin on their edges.
	PaddingEnv, MarginEnv EnvEdges
	// Gap separates children; RowGap and ColumnGap override it per axis.
	Gap, RowGap, ColumnGap Points

	// GridTemplateColumns and GridTemplateRows are a grid's tracks in CSS
	// syntax, such as "repeat(3, 1fr)" or "[full-start] 100px minmax(0, 1fr)";
	// GridAutoColumns and GridAutoRows size the tracks it adds.
	GridTemplateColumns, GridTemplateRows GridTracks
	GridAutoColumns, GridAutoRows         GridTracks
	GridAutoFlow                          GridFlow
	// GridRow and GridColumn place the node in its parent grid.
	GridRow, GridColumn GridLines

	// Look.
	Background Color
	// BackgroundInsetTop and BackgroundInsetBottom inset a Span's background from the top and bottom of each line's box. They take points or a percentage of the box's height. A zero or negative inset leaves that edge in place.
	BackgroundInsetTop, BackgroundInsetBottom Length
	// Gradients are drawn over Background, the first on top. A state
	// style that sets Background and no Gradients replaces them, so press
	// feedback shows.
	Gradients    []Gradient
	CornerRadius Points
	// CornerRadii, when set, gives each corner its own radius instead of
	// CornerRadius.
	CornerRadii Corners
	// BorderCurve Continuous eases the corners into their edges, as iOS's
	// continuous corners and Figma's corner smoothing do; pills stay pills.
	BorderCurve BorderCurve
	// BorderWidth is the width of the border on every side. Borders, when
	// set, gives each side's width to layout instead.
	BorderWidth Points
	Borders     Edges
	// BorderColor is the border's color, the text color while 0, as CSS's
	// currentColor: Transparent draws none.
	BorderColor Color
	// BorderColors, when set, colors each side; a side left 0 takes
	// BorderColor.
	BorderColors EdgeColors
	// PhysicalBorders marks the sides of Borders, BorderColors and
	// CornerRadii that stay where their names say right to left, as CSS's
	// border-left does, where the others are starts and ends.
	PhysicalBorders PhysicalBorders
	// BorderStyle dashes or dots the border; BorderNone and BorderHidden
	// take it away, in layout too.
	BorderStyle BorderStyle
	// OutlineWidth draws a line around the border box, OutlineOffset away
	// (inside when negative), following its corners, outside layout.
	OutlineWidth  Points
	OutlineOffset Points
	OutlineColor  Color
	OutlineStyle  BorderStyle
	Opacity       Opacity
	// Visibility Hidden hides the node and what it holds from sight, the
	// pointer and screen readers, keeping its place in layout.
	Visibility Visibility
	// Overflow Hidden clips children inside the node's border, to its padding box with each corner's radius less the widths of the sides it joins, as CSS does, and keeps their overflow out of an enclosing scroll view's content. The node's own outer shadows and outline stay outside the clip, as in CSS, on Android, Windows, Linux, the web and Apple, there including corners of different radii and zoomed scroll content. HarmonyOS clips at the node's bounds, under its border.
	// OverflowX and OverflowY override it per axis.
	Overflow             Overflow
	OverflowX, OverflowY Overflow
	// ShadowColor, ShadowOffset and ShadowRadius are React Native's
	// shadow: ShadowRadius is the blur's standard deviation.
	ShadowColor  Color
	ShadowOffset Point
	ShadowRadius Points
	// Shadows are CSS's box shadows, the first on top; Ring makes
	// Tailwind's rings.
	Shadows []BoxShadow
	// Filters change what the node and its children draw, in order.
	Filters []Filter
	// BackdropFilters change what is behind the node, seen through its background, as CSS's backdrop-filter does: Blur frosts it by its radius, and brightness, contrast, grayscale, hue rotation, invert, opacity, saturate and sepia change its colors; a drop shadow draws nothing. A blur without color filters on iOS draws the system material BackdropMaterial (or a view's IOS.BackdropMaterial) names; a blur with a material other than BackdropUltraThin draws that material on iOS and AppKit's closest one on macOS, leaving color filters out, and in a transparent window, panel or anchored overlay panel on macOS it blends behind the window within the view's corners. Android draws the blur and color filters from Android 12 and only the background before it. GlassEffect replaces the filters with glass on iOS and macOS 26 and Android 13 or later. Set a blur as a fallback. GlassInteractive enables press feedback on macOS 27, iOS 26 and Android 13 or later.
	BackdropFilters  []Filter
	BackdropMaterial BackdropMaterial
	GlassEffect      GlassEffect
	GlassInteractive bool
	// Mask draws the node, backdrop included, as much as the gradient's
	// alpha says.
	Mask *Gradient
	// ClipPath cuts the node, what it holds, its shadows and outline and
	// where the pointer reaches it to a rounded rectangle inside its
	// border box, as CSS's clip-path: inset() does.
	ClipPath *ClipInset
	// BlendMode mixes the node's pixels with what is drawn behind it.
	BlendMode BlendMode
	// TintColor recolors an image's opaque pixels.
	TintColor Color
	// Cursor is the pointer's look over the view; Auto inherits the
	// nearest ancestor's, and a pressable view's is a pointer on the web.
	Cursor Cursor
	// CursorImage sets an image-based custom cursor over the view on
	// desktops and the web (Env.SupportsCustomCursor). When set, it takes
	// precedence over Cursor on the same view; if its images are empty or
	// cannot be loaded, Fallback (or Cursor, else the platform default) is
	// shown. Ignored on touch platforms.
	CursorImage *CustomCursor
	// ObjectPosition places an image in its view once ResizeMode has
	// sized it; centered when unset.
	ObjectPosition ObjectPosition
	// VerticalAlign places an attachment in its line or moves a text span to a subscript or superscript baseline.
	VerticalAlign VerticalAlign
	// BaselineShift raises a span by a length in points or a percentage of its line height. Negative values lower it. An explicit length takes precedence over VerticalAlignSub and VerticalAlignSuper.
	BaselineShift Length
	// Transform is CSS's translate, rotate and scale, each set on its own
	// by Merge, and the fixed functions of its transform property.
	Transform Transform
	// Transforms is CSS's transform as a list, its functions in the order
	// they are given, after Transform; it replaces Transform's functions
	// as it merges (ParseTransform reads the CSS).
	Transforms []TransformStep
	// TransformOrigin is where Transform acts: its zero value is the
	// center, and its percentages are of the node's size.
	TransformOrigin ObjectPosition
	// TransformOriginZ moves the origin toward the viewer, CSS's third
	// transform-origin value.
	TransformOriginZ Points
	// Perspective is the depth children's rotations out of their plane
	// are seen from, at this node's center, as CSS's perspective.
	Perspective Points
	// BackfaceHidden hides the node while its rotations turn its back to
	// the viewer.
	BackfaceHidden bool
	// Transition animates changes of the look on the platform.
	Transition Transition
	// Animation runs keyframes over the node on the platform, on top of
	// its transform and opacity; Spin, Ping, Pulse and Bounce make
	// Tailwind's.
	Animation KeyframeAnimation
	// Animated binds properties to animated values the platform moves
	// every frame, over the ones above.
	Animated *AnimatedStyle

	// Color is the text color, inherited by descendants that set none. Without an explicit color above, it follows the subtree's Palette.Text, including changes of theme, appearance and host tokens.
	Color Color
	// FontFamily names a font family or a CSS list of them, each used for
	// the characters those before it lack; empty is the system font, and
	// FontMonospace the system's fixed-pitch font.
	FontFamily string
	// Language is the text's BCP 47 tag ("ja", "zh-Hant"), which picks the glyph forms of characters languages share, such as Han, and the fallback fonts and line breaking where the platform takes it. Empty inherits it, and the root's is the language the app shows (Env.Language), else its locale.
	Language   string
	FontSize   Points
	FontWeight FontWeight
	FontStyle  FontStyle
	// FontVariant turns on small capitals and the forms and widths of
	// figures; FontVariantNormal undoes an inherited one. A node's
	// variant replaces its parent's.
	FontVariant FontVariant
	// FontAxes sets variable font axis coordinates by four-character OpenType
	// tag (for example "wdth", "opsz", "slnt" or a custom axis). Inherited;
	// a non-nil empty map clears inherited axes.
	FontAxes map[string]float32
	// FontFeatures sets OpenType feature tags to integer values (1 to enable,
	// 0 to disable, or an alternate index). Inherited; a non-nil empty map
	// clears inherited features. Explicit entries override FontVariant for
	// the same tag.
	FontFeatures map[string]int
	// LineHeight is the height of each line. LineHeightMultiple is one in
	// multiples of the font size, which descendants inherit as a multiple
	// of theirs; LineHeightEm is one too, resolved where it is set and
	// inherited as a length. Whichever the nearest node sets wins.
	LineHeight         Points
	LineHeightMultiple float32
	LineHeightEm       float32
	// LetterSpacing is the room added after each character;
	// LetterSpacingEm is one in multiples of the font size, resolved
	// where it is set, as LineHeightEm. The one set last wins.
	LetterSpacing   Points
	LetterSpacingEm float32
	TextAlign       TextAlign
	// TextIndent starts the first line of every paragraph, the text's
	// first line and each line after a newline, this far in from its
	// leading edge, as CSS's text-indent does; 0 or less is none.
	TextIndent     Points
	TextDecoration TextDecoration
	// TextDecorationStyle draws the decoration's lines solid, double,
	// dotted, dashed or wavy; TextDecorationColor colors them, the text's
	// color when 0.
	TextDecorationStyle TextDecorationStyle
	TextDecorationColor Color
	// TextDecorationThickness sets the stroke width. TextUnderlineOffset positions its top below the baseline. Percentages use the font size. By default native underlines clear descenders.
	TextDecorationThickness Length
	TextUnderlineOffset     Length
	// TextTransform changes the case of the characters, as written in the
	// text it is set on.
	TextTransform TextTransform
	// FontSmoothing is how glyph edges are drawn, which text inherits:
	// FontSmoothingAntialiased draws lighter grayscale-antialiased glyphs
	// on macOS and the web, as CSS's -webkit-font-smoothing: antialiased,
	// and FontSmoothingAuto resets an inherited one to the platform's.
	FontSmoothing FontSmoothing
	// TextShadowColor, TextShadowOffset and TextShadowRadius draw a shadow
	// behind a text's glyphs, the text's own style's for its whole block.
	// An offset or radius without a color is black at a third of opacity.
	TextShadowColor  Color
	TextShadowOffset Point
	TextShadowRadius Points
	// TextAlignVertical moves text shorter than its box down within it.
	TextAlignVertical TextAlignVertical
	// SelectionColor is the highlight of selected text, and an input's
	// caret without a CaretColor; 0 is the platform's, but for an input,
	// which takes its theme's Selection and Accent. A translucent color
	// highlights as written and an opaque one as a tint at the platform's
	// highlight opacity; touch handles take it opaque, but for a
	// transparent one, which hides the selection.
	SelectionColor Color
	// CaretColor is an input's caret, as CSS's caret-color, but for the
	// inputs inside the view: it is not inherited. iOS tints the selection
	// with it too.
	CaretColor Color
	// PlaceholderColor colors an input's placeholder; 0 is the platform's.
	PlaceholderColor Color
	// Fill, Stroke, StrokeWidth and StrokeDash are SVG's paint properties,
	// inherited as CSS inherits them. Views draw nothing with them; a
	// canvas's drawing paints with them where it takes its view's paint
	// (Drawing.FillFromView and the like), so a component's shapes follow
	// the app's styles. A StrokeWidth of 0 is unset; a StrokeDash that is
	// empty but not nil is solid.
	Fill, Stroke Paint
	StrokeWidth  Points
	StrokeDash   []Points
	// WhiteSpace NoWrap keeps text on one line per paragraph, overflowing
	// its box.
	WhiteSpace WhiteSpace
	// UserSelect lets the user select the texts inside, unless a text's
	// own Selectable says otherwise.
	UserSelect UserSelect
	// NumberOfLines limits a text's lines over its MaxLines, and
	// TextOverflow says where it is cut over its EllipsizeMode;
	// NoLineLimit lifts a limit, as line-clamp-none does.
	NumberOfLines int
	TextOverflow  EllipsizeMode
	// PointerEvents says which of the view and its children take the
	// pointer, over the element's own. PointerEventsNone is inherited, as
	// CSS's none: a view inside it takes the pointer again with
	// PointerEventsOn, or either of the box values, which are the view's
	// alone.
	PointerEvents PointerEvents
	// ObjectFit fits an image or a video to its view, over its own
	// ResizeMode.
	ObjectFit ResizeMode
	// WritingDirection is the base direction of text, which orders runs of
	// mixed directions and says where TextAlignStart is; the zero value is
	// the layout direction.
	WritingDirection WritingDirection

	// Group makes the node a group, named so, whose states the GroupStyle
	// of nodes inside it follows.
	Group string
	// GroupStyle merges styles over the rest while the nearest group
	// around the node is in their states, under the node's own states.
	GroupStyle *GroupStyle

	// State styles merge over the rest while the node is in the state, in NSH's order of precedence, lowest first: checked, indeterminate and selected, which the app sets; FocusWithin, while the focus is on the node or inside it; hovered, focused (text fields) and pressed, which the platform reports (pressed only for a node with a press handler or a responder holding the touch: Active alone never makes a node pressable or a Tab stop); the aria-* states of its accessibility state, busy, checked, expanded, invalid, pressed (a toggle that is on, not a press) and selected; the data-* attributes a control's parts show; then disabled over all. While the node is disabled only Disabled applies of its own, as NSH's state styles; its classes' variants (checked:, hover:, ...) apply.
	Hover, Focus, Active, Selected, Checked, Indeterminate, Disabled    *Style
	FocusWithin, AriaBusy, AriaChecked, Expanded, Pressed, AriaSelected *Style
	FocusVisible, AriaInvalid                                           *Style
	// Data are styles of data-* attributes, sorted by name.
	Data []DataStyle
	// DeferredColors holds color fields that depend on the view's text color
	// (CSS currentColor and color-mix() of it), carried separately from
	// literal 32-bit RGBA Color fields. A non-zero entry overrides the
	// matching Color field when the style resolves.
	DeferredColors *DeferredColors
}

// DeferredColors holds deferred color expressions for Style's color fields,
// resolved against the view's inherited text color (CSS currentColor). Each
// non-zero field overrides the matching literal Color field on Style.
type DeferredColors struct {
	Background          DeferredColor
	BorderColor         DeferredColor
	BorderColors        DeferredEdgeColors
	OutlineColor        DeferredColor
	ShadowColor         DeferredColor
	TintColor           DeferredColor
	Color               DeferredColor
	TextDecorationColor DeferredColor
	TextShadowColor     DeferredColor
	SelectionColor      DeferredColor
	CaretColor          DeferredColor
	PlaceholderColor    DeferredColor
}

// DeferredEdgeColors holds deferred border colors per side, matching
// Style.BorderColors.
type DeferredEdgeColors struct {
	Top, Right, Bottom, Left DeferredColor
}

func (e DeferredEdgeColors) isZero() bool {
	return !e.Top.IsSet() && !e.Right.IsSet() && !e.Bottom.IsSet() && !e.Left.IsSet()
}

func (d *DeferredColors) isZero() bool {
	return d == nil ||
		!d.Background.IsSet() && !d.BorderColor.IsSet() && d.BorderColors.isZero() &&
			!d.OutlineColor.IsSet() && !d.ShadowColor.IsSet() && !d.TintColor.IsSet() &&
			!d.Color.IsSet() && !d.TextDecorationColor.IsSet() && !d.TextShadowColor.IsSet() &&
			!d.SelectionColor.IsSet() && !d.CaretColor.IsSet() && !d.PlaceholderColor.IsSet()
}

func (d *DeferredColors) usesPalette() bool {
	return d != nil && (d.Background.UsesPalette() || d.BorderColor.UsesPalette() ||
		d.BorderColors.Top.UsesPalette() || d.BorderColors.Right.UsesPalette() ||
		d.BorderColors.Bottom.UsesPalette() || d.BorderColors.Left.UsesPalette() ||
		d.OutlineColor.UsesPalette() || d.ShadowColor.UsesPalette() || d.TintColor.UsesPalette() ||
		d.Color.UsesPalette() || d.TextDecorationColor.UsesPalette() || d.TextShadowColor.UsesPalette() ||
		d.SelectionColor.UsesPalette() || d.CaretColor.UsesPalette() || d.PlaceholderColor.UsesPalette())
}

type borderSide uint8

const (
	borderSideTop borderSide = iota
	borderSideRight
	borderSideBottom
	borderSideLeft
)

const cachedDeferredIDs = 64

var (
	cachedDeferredBg     [cachedDeferredIDs]atomic.Pointer[DeferredColors]
	cachedDeferredColor  [cachedDeferredIDs]atomic.Pointer[DeferredColors]
	cachedDeferredBorder [cachedDeferredIDs]atomic.Pointer[DeferredColors]
	cachedDeferredSide   [4][cachedDeferredIDs]atomic.Pointer[DeferredColors]
)

func singleDeferred(table *[cachedDeferredIDs]atomic.Pointer[DeferredColors], d DeferredColor, build func(DeferredColor) DeferredColors) *DeferredColors {
	id := driver.DeferredColorID(d)
	if id > 0 && id < cachedDeferredIDs {
		if p := table[id].Load(); p != nil {
			return p
		}
		dc := build(d)
		if table[id].CompareAndSwap(nil, &dc) {
			return &dc
		}
		return table[id].Load()
	}
	dc := build(d)
	return &dc
}

func (s *Style) usesPalette() bool {
	if s == nil {
		return false
	}
	if s.DeferredColors.usesPalette() || s.Fill.UsesPalette() || s.Stroke.UsesPalette() {
		return true
	}
	for _, sh := range s.Shadows {
		if sh.DeferredColor.UsesPalette() {
			return true
		}
	}
	for _, g := range s.Gradients {
		for _, st := range g.Stops {
			if st.DeferredColor.UsesPalette() {
				return true
			}
		}
	}
	for _, f := range s.Filters {
		if f.Shadow.DeferredColor.UsesPalette() {
			return true
		}
	}
	for _, f := range s.BackdropFilters {
		if f.Shadow.DeferredColor.UsesPalette() {
			return true
		}
	}
	if s.Mask != nil {
		for _, st := range s.Mask.Stops {
			if st.DeferredColor.UsesPalette() {
				return true
			}
		}
	}
	for _, sp := range s.states().slots {
		if *sp != nil && (*sp).usesPalette() {
			return true
		}
	}
	for i := range s.Data {
		if s.Data[i].Style.usesPalette() {
			return true
		}
	}
	if gs := s.GroupStyle; gs != nil {
		for _, sp := range gs.states().slots {
			if *sp != nil && (*sp).usesPalette() {
				return true
			}
		}
		for i := range gs.Data {
			if gs.Data[i].Style.usesPalette() {
				return true
			}
		}
	}
	return false
}

func (s *Style) deferred() DeferredColors {
	if s.DeferredColors == nil {
		return DeferredColors{}
	}
	return *s.DeferredColors
}

func (s *Style) ownDeferred() *DeferredColors {
	dc := s.deferred()
	s.DeferredColors = &dc
	return s.DeferredColors
}

func (s *Style) pruneDeferred() {
	if s.DeferredColors.isZero() {
		s.DeferredColors = nil
	}
}

func (s *Style) hasBackground() bool {
	return s.Background != 0 || (s.DeferredColors != nil && s.DeferredColors.Background.IsSet())
}

func (s *Style) hasDeferredEffects() bool {
	for _, sh := range s.Shadows {
		if sh.DeferredColor.IsSet() {
			return true
		}
	}
	for _, g := range s.Gradients {
		for _, st := range g.Stops {
			if st.DeferredColor.IsSet() {
				return true
			}
		}
	}
	for _, f := range s.Filters {
		if f.Shadow.DeferredColor.IsSet() {
			return true
		}
	}
	for _, f := range s.BackdropFilters {
		if f.Shadow.DeferredColor.IsSet() {
			return true
		}
	}
	if s.Mask != nil {
		for _, st := range s.Mask.Stops {
			if st.DeferredColor.IsSet() {
				return true
			}
		}
	}
	return false
}

func resolveColorPair(lit Color, def DeferredColor, current Color, pal driver.ColorLookup) Color {
	if def.IsSet() {
		return driver.ResolveDeferredColor(def, current, pal)
	}
	return lit
}

func mergeColorField(dstLit *Color, dstDef *DeferredColor, srcLit Color, srcDef DeferredColor) {
	if srcDef.IsSet() {
		*dstLit = 0
		*dstDef = srcDef
	} else if srcLit != 0 {
		*dstLit = srcLit
		*dstDef = DeferredColor{}
	}
}

func (s *Style) resolveBackground(color Color, pal driver.ColorLookup) Color {
	return resolveColorPair(s.Background, s.deferred().Background, color, pal)
}

func (s *Style) resolveCaretColor(color Color, pal driver.ColorLookup) Color {
	return resolveColorPair(s.CaretColor, s.deferred().CaretColor, color, pal)
}

func (s *Style) clearDeferredBg() {
	if s.DeferredColors != nil && s.DeferredColors.Background.IsSet() {
		s.ownDeferred().Background = DeferredColor{}
		s.pruneDeferred()
	}
}

func (s *Style) setBgDeferred(c DeferredColor) {
	s.Background = 0
	if c.IsSet() {
		if s.DeferredColors == nil {
			s.DeferredColors = singleDeferred(&cachedDeferredBg, c, func(d DeferredColor) DeferredColors {
				return DeferredColors{Background: d}
			})
		} else {
			s.ownDeferred().Background = c
		}
		return
	}
	s.clearDeferredBg()
}

func (s *Style) clearDeferredTextColor() {
	if s.DeferredColors != nil && s.DeferredColors.Color.IsSet() {
		s.ownDeferred().Color = DeferredColor{}
		s.pruneDeferred()
	}
}

func (s *Style) setTextColorDeferred(c DeferredColor) {
	s.Color = 0
	if c.IsSet() {
		if s.DeferredColors == nil {
			s.DeferredColors = singleDeferred(&cachedDeferredColor, c, func(d DeferredColor) DeferredColors {
				return DeferredColors{Color: d}
			})
		} else {
			s.ownDeferred().Color = c
		}
		return
	}
	s.clearDeferredTextColor()
}

func (s *Style) clearDeferredBorderColor() {
	if s.DeferredColors != nil && s.DeferredColors.BorderColor.IsSet() {
		s.ownDeferred().BorderColor = DeferredColor{}
		s.pruneDeferred()
	}
}

func (s *Style) setBorderColorDeferred(c DeferredColor) {
	s.BorderColor = 0
	if c.IsSet() {
		if s.DeferredColors == nil {
			s.DeferredColors = singleDeferred(&cachedDeferredBorder, c, func(d DeferredColor) DeferredColors {
				return DeferredColors{BorderColor: d}
			})
		} else {
			s.ownDeferred().BorderColor = c
		}
		return
	}
	s.clearDeferredBorderColor()
}

func (s *Style) setBgSource(c ColorSource) {
	switch c := c.(type) {
	case Color:
		s.Background = c
		if s.DeferredColors != nil {
			s.clearDeferredBg()
		}
	case DeferredColor:
		s.setBgDeferred(c)
	case nil:
		s.Background = 0
		if s.DeferredColors != nil {
			s.clearDeferredBg()
		}
	}
}

func (s *Style) setTextColorSource(c ColorSource) {
	switch c := c.(type) {
	case Color:
		s.Color = c
		if s.DeferredColors != nil {
			s.clearDeferredTextColor()
		}
	case DeferredColor:
		s.setTextColorDeferred(c)
	case nil:
		s.Color = 0
		if s.DeferredColors != nil {
			s.clearDeferredTextColor()
		}
	}
}

func (s *Style) borderSideColorPtr(side borderSide) *Color {
	switch side {
	case borderSideTop:
		return &s.BorderColors.Top
	case borderSideRight:
		return &s.BorderColors.Right
	case borderSideBottom:
		return &s.BorderColors.Bottom
	default:
		return &s.BorderColors.Left
	}
}

func deferredBorderSidePtr(dc *DeferredColors, side borderSide) *DeferredColor {
	switch side {
	case borderSideTop:
		return &dc.BorderColors.Top
	case borderSideRight:
		return &dc.BorderColors.Right
	case borderSideBottom:
		return &dc.BorderColors.Bottom
	default:
		return &dc.BorderColors.Left
	}
}

func (s *Style) clearDeferredBorderSide(side borderSide) {
	if s.DeferredColors != nil && deferredBorderSidePtr(s.DeferredColors, side).IsSet() {
		*deferredBorderSidePtr(s.ownDeferred(), side) = DeferredColor{}
		s.pruneDeferred()
	}
}

func (s *Style) setBorderSideSource(side borderSide, c ColorSource) {
	litDst := s.borderSideColorPtr(side)
	switch c := c.(type) {
	case Color:
		*litDst = c
		if s.DeferredColors != nil {
			s.clearDeferredBorderSide(side)
		}
	case DeferredColor:
		*litDst = 0
		if c.IsSet() {
			if s.DeferredColors == nil {
				s.DeferredColors = singleDeferred(&cachedDeferredSide[side], c, func(d DeferredColor) DeferredColors {
					var dc DeferredColors
					*deferredBorderSidePtr(&dc, side) = d
					return dc
				})
			} else {
				*deferredBorderSidePtr(s.ownDeferred(), side) = c
			}
		} else {
			s.clearDeferredBorderSide(side)
		}
	case nil:
		*litDst = 0
		if s.DeferredColors != nil {
			s.clearDeferredBorderSide(side)
		}
	}
}

func (s *Style) setBorderColorSource(c ColorSource) {
	switch c := c.(type) {
	case Color:
		s.BorderColor = c
		if s.DeferredColors != nil {
			s.clearDeferredBorderColor()
		}
	case DeferredColor:
		s.setBorderColorDeferred(c)
	case nil:
		s.BorderColor = 0
		if s.DeferredColors != nil {
			s.clearDeferredBorderColor()
		}
	}
}

// WithBg returns a copy of s with its background set to c (a literal Color or
// DeferredColor). Useful in state styles and StyleFunc.
func (s Style) WithBg(c ColorSource) Style {
	if lit, ok := c.(Color); ok && s.DeferredColors == nil {
		s.Background = lit
		return s
	}
	s.setBgSource(c)
	return s
}

// WithColor returns a copy of s with its text color set to c (a literal Color
// or DeferredColor). Useful in state styles and StyleFunc.
func (s Style) WithColor(c ColorSource) Style {
	if lit, ok := c.(Color); ok && s.DeferredColors == nil {
		s.Color = lit
		return s
	}
	s.setTextColorSource(c)
	return s
}

func (s *Style) clearBorderEdges() {
	s.Borders = Edges{}
	s.BorderColors = EdgeColors{}
	if s.DeferredColors != nil && !s.DeferredColors.BorderColors.isZero() {
		s.ownDeferred().BorderColors = DeferredEdgeColors{}
		s.pruneDeferred()
	}
}

func (s *Style) ensureBorderEdges() {
	if s.Borders == (Edges{}) && s.BorderWidth != 0 {
		s.Borders = All(s.BorderWidth)
	}
}

// WithBorder returns a copy of s with its uniform border width and color set,
// clearing any per-edge border overrides.
func (s Style) WithBorder(width Points, c ColorSource) Style {
	s.clearBorderEdges()
	s.BorderWidth = width
	if lit, ok := c.(Color); ok && s.DeferredColors == nil {
		s.BorderColor = lit
		return s
	}
	s.setBorderColorSource(c)
	return s
}

// WithBorderColor returns a copy of s with its border color set to c.
func (s Style) WithBorderColor(c ColorSource) Style {
	if lit, ok := c.(Color); ok && s.DeferredColors == nil {
		s.BorderColor = lit
		return s
	}
	s.setBorderColorSource(c)
	return s
}

// WithBorderTop returns a copy of s with its top border width and color set
// from a literal Color or DeferredColor without overwriting other edges.
func (s Style) WithBorderTop(width Points, c ColorSource) Style {
	s.ensureBorderEdges()
	s.Borders.Top = width
	if lit, ok := c.(Color); ok && s.DeferredColors == nil {
		s.BorderColors.Top = lit
		return s
	}
	s.setBorderSideSource(borderSideTop, c)
	return s
}

// WithBorderRight returns a copy of s with its right border width and color set
// from a literal Color or DeferredColor without overwriting other edges.
func (s Style) WithBorderRight(width Points, c ColorSource) Style {
	s.ensureBorderEdges()
	s.Borders.Right = width
	if lit, ok := c.(Color); ok && s.DeferredColors == nil {
		s.BorderColors.Right = lit
		return s
	}
	s.setBorderSideSource(borderSideRight, c)
	return s
}

// WithBorderBottom returns a copy of s with its bottom border width and color
// set from a literal Color or DeferredColor without overwriting other edges.
func (s Style) WithBorderBottom(width Points, c ColorSource) Style {
	s.ensureBorderEdges()
	s.Borders.Bottom = width
	if lit, ok := c.(Color); ok && s.DeferredColors == nil {
		s.BorderColors.Bottom = lit
		return s
	}
	s.setBorderSideSource(borderSideBottom, c)
	return s
}

// WithBorderLeft returns a copy of s with its left border width and color set
// from a literal Color or DeferredColor without overwriting other edges.
func (s Style) WithBorderLeft(width Points, c ColorSource) Style {
	s.ensureBorderEdges()
	s.Borders.Left = width
	if lit, ok := c.(Color); ok && s.DeferredColors == nil {
		s.BorderColors.Left = lit
		return s
	}
	s.setBorderSideSource(borderSideLeft, c)
	return s
}

func mergeStateStyle(dst **Style, s Style) {
	if *dst == nil {
		cp := s
		*dst = &cp
	} else {
		merged := (*dst).Merge(s)
		*dst = &merged
	}
}

// WithHover returns a copy of s with h merged into its Hover state style.
func (s Style) WithHover(h Style) Style {
	mergeStateStyle(&s.Hover, h)
	return s
}

// WithActive returns a copy of s with a merged into its Active state style.
func (s Style) WithActive(a Style) Style {
	mergeStateStyle(&s.Active, a)
	return s
}

// WithSelected returns a copy of s with sel merged into its Selected state style.
func (s Style) WithSelected(sel Style) Style {
	mergeStateStyle(&s.Selected, sel)
	return s
}

// WithFocusVisible returns a copy of s with f merged into its FocusVisible state style.
func (s Style) WithFocusVisible(f Style) Style {
	mergeStateStyle(&s.FocusVisible, f)
	return s
}

func (s *Style) backgroundColorValue() ColorValue {
	return ColorValue{Color: s.Background, Deferred: s.deferred().Background}
}

func (s *Style) colorValue() ColorValue {
	return ColorValue{Color: s.Color, Deferred: s.deferred().Color}
}

func (s *Style) setColorField(dstLit *Color, dstDef func(*DeferredColors) *DeferredColor, v ColorValue) {
	if v.Deferred.IsSet() {
		*dstLit = 0
		*dstDef(s.ownDeferred()) = v.Deferred
		return
	}
	*dstLit = v.Color
	if s.DeferredColors != nil {
		*dstDef(s.ownDeferred()) = DeferredColor{}
		s.pruneDeferred()
	}
}

func (s *Style) clearColor() {
	s.Color = 0
	if s.DeferredColors != nil && s.DeferredColors.Color.IsSet() {
		s.ownDeferred().Color = DeferredColor{}
		s.pruneDeferred()
	}
}

func (s *Style) clearTextShadow() {
	s.TextShadowColor, s.TextShadowOffset, s.TextShadowRadius = 0, Point{}, 0
	if s.DeferredColors != nil && s.DeferredColors.TextShadowColor.IsSet() {
		s.ownDeferred().TextShadowColor = DeferredColor{}
		s.pruneDeferred()
	}
}

// DataStyle styles a node, or a group, that shows the data-* attribute
// Name (PartStates.Data).
type DataStyle struct {
	Name  string
	Style *Style
}

// stateCount is how many states stateSet lists.
const stateCount = 15

// stateSet points at the state styles of a Style or a GroupStyle: all
// but Data's in the order they merge, as classStates lists their class
// bits. Disabled is last, after Data.
type stateSet struct {
	slots [stateCount]**Style
	data  *[]DataStyle
}

func (s *Style) states() stateSet {
	return stateSet{[stateCount]**Style{&s.Checked, &s.Indeterminate, &s.Selected, &s.FocusWithin, &s.Hover, &s.Focus,
		&s.FocusVisible, &s.Active, &s.AriaBusy, &s.AriaChecked, &s.Expanded, &s.AriaInvalid, &s.Pressed, &s.AriaSelected, &s.Disabled}, &s.Data}
}

func (g *GroupStyle) states() stateSet {
	return stateSet{[stateCount]**Style{&g.Checked, &g.Indeterminate, &g.Selected, &g.FocusWithin, &g.Hover, &g.Focus,
		&g.FocusVisible, &g.Active, &g.AriaBusy, &g.AriaChecked, &g.Expanded, &g.AriaInvalid, &g.Pressed, &g.AriaSelected, &g.Disabled}, &g.Data}
}

// copyFrom sets s's styles to o's.
func (s stateSet) copyFrom(o stateSet) {
	for i := range s.slots {
		*s.slots[i] = *o.slots[i]
	}
	*s.data = *o.data
}

// dataStyle returns the style of the attribute name, made when missing,
// keeping the list sorted.
func (s stateSet) dataStyle(name string) *Style {
	i, found := slices.BinarySearchFunc(*s.data, name, func(d DataStyle, n string) int { return strings.Compare(d.Name, n) })
	if !found {
		*s.data = slices.Insert(slices.Clone(*s.data), i, DataStyle{Name: name, Style: &Style{}})
	}
	return (*s.data)[i].Style
}

// PhysicalEdges are the sides of a style's box that stay on their sides
// right to left (Style.PhysicalEdges).
type PhysicalEdges struct {
	Margin, Padding, Inset Sides
}

// PhysicalBorders are the parts of a style's border that stay on their
// sides right to left (Style.PhysicalBorders).
type PhysicalBorders struct {
	Widths, Colors Sides
	// Corners has SideLeft for the left corners and SideRight for the
	// right ones.
	Corners Sides
}

// Display says whether a node takes part in layout.
type Display uint8

const (
	DisplayFlex Display = iota + 1
	// DisplayNone hides the node and takes it out of layout.
	DisplayNone
	// DisplayGrid lays children out in a CSS grid.
	DisplayGrid
	// DisplayBlock stacks children as CSS block boxes, collapsing their
	// vertical margins.
	DisplayBlock
	// DisplayOverlay stacks direct children into one shared cell sized to
	// the largest child, honoring alignment (used by ZStack).
	DisplayOverlay
)

// BoxSizing is the CSS box-sizing property.
type BoxSizing uint8

const (
	BorderBox BoxSizing = iota + 1
	ContentBox
)

// Sides is a set of sides of a box.
type Sides uint8

const (
	SideTop Sides = 1 << iota
	SideRight
	SideBottom
	SideLeft
	// SidesHorizontal and SidesVertical are left and right, top and bottom.
	SidesHorizontal = SideLeft | SideRight
	SidesVertical   = SideTop | SideBottom
	SidesAll        = SidesHorizontal | SidesVertical
)

// Position says how a node is placed in its parent.
type Position uint8

const (
	// Relative nodes flow in their parent; Top and Left offset them.
	Relative Position = iota + 1
	// Absolute nodes leave the flow and are placed by Top, Right, Bottom
	// and Left in the padding box of their nearest positioned ancestor.
	Absolute
	// Static nodes flow in their parent and ignore Top, Right, Bottom and
	// Left, so absolute nodes inside them are placed by an ancestor.
	Static
	// Fixed nodes leave the flow and are placed by Top, Right, Bottom and
	// Left in the root view, or the modal they are in, whatever scrolls.
	Fixed
	// Sticky nodes flow as relative ones, then stick in the nearest scroll view around them: Top (Left in a horizontal one) from its start, or Bottom (Right) from its end when the start inset is auto. Travel stays inside their parent's content. They draw above their siblings with the same ZIndex.
	Sticky
)

// LayoutDirection is the direction a node's content flows in.
type LayoutDirection uint8

const (
	DirectionLTR LayoutDirection = iota + 1
	DirectionRTL
)

// WritingDirection is the base direction of a text's paragraphs.
type WritingDirection uint8

const (
	WritingLTR WritingDirection = iota + 1
	WritingRTL
	// WritingAuto takes the direction of the text's first strong
	// character, as HTML's dir="auto".
	WritingAuto
)

// rtlText reports whether text written s starts right to left: its first
// letter is Hebrew, Arabic or of another right-to-left script.
func rtlText(s string) bool {
	for _, r := range s {
		switch {
		case r >= 0x0590 && r <= 0x08ff, r >= 0xfb1d && r <= 0xfdff, r >= 0xfe70 && r <= 0xfefc,
			r >= 0x10800 && r <= 0x10fff, r >= 0x1e800 && r <= 0x1efff:
			if unicode.IsLetter(r) {
				return true
			}
		case unicode.IsLetter(r):
			return false
		}
	}
	return false
}

// BorderCurve is the shape of rounded corners.
type BorderCurve uint8

const (
	BorderCurveCircular BorderCurve = iota + 1
	BorderCurveContinuous
)

// Visibility says whether a node is seen while it keeps its place.
type Visibility uint8

const (
	VisibilityVisible Visibility = iota + 1
	VisibilityHidden
)

// WhiteSpace says whether text wraps.
type WhiteSpace uint8

const (
	WhiteSpaceNormal WhiteSpace = iota + 1
	WhiteSpaceNoWrap
)

// NoLineLimit, as a style's NumberOfLines, lifts a limit a text has.
const NoLineLimit = -1

// UserSelect says whether the user may select text.
type UserSelect uint8

const (
	UserSelectText UserSelect = iota + 1
	UserSelectNone
)

// GroupStyle styles a node by the states of its nearest group: the
// nearest ancestor whose Group is Name, or any group when Name is empty,
// as Tailwind's group-hover and its kin do.
type GroupStyle struct {
	Name                                                                string
	Hover, Focus, Active, Selected, Checked, Indeterminate, Disabled    *Style
	FocusWithin, AriaBusy, AriaChecked, Expanded, Pressed, AriaSelected *Style
	FocusVisible, AriaInvalid                                           *Style
	// Data are styles of data-* attributes of the group, sorted by name.
	Data []DataStyle
}

// FlexDirection is the main axis of a container, as in CSS.
type FlexDirection uint8

const (
	// Column lays children out top to bottom, the default as in React Native.
	Column FlexDirection = iota + 1
	Row
	ColumnReverse
	RowReverse
)

func (d FlexDirection) row() bool { return d == Row || d == RowReverse }

// FlexWrap says whether children wrap onto more lines.
type FlexWrap uint8

const (
	NoWrap FlexWrap = iota + 1
	Wrap
	WrapReverse
)

// Align places children on the cross axis (align-items, align-self,
// align-content) and grid items along the row (justify-items,
// justify-self). Start and end are React Native's flex-start and flex-end.
type Align uint8

const (
	AlignStretch Align = iota + 1
	AlignStart
	AlignCenter
	AlignEnd
	AlignSpaceBetween // align-content only
	AlignSpaceAround  // align-content only
	AlignBaseline     // items only
	AlignSpaceEvenly  // align-content only
)

// Justify places children on the main axis (justify-content).
type Justify uint8

const (
	JustifyStart Justify = iota + 1
	JustifyCenter
	JustifyEnd
	JustifySpaceBetween
	JustifySpaceAround
	JustifySpaceEvenly
	// JustifyStretch stretches a grid's auto tracks across the row, which
	// grids do when it is unset.
	JustifyStretch
)

// Overflow says whether a node clips its children.
type Overflow uint8

const (
	Visible Overflow = iota + 1
	Hidden
	// OverflowScroll makes the node a scroll container in layout, as
	// CSS's overflow: scroll, and clips it; only Scroll views scroll.
	OverflowScroll
)

// FlexShrink is a flex item's shrink factor. Its zero value is unset:
// ordinary items do not shrink (0), while growing items (FlexGrow > 0),
// scroll views along their scroll axis, and auto-sized wrappers around
// them shrink to fit (1). Direct children of a Scroll along its scroll
// axis default to 0. Make an explicit factor with Shrink, or use NoShrink
// for 0.
type FlexShrink struct {
	value float32
	set   bool
}

// NoShrink keeps a flex item from shrinking (a shrink factor of 0).
var NoShrink = Shrink(0)

// Shrink returns a flex shrink factor, clamped to at least 0.
func Shrink(factor float32) FlexShrink {
	if factor <= 0 || factor != factor {
		factor = 0
	}
	return FlexShrink{value: factor, set: true}
}

// IsSet reports whether the shrink factor was set explicitly.
func (f FlexShrink) IsSet() bool { return f.set }

// Value returns the shrink factor, 0 when unset.
func (f FlexShrink) Value() float32 {
	if !f.set {
		return 0
	}
	return f.value
}

// Opacity is a node's opacity from 0 to 1. Its zero value is unset,
// which is opaque; make one with Alpha.
type Opacity = driver.Opacity

// Alpha returns an opacity from 0 (invisible) to 1 (opaque).
func Alpha(a float32) Opacity { return driver.Alpha(a) }

// FontStyle is upright or italic.
type FontStyle uint8

const (
	FontStyleNormal FontStyle = iota + 1
	FontStyleItalic
)

// TextAlignVertical is where text shorter than its box sits in it.
type TextAlignVertical uint8

const (
	TextAlignVerticalTop TextAlignVertical = iota + 1
	TextAlignVerticalCenter
	TextAlignVerticalBottom
)

// fraction is how far down the free space the text moves.
func (a TextAlignVertical) fraction() Points {
	switch a {
	case TextAlignVerticalCenter:
		return 0.5
	case TextAlignVerticalBottom:
		return 1
	}
	return 0
}

// FontSmoothing is how glyph edges are drawn; the zero value inherits.
type FontSmoothing uint8

const (
	// FontSmoothingAuto draws glyphs as the platform does.
	FontSmoothingAuto FontSmoothing = iota + 1
	// FontSmoothingAntialiased draws them with grayscale antialiasing,
	// without the smoothing that darkens their stems on macOS: lighter,
	// most of all light text on a dark background.
	FontSmoothingAntialiased
)

// TextTransform changes the case of text as it is laid out.
type TextTransform uint8

const (
	TextTransformNone TextTransform = iota + 1
	TextTransformUppercase
	TextTransformLowercase
	// TextTransformCapitalize upper-cases the first letter or digit of
	// each word.
	TextTransformCapitalize
)

// Apply returns s in the case x asks for.
func (x TextTransform) Apply(s string) string {
	switch x {
	case TextTransformUppercase:
		return strings.ToUpper(s)
	case TextTransformLowercase:
		return strings.ToLower(s)
	case TextTransformCapitalize:
		var b strings.Builder
		b.Grow(len(s))
		start := true
		for _, r := range s {
			if start && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
				b.WriteRune(unicode.ToTitle(r))
				start = false
				continue
			}
			b.WriteRune(r)
			if unicode.IsSpace(r) {
				start = true
			}
		}
		return b.String()
	}
	return s
}

// Zero is a length of no points that, unlike 0, is set, as Transparent
// is a color: Padding: All(Zero) takes away the padding a style under it
// gives, where 0 would leave it. It works in Margin, Padding, Borders,
// BorderWidth, CornerRadius and the gaps, and a view lays it out and
// draws it as 0.
const Zero Points = math.SmallestNonzeroFloat32

// unzeroed is s with Zero as 0 in the fields that take it.
func (s Style) unzeroed() Style {
	for _, e := range []*Edges{&s.Margin, &s.Padding, &s.Borders} {
		for _, p := range []*Points{&e.Top, &e.Right, &e.Bottom, &e.Left} {
			if *p == Zero {
				*p = 0
			}
		}
	}
	for _, p := range []*Points{&s.Gap, &s.RowGap, &s.ColumnGap, &s.BorderWidth, &s.CornerRadius} {
		if *p == Zero {
			*p = 0
		}
	}
	return s
}

// IsZero reports whether s sets nothing.
func (s Style) IsZero() bool { return isZeroStyle(&s) }

// Box is a View with s as its style and children and no other props. Use a
// View literal when the view sets StyleFunc, an event or another field.
func (s Style) Box(children ...Node) View {
	return View{Style: s, Children: children}
}

// Merge returns s with every field o sets replacing s's.
func (s Style) Merge(o Style) Style {
	set(&s.Display, o.Display)
	set(&s.Position, o.Position)
	set(&s.Direction, o.Direction)
	set(&s.Wrap, o.Wrap)
	set(&s.JustifyContent, o.JustifyContent)
	set(&s.AlignItems, o.AlignItems)
	set(&s.AlignSelf, o.AlignSelf)
	set(&s.AlignContent, o.AlignContent)
	set(&s.JustifyItems, o.JustifyItems)
	set(&s.JustifySelf, o.JustifySelf)
	set(&s.FlexGrow, o.FlexGrow)
	set(&s.FlexShrink, o.FlexShrink)
	set(&s.FlexBasis, o.FlexBasis)
	set(&s.Width, o.Width)
	set(&s.Height, o.Height)
	set(&s.MinWidth, o.MinWidth)
	set(&s.MinHeight, o.MinHeight)
	set(&s.MaxWidth, o.MaxWidth)
	set(&s.MaxHeight, o.MaxHeight)
	set(&s.AspectRatio, o.AspectRatio)
	set(&s.BoxSizing, o.BoxSizing)
	set(&s.Top, o.Top)
	set(&s.Right, o.Right)
	set(&s.Bottom, o.Bottom)
	set(&s.Left, o.Left)
	set(&s.LayoutDirection, o.LayoutDirection)
	set(&s.ZIndex, o.ZIndex)
	if o.Margin != (Edges{}) || o.MarginPercent != 0 {
		s.Margin, s.MarginPercent = o.Margin, o.MarginPercent
	}
	set(&s.AutoMargin, o.AutoMargin)
	if o.Padding != (Edges{}) || o.PaddingPercent != 0 {
		s.Padding, s.PaddingPercent = o.Padding, o.PaddingPercent
	}
	set(&s.PaddingEnv, o.PaddingEnv)
	set(&s.MarginEnv, o.MarginEnv)
	set(&s.Gap, o.Gap)
	set(&s.RowGap, o.RowGap)
	set(&s.ColumnGap, o.ColumnGap)
	set(&s.GridTemplateColumns, o.GridTemplateColumns)
	set(&s.GridTemplateRows, o.GridTemplateRows)
	set(&s.GridAutoColumns, o.GridAutoColumns)
	set(&s.GridAutoRows, o.GridAutoRows)
	set(&s.GridAutoFlow, o.GridAutoFlow)
	set(&s.GridRow, o.GridRow)
	set(&s.GridColumn, o.GridColumn)
	origS, origO := s.DeferredColors, o.DeferredColors
	hasDeferred := origS != nil || origO != nil
	var dc, odc DeferredColors
	if hasDeferred {
		dc, odc = s.deferred(), o.deferred()
		mergeColorField(&s.Background, &dc.Background, o.Background, odc.Background)
		set(&s.BackgroundInsetTop, o.BackgroundInsetTop)
		set(&s.BackgroundInsetBottom, o.BackgroundInsetBottom)
		setSlice(&s.Gradients, o.Gradients)
		set(&s.CornerRadius, o.CornerRadius)
		set(&s.CornerRadii, o.CornerRadii)
		set(&s.BorderCurve, o.BorderCurve)
		set(&s.BorderWidth, o.BorderWidth)
		set(&s.Borders, o.Borders)
		mergeColorField(&s.BorderColor, &dc.BorderColor, o.BorderColor, odc.BorderColor)
		if o.BorderColors != (EdgeColors{}) || !odc.BorderColors.isZero() {
			s.BorderColors = EdgeColors{}
			dc.BorderColors = DeferredEdgeColors{}
			mergeColorField(&s.BorderColors.Top, &dc.BorderColors.Top, o.BorderColors.Top, odc.BorderColors.Top)
			mergeColorField(&s.BorderColors.Right, &dc.BorderColors.Right, o.BorderColors.Right, odc.BorderColors.Right)
			mergeColorField(&s.BorderColors.Bottom, &dc.BorderColors.Bottom, o.BorderColors.Bottom, odc.BorderColors.Bottom)
			mergeColorField(&s.BorderColors.Left, &dc.BorderColors.Left, o.BorderColors.Left, odc.BorderColors.Left)
		}
	} else {
		set(&s.Background, o.Background)
		set(&s.BackgroundInsetTop, o.BackgroundInsetTop)
		set(&s.BackgroundInsetBottom, o.BackgroundInsetBottom)
		setSlice(&s.Gradients, o.Gradients)
		set(&s.CornerRadius, o.CornerRadius)
		set(&s.CornerRadii, o.CornerRadii)
		set(&s.BorderCurve, o.BorderCurve)
		set(&s.BorderWidth, o.BorderWidth)
		set(&s.Borders, o.Borders)
		set(&s.BorderColor, o.BorderColor)
		set(&s.BorderColors, o.BorderColors)
	}
	s.RowByDefault = s.RowByDefault || o.RowByDefault
	s.PhysicalEdges.Margin |= o.PhysicalEdges.Margin
	s.PhysicalEdges.Padding |= o.PhysicalEdges.Padding
	s.PhysicalEdges.Inset |= o.PhysicalEdges.Inset
	s.PhysicalBorders.Widths |= o.PhysicalBorders.Widths
	s.PhysicalBorders.Colors |= o.PhysicalBorders.Colors
	s.PhysicalBorders.Corners |= o.PhysicalBorders.Corners
	set(&s.BorderStyle, o.BorderStyle)
	set(&s.OutlineWidth, o.OutlineWidth)
	set(&s.OutlineOffset, o.OutlineOffset)
	if hasDeferred {
		mergeColorField(&s.OutlineColor, &dc.OutlineColor, o.OutlineColor, odc.OutlineColor)
	} else {
		set(&s.OutlineColor, o.OutlineColor)
	}
	set(&s.OutlineStyle, o.OutlineStyle)
	set(&s.Opacity, o.Opacity)
	set(&s.Visibility, o.Visibility)
	set(&s.Overflow, o.Overflow)
	set(&s.OverflowX, o.OverflowX)
	set(&s.OverflowY, o.OverflowY)
	if hasDeferred {
		mergeColorField(&s.ShadowColor, &dc.ShadowColor, o.ShadowColor, odc.ShadowColor)
	} else {
		set(&s.ShadowColor, o.ShadowColor)
	}
	set(&s.ShadowOffset, o.ShadowOffset)
	set(&s.ShadowRadius, o.ShadowRadius)
	setSlice(&s.Shadows, o.Shadows)
	setSlice(&s.Filters, o.Filters)
	setSlice(&s.BackdropFilters, o.BackdropFilters)
	set(&s.BackdropMaterial, o.BackdropMaterial)
	set(&s.GlassEffect, o.GlassEffect)
	set(&s.GlassInteractive, o.GlassInteractive)
	set(&s.Mask, o.Mask)
	set(&s.ClipPath, o.ClipPath)
	set(&s.BlendMode, o.BlendMode)
	if hasDeferred {
		mergeColorField(&s.TintColor, &dc.TintColor, o.TintColor, odc.TintColor)
		assignDeferredColors(&s, origS, origO, dc)
	} else {
		set(&s.TintColor, o.TintColor)
	}
	set(&s.Cursor, o.Cursor)
	if o.CursorImage != nil {
		s.CursorImage = o.CursorImage
	} else if o.Cursor != CursorAuto {
		s.CursorImage = nil
	}
	set(&s.ObjectPosition, o.ObjectPosition)
	set(&s.VerticalAlign, o.VerticalAlign)
	set(&s.BaselineShift, o.BaselineShift)
	s.Transform, s.Transforms = mergeTransforms(s.Transform, s.Transforms, o.Transform, o.Transforms)
	set(&s.TransformOrigin, o.TransformOrigin)
	set(&s.TransformOriginZ, o.TransformOriginZ)
	set(&s.Perspective, o.Perspective)
	set(&s.BackfaceHidden, o.BackfaceHidden)
	set(&s.Transition, o.Transition)
	set(&s.Animation, o.Animation)
	set(&s.Animated, o.Animated)
	s.mergeText(o)
	set(&s.Group, o.Group)
	set(&s.GroupStyle, o.GroupStyle)
	dst, src := s.states(), o.states()
	for i := range dst.slots {
		set(dst.slots[i], *src.slots[i])
	}
	setSlice(&s.Data, o.Data)
	set(&s.NumberOfLines, o.NumberOfLines)
	set(&s.TextOverflow, o.TextOverflow)
	set(&s.PointerEvents, o.PointerEvents)
	set(&s.ObjectFit, o.ObjectFit)
	return s
}

// mergeTransforms is b over a, CSS's properties one by one: translate,
// rotate, scale and perspective each replace their own, and the transform
// property's functions, fixed or a list, replace each other.
func mergeTransforms(a Transform, al []TransformStep, b Transform, bl []TransformStep) (Transform, []TransformStep) {
	if b.TranslateX != 0 || b.TranslateY != 0 || b.TranslateXPercent != 0 || b.TranslateYPercent != 0 {
		a.TranslateX, a.TranslateY, a.TranslateXPercent, a.TranslateYPercent = b.TranslateX, b.TranslateY, b.TranslateXPercent, b.TranslateYPercent
	}
	set(&a.Rotate, b.Rotate)
	if b.Scale != 0 || b.ScaleX != 0 || b.ScaleY != 0 {
		a.Scale, a.ScaleX, a.ScaleY = b.Scale, b.ScaleX, b.ScaleY
	}
	set(&a.Perspective, b.Perspective)
	if bl != nil || b.RotateX != 0 || b.RotateY != 0 || b.RotateZ != 0 || b.SkewX != 0 || b.SkewY != 0 {
		a.RotateX, a.RotateY, a.RotateZ, a.SkewX, a.SkewY = b.RotateX, b.RotateY, b.RotateZ, b.SkewX, b.SkewY
		al = bl
	}
	return a, al
}

// Interaction states a node's style depends on.
const (
	statePressed uint8 = 1 << iota
	stateHovered
	stateFocused
	// stateFocusWithin is the core's own: the focus is on the node or
	// inside it (updateFocusWithin).
	stateFocusWithin
	// stateFocusVisible is the core's own too: the focus shows
	// (updateFocusVisible).
	stateFocusVisible
)

// ariaBusyState is the first aria-* state's slot in StateStyles.slots.
const ariaBusyState = 8

// shownStates are the states a node, or its group, is in, in the order
// of StateStyles.slots, and the data-* attributes it shows.
type shownStates struct {
	on   [stateCount]bool
	data []string
}

// statesOf is the states of a node with interaction states and props p.
func statesOf(states uint8, p *driver.ViewProps, data []string) shownStates {
	return shownStates{data: data, on: [stateCount]bool{p.Checked, p.Indeterminate, p.Selected, states&stateFocusWithin != 0,
		states&stateHovered != 0, states&stateFocused != 0, states&stateFocusVisible != 0, states&statePressed != 0, p.Busy, p.Checked, p.Expanded,
		p.Invalid, p.Pressed, p.Selected, p.Disabled}}
}

// withStates returns s with the styles of the states n is in merged in,
// its group's first. A state's Background without Gradients replaces the
// gradients, so press feedback shows.
func (s Style) withStates(own, group shownStates) Style {
	out := s
	merge := func(on bool, st *Style) {
		if !on || st == nil {
			return
		}
		if st.hasBackground() && st.Gradients == nil {
			out.Gradients = nil
		}
		// Side by side, as a class's state variant sets one side.
		out = mergeStyles(out, *st)
	}
	apply := func(styles stateSet, shown *shownStates, group bool) {
		disabled := stateCount - 1
		for i, slot := range styles.slots[:disabled] {
			// A group's follow Tailwind's order, where aria-* come after
			// disabled, as in a browser; a node's own disabled is over all.
			if group && i == ariaBusyState {
				merge(shown.on[disabled], *styles.slots[disabled])
			}
			merge(shown.on[i], *slot)
		}
		for _, d := range *styles.data {
			merge(slices.Contains(shown.data, d.Name), d.Style)
		}
		if !group {
			merge(shown.on[disabled], *styles.slots[disabled])
		}
	}
	if gs := s.GroupStyle; gs != nil {
		apply(gs.states(), &group, true)
	}
	apply(s.states(), &own, false)
	out.states().copyFrom(s.states())
	out.GroupStyle = s.GroupStyle
	return out
}

func assignDeferredColors(s *Style, origS, origO *DeferredColors, dc DeferredColors) {
	if dc.isZero() {
		s.DeferredColors = nil
		return
	}
	if origS != nil && *origS == dc {
		s.DeferredColors = origS
		return
	}
	if origO != nil && *origO == dc {
		s.DeferredColors = origO
		return
	}
	d := new(DeferredColors)
	*d = dc
	s.DeferredColors = d
}

func (s *Style) mergeText(o Style) {
	origS, origO := s.DeferredColors, o.DeferredColors
	hasDeferred := origS != nil || origO != nil
	var dc, odc DeferredColors
	if hasDeferred {
		dc, odc = s.deferred(), o.deferred()
		mergeColorField(&s.Color, &dc.Color, o.Color, odc.Color)
	} else {
		set(&s.Color, o.Color)
	}
	set(&s.FontFamily, o.FontFamily)
	set(&s.Language, o.Language)
	set(&s.FontSize, o.FontSize)
	set(&s.FontWeight, o.FontWeight)
	set(&s.FontStyle, o.FontStyle)
	if o.LineHeight != 0 || o.LineHeightMultiple != 0 || o.LineHeightEm != 0 {
		s.LineHeight, s.LineHeightMultiple, s.LineHeightEm = o.LineHeight, o.LineHeightMultiple, o.LineHeightEm
	}
	if o.LetterSpacing != 0 || o.LetterSpacingEm != 0 {
		s.LetterSpacing, s.LetterSpacingEm = o.LetterSpacing, o.LetterSpacingEm
	}
	set(&s.TextAlign, o.TextAlign)
	set(&s.TextIndent, o.TextIndent)
	set(&s.TextDecoration, o.TextDecoration)
	set(&s.TextDecorationStyle, o.TextDecorationStyle)
	if hasDeferred {
		mergeColorField(&s.TextDecorationColor, &dc.TextDecorationColor, o.TextDecorationColor, odc.TextDecorationColor)
	} else {
		set(&s.TextDecorationColor, o.TextDecorationColor)
	}
	set(&s.TextDecorationThickness, o.TextDecorationThickness)
	set(&s.TextUnderlineOffset, o.TextUnderlineOffset)
	set(&s.FontVariant, o.FontVariant)
	setMap(&s.FontAxes, o.FontAxes)
	setMap(&s.FontFeatures, o.FontFeatures)
	set(&s.TextTransform, o.TextTransform)
	set(&s.FontSmoothing, o.FontSmoothing)
	if hasDeferred {
		mergeColorField(&s.TextShadowColor, &dc.TextShadowColor, o.TextShadowColor, odc.TextShadowColor)
	} else {
		set(&s.TextShadowColor, o.TextShadowColor)
	}
	set(&s.TextShadowOffset, o.TextShadowOffset)
	set(&s.TextShadowRadius, o.TextShadowRadius)
	set(&s.TextAlignVertical, o.TextAlignVertical)
	if hasDeferred {
		mergeColorField(&s.SelectionColor, &dc.SelectionColor, o.SelectionColor, odc.SelectionColor)
		mergeColorField(&s.CaretColor, &dc.CaretColor, o.CaretColor, odc.CaretColor)
		mergeColorField(&s.PlaceholderColor, &dc.PlaceholderColor, o.PlaceholderColor, odc.PlaceholderColor)
		assignDeferredColors(s, origS, origO, dc)
	} else {
		set(&s.SelectionColor, o.SelectionColor)
		set(&s.CaretColor, o.CaretColor)
		set(&s.PlaceholderColor, o.PlaceholderColor)
	}
	set(&s.Fill, o.Fill)
	set(&s.Stroke, o.Stroke)
	set(&s.StrokeWidth, o.StrokeWidth)
	setSlice(&s.StrokeDash, o.StrokeDash)
	set(&s.WhiteSpace, o.WhiteSpace)
	set(&s.UserSelect, o.UserSelect)
	set(&s.WritingDirection, o.WritingDirection)
	set(&s.LayoutDirection, o.LayoutDirection)
}

func set[T comparable](dst *T, v T) {
	var zero T
	if v != zero {
		*dst = v
	}
}

// setSlice sets dst to v unless v is nil: an empty slice that is not nil
// clears what dst had.
func setSlice[T any](dst *[]T, v []T) {
	if v != nil {
		*dst = v
	}
}

// setMap sets dst to v unless v is nil: an empty map that is not nil
// clears what dst had.
func setMap[K comparable, V any](dst *map[K]V, v map[K]V) {
	if v != nil {
		*dst = v
	}
}

// textFields are a style's text fields, which views pass the views inside
// them: comparable, and small enough to copy down the tree.
type textFields struct {
	Color Color
	// paletteColor distinguishes the default ink from an explicit inherited color.
	paletteColor                bool
	FontFamily                  string
	Language                    string
	FontSize                    Points
	FontWeight                  FontWeight
	FontStyle                   FontStyle
	LineHeight, LetterSpacing   Points
	TextAlign                   TextAlign
	TextIndent                  Points
	TextDecoration              TextDecoration
	SelectionColor              Color
	SelectionColorDeferred      DeferredColor
	TextDecorationStyle         TextDecorationStyle
	TextDecorationColor         Color
	TextDecorationColorDeferred DeferredColor
	TextDecorationThickness     Length
	TextUnderlineOffset         Length
	FontVariant                 FontVariant
	// FontAxes and FontFeatures hold encoded axis/feature settings, so
	// textFields stays comparable; empty is unset.
	FontAxes                         string
	FontFeatures                     string
	TextTransform                    TextTransform
	FontSmoothing                    FontSmoothing
	TextShadowColor                  Color
	TextShadowColorDeferred          DeferredColor
	TextShadowOffset                 Point
	TextShadowRadius                 Points
	TextAlignVertical                TextAlignVertical
	PlaceholderColor                 Color
	PlaceholderColorDeferred         DeferredColor
	LineHeightMultiple, LineHeightEm float32
	LetterSpacingEm                  float32
	WhiteSpace                       WhiteSpace
	UserSelect                       UserSelect
	WritingDirection                 WritingDirection
	LayoutDirection                  LayoutDirection
	Fill, Stroke                     Paint
	StrokeWidth                      Points
	// StrokeDash holds the dashes' bits, so the fields stay comparable;
	// empty is unset.
	StrokeDash string
	// attachScale is, inside a text's attachments, what the user's text size setting multiplies the text's sizes by, which its Em canvases take; 0 elsewhere.
	attachScale float32
}

// inherit returns s's text fields, falling back to parent's. A line
// height in em becomes a length where it is set.
func (s *Style) inherit(parent textFields) textFields {
	return s.inheritWithPalette(parent, nil)
}

func (s *Style) inheritWithPalette(parent textFields, pal driver.ColorLookup) textFields {
	t := parent
	dc := s.deferred()
	if dc.Color.IsSet() {
		if !dc.Color.IsCurrentColor() {
			t.Color = SetColor(driver.ResolveDeferredColor(dc.Color, parent.Color, pal))
		}
	} else {
		set(&t.Color, s.Color)
	}
	set(&t.FontFamily, s.FontFamily)
	set(&t.Language, s.Language)
	set(&t.FontSize, s.FontSize)
	set(&t.FontWeight, s.FontWeight)
	set(&t.FontStyle, s.FontStyle)
	if s.LineHeight != 0 || s.LineHeightMultiple != 0 || s.LineHeightEm != 0 {
		t.LineHeight, t.LineHeightMultiple, t.LineHeightEm = s.LineHeight, s.LineHeightMultiple, s.LineHeightEm
	}
	if s.LetterSpacing != 0 || s.LetterSpacingEm != 0 {
		t.LetterSpacing, t.LetterSpacingEm = s.LetterSpacing, s.LetterSpacingEm
	}
	set(&t.TextAlign, s.TextAlign)
	set(&t.TextIndent, s.TextIndent)
	set(&t.TextDecoration, s.TextDecoration)
	set(&t.TextDecorationStyle, s.TextDecorationStyle)
	mergeColorField(&t.TextDecorationColor, &t.TextDecorationColorDeferred, s.TextDecorationColor, dc.TextDecorationColor)
	set(&t.TextDecorationThickness, s.TextDecorationThickness)
	set(&t.TextUnderlineOffset, s.TextUnderlineOffset)
	set(&t.FontVariant, s.FontVariant)
	if s.FontAxes != nil {
		t.FontAxes = driver.EncodeFontAxes(s.FontAxes)
	}
	if s.FontFeatures != nil {
		t.FontFeatures = driver.EncodeFontFeatures(s.FontFeatures)
	}
	set(&t.TextTransform, s.TextTransform)
	set(&t.FontSmoothing, s.FontSmoothing)
	mergeColorField(&t.TextShadowColor, &t.TextShadowColorDeferred, s.TextShadowColor, dc.TextShadowColor)
	set(&t.TextShadowOffset, s.TextShadowOffset)
	set(&t.TextShadowRadius, s.TextShadowRadius)
	set(&t.TextAlignVertical, s.TextAlignVertical)
	mergeColorField(&t.SelectionColor, &t.SelectionColorDeferred, s.SelectionColor, dc.SelectionColor)
	mergeColorField(&t.PlaceholderColor, &t.PlaceholderColorDeferred, s.PlaceholderColor, dc.PlaceholderColor)
	set(&t.Fill, s.Fill)
	set(&t.Stroke, s.Stroke)
	set(&t.StrokeWidth, s.StrokeWidth)
	if s.StrokeDash != nil {
		t.StrokeDash = dashKey(s.StrokeDash)
	}
	set(&t.WhiteSpace, s.WhiteSpace)
	set(&t.UserSelect, s.UserSelect)
	set(&t.WritingDirection, s.WritingDirection)
	set(&t.LayoutDirection, s.LayoutDirection)
	if t.LineHeightEm != 0 {
		size := t.FontSize
		if size == 0 {
			size = DefaultFontSize
		}
		t.LineHeight, t.LineHeightEm = Points(t.LineHeightEm)*size, 0
	}
	if t.LetterSpacingEm != 0 {
		t.LetterSpacing, t.LetterSpacingEm = Points(t.LetterSpacingEm)*cmpOr(t.FontSize, DefaultFontSize), 0
	}
	return t
}

// dashKey encodes dashes as a comparable string: "d" and the bits of
// each length.
func dashKey(dashes []Points) string {
	b := make([]byte, 1, 1+4*len(dashes))
	b[0] = 'd'
	for _, l := range dashes {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(float32(l)))
	}
	return string(b)
}

// paint returns the SVG paint properties the text fields carry.
func (s *textFields) paint() driver.PaintStyle {
	p := driver.PaintStyle{Fill: s.Fill, Stroke: s.Stroke, StrokeWidth: s.StrokeWidth}
	if k := s.StrokeDash; k != "" {
		p.StrokeDash = make([]Points, 0, (len(k)-1)/4)
		for i := 1; i+4 <= len(k); i += 4 {
			p.StrokeDash = append(p.StrokeDash, Points(math.Float32frombits(binary.LittleEndian.Uint32([]byte(k[i:i+4])))))
		}
	}
	return p
}

func (s *textFields) usesPalette() bool {
	return s.SelectionColorDeferred.UsesPalette() ||
		s.TextDecorationColorDeferred.UsesPalette() ||
		s.TextShadowColorDeferred.UsesPalette() ||
		s.PlaceholderColorDeferred.UsesPalette() ||
		s.Fill.UsesPalette() || s.Stroke.UsesPalette()
}

func (s *textFields) resolveSelectionColor(pal driver.ColorLookup) Color {
	return resolveColorPair(s.SelectionColor, s.SelectionColorDeferred, s.Color, pal)
}

func (s *textFields) resolvePlaceholderColor(pal driver.ColorLookup) Color {
	return resolveColorPair(s.PlaceholderColor, s.PlaceholderColorDeferred, s.Color, pal)
}

// textShadow is the shadow the text fields describe, if any.
func (s *textFields) textShadow() driver.TextShadow {
	return s.textShadowWithPalette(nil)
}

func (s *textFields) textShadowWithPalette(pal driver.ColorLookup) driver.TextShadow {
	if s.TextShadowColor == 0 && !s.TextShadowColorDeferred.IsSet() && s.TextShadowOffset == (Point{}) && s.TextShadowRadius == 0 {
		return driver.TextShadow{}
	}
	c := resolveColorPair(s.TextShadowColor, s.TextShadowColorDeferred, cmpOr(s.Color, RGB(0)), pal)
	if c == 0 && !s.TextShadowColorDeferred.IsSet() {
		c = Color(0x00000055)
	}
	if c&0xff == 0 {
		return driver.TextShadow{}
	}
	return driver.TextShadow{Color: c, Offset: s.TextShadowOffset, Radius: max(s.TextShadowRadius, 0)}
}

// textStyle resolves inherited text fields into what a text engine needs.
func (s *textFields) textStyle() driver.TextStyle {
	return s.textStyleWithPalette(nil)
}

func (s *textFields) textStyleWithPalette(pal driver.ColorLookup) driver.TextStyle {
	t := driver.TextStyle{
		Transform: uint8(s.TextTransform),
		Font: Font{
			Family:   s.FontFamily,
			Language: s.Language,
			Size:     s.FontSize,
			Weight:   s.FontWeight,
			Italic:   s.FontStyle == FontStyleItalic,
			// The normal bit only marks a variant as set.
			Variant:  s.FontVariant &^ FontVariantNormal,
			Axes:     driver.DecodeFontAxes(s.FontAxes),
			Features: driver.DecodeFontFeatures(s.FontFeatures),
		},
		Color:         s.Color,
		LineHeight:    s.LineHeight,
		LetterSpacing: s.LetterSpacing,
		Align:         s.TextAlign,
		Indent:        max(s.TextIndent, 0),
		Decoration:    s.TextDecoration &^ TextDecorationNone,
		Antialiased:   s.FontSmoothing == FontSmoothingAntialiased,
	}
	if t.Decoration != 0 {
		if s.TextDecorationStyle > DecorationSolid {
			t.DecorationStyle = s.TextDecorationStyle
		}
		t.DecorationColor = resolveColorPair(s.TextDecorationColor, s.TextDecorationColorDeferred, s.Color, pal)
	}
	if t.Font.Size == 0 {
		t.Font.Size = DefaultFontSize
	}
	if t.Decoration != 0 {
		// Percentages are of the font size, as CSS's are of 1em.
		em := func(l Length) (Points, bool) {
			if p, ok := l.Points(); ok {
				return p, true
			}
			if pct, ok := l.Percent(); ok {
				return t.Font.Size * Points(pct) / 100, true
			}
			return 0, false
		}
		if p, ok := em(s.TextDecorationThickness); ok {
			t.DecorationThickness = max(p, 0)
		}
		// The offset goes with any line: an underline nested inside a
		// struck text inherits it.
		if p, ok := em(s.TextUnderlineOffset); ok {
			t.UnderlineOffset = Pt(p)
		}
	}
	if s.LineHeightMultiple > 0 {
		t.LineHeight = Points(s.LineHeightMultiple) * t.Font.Size
	}
	if t.Font.Weight == 0 {
		t.Font.Weight = FontWeightNormal
	}
	if t.Color == 0 {
		t.Color = RGB(0x000000)
	}
	if t.Align == 0 {
		t.Align = TextAlignStart
	}
	return t
}

// viewStyle is what platforms draw for a view of size whose text color
// is color, laid out right to left when rtl.
func (s *Style) viewStyle(size Size, color Color, rtl bool) driver.ViewStyle {
	return s.viewStyleWithPalette(size, color, rtl, nil)
}

func (s *Style) viewStyleWithPalette(size Size, color Color, rtl bool, pal driver.ColorLookup) driver.ViewStyle {
	dc := s.deferred()
	border := func(c Color, d DeferredColor, width Points) Color {
		if d.IsSet() {
			return driver.ResolveDeferredColor(d, color, pal)
		}
		if c == 0 && width > 0 {
			return color
		}
		return c
	}
	v := driver.ViewStyle{
		Background:        resolveColorPair(s.Background, dc.Background, color, pal),
		CornerRadius:      s.CornerRadius,
		ContinuousCorners: s.BorderCurve == BorderCurveContinuous,
		BorderWidth:       s.BorderWidth,
		BorderColor:       border(s.BorderColor, dc.BorderColor, s.BorderWidth),
		Opacity:           s.Opacity.Value(),
		Clip:              s.clips(),
		ShadowColor:       resolveColorPair(s.ShadowColor, dc.ShadowColor, color, pal),
		ShadowOffset:      s.ShadowOffset,
		ShadowRadius:      s.ShadowRadius,
		TintColor:         resolveColorPair(s.TintColor, dc.TintColor, color, pal),
		Cursor:            s.Cursor,
		BackfaceHidden:    s.BackfaceHidden,
		ChildPerspective:  max(s.Perspective, 0),
		BlendMode:         s.BlendMode,
		Material:          s.BackdropMaterial,
		Glass:             s.GlassEffect,
		GlassInteractive:  s.GlassInteractive,
		Transition:        s.Transition,
		Animation:         s.Animation,
		Hidden:            s.Visibility == VisibilityHidden,
	}
	if len(s.Transforms) != 0 || s.Transform.TranslateXPercent != 0 || s.Transform.TranslateYPercent != 0 {
		v.Transform = s.frameTransform(size)
	} else {
		v.Transform = s.Transform
	}
	if s.CursorImage != nil {
		ci := *s.CursorImage
		if ci.Fallback == CursorAuto && s.Cursor != CursorAuto {
			ci.Fallback = s.Cursor
		}
		v.CursorImage = &ci
	}
	if c := s.CornerRadii; c != (Corners{}) {
		if rtl {
			keep := s.PhysicalBorders.Corners
			c.TopLeft, c.TopRight = mirrored(c.TopLeft, c.TopRight, keep)
			c.BottomLeft, c.BottomRight = mirrored(c.BottomLeft, c.BottomRight, keep)
		}
		if c.Uniform() {
			v.CornerRadius = c.TopLeft
		} else {
			v.CornerRadius, v.Corners = 0, c
		}
	}
	if s.Borders != (Edges{}) || s.BorderColors != (EdgeColors{}) || !dc.BorderColors.isZero() {
		w := s.borders()
		sideColor := func(sideLit Color, sideDef DeferredColor, width Points) Color {
			if sideDef.IsSet() {
				return driver.ResolveDeferredColor(sideDef, color, pal)
			}
			if sideLit != 0 {
				return sideLit
			}
			return border(s.BorderColor, dc.BorderColor, width)
		}
		c := EdgeColors{
			Top:    sideColor(s.BorderColors.Top, dc.BorderColors.Top, w.Top),
			Right:  sideColor(s.BorderColors.Right, dc.BorderColors.Right, w.Right),
			Bottom: sideColor(s.BorderColors.Bottom, dc.BorderColors.Bottom, w.Bottom),
			Left:   sideColor(s.BorderColors.Left, dc.BorderColors.Left, w.Left),
		}
		if rtl {
			w.Left, w.Right = mirrored(w.Left, w.Right, s.PhysicalBorders.Widths)
			c.Left, c.Right = mirrored(c.Left, c.Right, s.PhysicalBorders.Colors)
		}
		if w == All(w.Top) && c == AllColors(c.Top) {
			v.BorderWidth, v.BorderColor = w.Top, c.Top
		} else {
			v.BorderWidth, v.BorderColor, v.Borders, v.BorderColors = 0, 0, w, c
		}
	}
	switch s.BorderStyle {
	case BorderNone, BorderHidden:
		v.BorderWidth, v.Borders, v.BorderColors = 0, Edges{}, EdgeColors{}
	case BorderDashed, BorderDotted:
		v.BorderStyle = s.BorderStyle
	}
	if s.OutlineWidth > 0 {
		oc := s.OutlineColor
		if dc.OutlineColor.IsSet() {
			oc = driver.ResolveDeferredColor(dc.OutlineColor, color, pal)
		} else if oc == 0 {
			oc = color
		}
		o := driver.Outline{Width: s.OutlineWidth, Offset: s.OutlineOffset, Color: oc, Style: s.OutlineStyle}
		if o.Style == BorderSolid {
			o.Style = 0
		}
		if o.Visible() {
			v.Outline = o
		}
	}
	if s.TransformOrigin != (ObjectPosition{}) {
		at := s.TransformOrigin.Place(size, Size{})
		v.Origin = Point{X: at.X - size.Width/2, Y: at.Y - size.Height/2}
	}
	v.OriginZ = s.TransformOriginZ
	if s.Shadows != nil || s.Gradients != nil || s.Filters != nil || s.BackdropFilters != nil || s.Mask != nil || s.ClipPath != nil {
		v.Effects = s.effectsWithPalette(size, color, pal)
	}
	return v
}

// mirrored places a left and a right value right to left: each goes to
// the other side unless keep holds it on its own, where it wins.
func mirrored[T any](left, right T, keep Sides) (l, r T) {
	var none T
	return mirroredOr(left, right, none, keep)
}

// mirroredOr is mirrored with what a side that gets no value holds.
func mirroredOr[T any](left, right, none T, keep Sides) (l, r T) {
	l, r = none, none
	if keep&SideLeft == 0 {
		r = left
	}
	if keep&SideRight == 0 {
		l = right
	}
	if keep&SideLeft != 0 {
		l = left
	}
	if keep&SideRight != 0 {
		r = right
	}
	return l, r
}

// effects resolves the effects s draws on a view of size, nil when it
// draws none.
func (s *Style) effects(size Size, color Color) *driver.Effects {
	return s.effectsWithPalette(size, color, nil)
}

func (s *Style) effectsWithPalette(size Size, color Color, pal driver.ColorLookup) *driver.Effects {
	if s.Shadows == nil && s.Gradients == nil && s.Filters == nil && s.BackdropFilters == nil && s.Mask == nil && s.ClipPath == nil {
		return nil
	}
	e := &driver.Effects{}
	for _, sh := range s.Shadows {
		if sh.DeferredColor.IsSet() {
			sh.Color = driver.ResolveDeferredColor(sh.DeferredColor, color, pal)
			sh.DeferredColor = DeferredColor{}
		}
		if sh.Color&0xff != 0 {
			e.Shadows = append(e.Shadows, sh)
		}
	}
	// An animated background replaces the gradients, as a state's does.
	if s.Animated == nil || s.Animated.Background == nil {
		for i := range s.Gradients {
			g := currentStops(s.Gradients[i], color, pal)
			if p, ok := g.Paint(size); ok {
				e.Gradients = append(e.Gradients, p)
			}
		}
	}
	for _, list := range [2]struct {
		in  []Filter
		out *[]Filter
	}{{s.Filters, &e.Filters}, {s.BackdropFilters, &e.BackdropFilters}} {
		for _, f := range list.in {
			if f.Shadow.DeferredColor.IsSet() {
				f.Shadow.Color = driver.ResolveDeferredColor(f.Shadow.DeferredColor, color, pal)
				f.Shadow.DeferredColor = DeferredColor{}
			}
			*list.out = append(*list.out, f)
		}
	}
	if s.Mask != nil {
		g := currentStops(*s.Mask, color, pal)
		if p, ok := g.Paint(size); ok {
			e.Mask = &p
		}
	}
	if s.ClipPath != nil {
		e.ClipPath = s.ClipPath.resolve()
	}
	if e.Empty() {
		return nil
	}
	return e
}

// currentStops returns g with any deferred stop colors resolved against
// color and pal, the same gradient when none are deferred.
func currentStops(g Gradient, color Color, pal driver.ColorLookup) Gradient {
	var stops []ColorStop
	for i, st := range g.Stops {
		if st.DeferredColor.IsSet() {
			if stops == nil {
				stops = slices.Clone(g.Stops)
			}
			stops[i].Color = driver.ResolveDeferredColor(st.DeferredColor, color, pal)
			stops[i].DeferredColor = DeferredColor{}
		}
	}
	if stops != nil {
		g.Stops = stops
	}
	return g
}

// overflow returns the overflow on each axis.
func (s *Style) overflow() (x, y Overflow) {
	x, y = s.Overflow, s.Overflow
	if s.OverflowX != 0 {
		x = s.OverflowX
	}
	if s.OverflowY != 0 {
		y = s.OverflowY
	}
	return x, y
}

// clips reports whether the node clips its children when drawn.
func (s *Style) clips() bool {
	x, y := s.overflow()
	return x == Hidden || x == OverflowScroll || y == Hidden || y == OverflowScroll
}
