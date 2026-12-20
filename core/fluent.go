package core

import (
	"fmt"
	"strconv"
	"strings"
)

// HStack lays its children out in a row, centered along the cross axis.
func HStack(children ...Node) *View {
	return &View{
		Style:    Style{Direction: Row, AlignItems: AlignCenter},
		Children: children,
	}
}

// VStack lays its children out in a column.
func VStack(children ...Node) *View {
	return &View{
		Style:    Style{Direction: Column},
		Children: children,
	}
}

// ZStack overlays its children in a single cell sized to its largest child,
// honoring alignment modifiers (Center, AlignStart/Center/End/Stretch,
// JustifyStart/Center/End, and child AlignSelf) without extra wrapper views.
func ZStack(children ...Node) *View {
	return &View{
		Style:    Style{Display: DisplayOverlay},
		Children: children,
	}
}

// Spacer takes the free space of its enclosing flex container.
func Spacer() *View {
	return &View{Style: Style{FlexGrow: 1}}
}

// StringSource is a static string or a reactive string source accepted by Label.
type StringSource interface {
	string | *Signal[string] | func() string
}

// Label returns a *Text showing v: a static string, a reactive *Signal[string],
// or a reactive func() string.
func Label[V StringSource](v V) *Text {
	switch p := any(&v).(type) {
	case *string:
		return &Text{Content: *p}
	case **Signal[string]:
		if *p == nil {
			return &Text{}
		}
		return &Text{ContentFunc: (*p).Get}
	case *func() string:
		return &Text{ContentFunc: *p}
	}
	return &Text{}
}

// Labelf returns a *Text formatted with fmt.Sprintf semantics, automatically
// subscribing to any *Signal[T], *Memo[T], or zero-argument getter functions in
// args. When no argument is reactive, the string is formatted once into static
// Text.Content. Single-argument %d, %.2f, and %s formats use allocation-lean
// fast paths without reflection or fmt.Sprintf.
func Labelf(format string, args ...any) *Text {
	if len(args) == 0 {
		return &Text{Content: format}
	}
	if len(args) == 1 {
		if t := labelfSingle(format, args[0]); t != nil {
			return t
		}
	}
	type argBinding struct {
		idx int
		get func() any
	}
	var bindings []argBinding
	for i, a := range args {
		if get := reactiveGetter(a); get != nil {
			bindings = append(bindings, argBinding{idx: i, get: get})
		}
	}
	if len(bindings) == 0 {
		return &Text{Content: formatArgs(format, args)}
	}
	resolved := make([]any, len(args))
	copy(resolved, args)
	return &Text{
		ContentFunc: func() string {
			for _, b := range bindings {
				resolved[b.idx] = b.get()
			}
			return formatArgs(format, resolved)
		},
	}
}

// formatArgs calls fmt.Sprintf without a variadic signature so go vet's printf
// analyzer does not treat Labelf as a literal-only printf wrapper (Labelf
// accepts *Signal[T], *Memo[T], and getter functions alongside format verbs).
func formatArgs(format string, args []any) string {
	return fmt.Sprintf(format, args...)
}

// splitSingleVerb splits format around a single occurrence of verb when format
// contains no other '%' directives.
func splitSingleVerb(format, verb string) (prefix, suffix string, ok bool) {
	i := strings.IndexByte(format, '%')
	if i < 0 || !strings.HasPrefix(format[i:], verb) {
		return "", "", false
	}
	rest := format[i+len(verb):]
	if strings.IndexByte(rest, '%') >= 0 {
		return "", "", false
	}
	return format[:i], rest, true
}

func labelfSingle(format string, arg any) *Text {
	if prefix, suffix, ok := splitSingleVerb(format, "%d"); ok {
		switch a := arg.(type) {
		case *Signal[int]:
			if a == nil {
				return &Text{Content: prefix + "0" + suffix}
			}
			return &Text{ContentFunc: func() string { return formatIntParts(prefix, a.Get(), suffix) }}
		case *Memo[int]:
			if a == nil {
				return &Text{Content: prefix + "0" + suffix}
			}
			return &Text{ContentFunc: func() string { return formatIntParts(prefix, a.Get(), suffix) }}
		case func() int:
			if a == nil {
				return &Text{Content: prefix + "0" + suffix}
			}
			return &Text{ContentFunc: func() string { return formatIntParts(prefix, a(), suffix) }}
		case *Signal[int64]:
			if a == nil {
				return &Text{Content: prefix + "0" + suffix}
			}
			return &Text{ContentFunc: func() string { return formatInt64Parts(prefix, a.Get(), suffix) }}
		}
	}
	if prefix, suffix, ok := splitSingleVerb(format, "%.2f"); ok {
		switch a := arg.(type) {
		case *Signal[float64]:
			if a == nil {
				return &Text{Content: prefix + "0.00" + suffix}
			}
			return &Text{ContentFunc: func() string { return formatFloat2Parts(prefix, a.Get(), suffix) }}
		case *Memo[float64]:
			if a == nil {
				return &Text{Content: prefix + "0.00" + suffix}
			}
			return &Text{ContentFunc: func() string { return formatFloat2Parts(prefix, a.Get(), suffix) }}
		case func() float64:
			if a == nil {
				return &Text{Content: prefix + "0.00" + suffix}
			}
			return &Text{ContentFunc: func() string { return formatFloat2Parts(prefix, a(), suffix) }}
		case *Signal[float32]:
			if a == nil {
				return &Text{Content: prefix + "0.00" + suffix}
			}
			return &Text{ContentFunc: func() string { return formatFloat2Parts(prefix, float64(a.Get()), suffix) }}
		}
	}
	if prefix, suffix, ok := splitSingleVerb(format, "%s"); ok {
		switch a := arg.(type) {
		case *Signal[string]:
			if a == nil {
				return &Text{Content: prefix + suffix}
			}
			return &Text{ContentFunc: func() string { return formatStrParts(prefix, a.Get(), suffix) }}
		case *Memo[string]:
			if a == nil {
				return &Text{Content: prefix + suffix}
			}
			return &Text{ContentFunc: func() string { return formatStrParts(prefix, a.Get(), suffix) }}
		case func() string:
			if a == nil {
				return &Text{Content: prefix + suffix}
			}
			return &Text{ContentFunc: func() string { return formatStrParts(prefix, a(), suffix) }}
		}
	}
	return nil
}

func formatIntParts(prefix string, n int, suffix string) string {
	s := strconv.Itoa(n)
	if prefix == "" && suffix == "" {
		return s
	}
	return prefix + s + suffix
}

func formatInt64Parts(prefix string, n int64, suffix string) string {
	s := strconv.FormatInt(n, 10)
	if prefix == "" && suffix == "" {
		return s
	}
	return prefix + s + suffix
}

func formatFloat2Parts(prefix string, f float64, suffix string) string {
	s := strconv.FormatFloat(f, 'f', 2, 64)
	if prefix == "" && suffix == "" {
		return s
	}
	return prefix + s + suffix
}

func formatStrParts(prefix, s, suffix string) string {
	if prefix == "" && suffix == "" {
		return s
	}
	return prefix + s + suffix
}

func reactiveGetter(a any) func() any {
	switch v := a.(type) {
	case reactiveAny:
		if v == nil {
			return nil
		}
		return v.getAny
	case func() string:
		if v == nil {
			return nil
		}
		return func() any { return v() }
	case func() int:
		if v == nil {
			return nil
		}
		return func() any { return v() }
	case func() int64:
		if v == nil {
			return nil
		}
		return func() any { return v() }
	case func() float64:
		if v == nil {
			return nil
		}
		return func() any { return v() }
	case func() float32:
		if v == nil {
			return nil
		}
		return func() any { return v() }
	case func() bool:
		if v == nil {
			return nil
		}
		return func() any { return v() }
	case func() any:
		return v
	}
	return nil
}

func edgesOf(v []Points) Edges {
	switch len(v) {
	case 1:
		return All(v[0])
	case 2:
		return Symmetric(v[0], v[1])
	case 3:
		return Edges{Top: v[0], Right: v[1], Bottom: v[2], Left: v[1]}
	default:
		return Edges{Top: v[0], Right: v[1], Bottom: v[2], Left: v[3]}
	}
}

// elevationShadows maps Shadow(level) (1..4) onto Tailwind's standard
// multi-layer elevation shadows without per-call slice allocations.
var elevationShadows = [...][]BoxShadow{
	nil,
	{{Offset: Point{Y: 1}, Blur: 3, Color: RGBA(0, 0.1)}, {Offset: Point{Y: 1}, Blur: 2, Spread: -1, Color: RGBA(0, 0.1)}},
	{{Offset: Point{Y: 4}, Blur: 6, Spread: -1, Color: RGBA(0, 0.1)}, {Offset: Point{Y: 2}, Blur: 4, Spread: -2, Color: RGBA(0, 0.1)}},
	{{Offset: Point{Y: 10}, Blur: 15, Spread: -3, Color: RGBA(0, 0.1)}, {Offset: Point{Y: 4}, Blur: 6, Spread: -4, Color: RGBA(0, 0.1)}},
	{{Offset: Point{Y: 20}, Blur: 25, Spread: -5, Color: RGBA(0, 0.1)}, {Offset: Point{Y: 8}, Blur: 10, Spread: -6, Color: RGBA(0, 0.1)}},
}

// Pointer-receiver fluent modifiers on *View.

// Add appends non-nil children to v.Children and returns v. Use it on
// multi-line containers to put layout and visual modifiers at the top and
// child trees below, or to append conditional children cleanly.
func (v *View) Add(children ...Node) *View {
	if len(children) == 0 {
		return v
	}
	if len(v.Children) == 0 {
		hasNil := false
		for _, c := range children {
			if c == nil {
				hasNil = true
				break
			}
		}
		if !hasNil {
			v.Children = children
			return v
		}
	}
	for _, c := range children {
		if c != nil {
			v.Children = append(v.Children, c)
		}
	}
	return v
}

// Padding sets padding using CSS shorthand: 1 value sets all sides, 2 values
// set (vertical, horizontal), 3 values set (top, horizontal, bottom), and 4
// values set (top, right, bottom, left).
func (v *View) Padding(p ...Points) *View {
	if len(p) > 0 {
		v.Style.Padding = edgesOf(p)
	}
	return v
}

// PaddingEdges sets padding to e.
func (v *View) PaddingEdges(e Edges) *View {
	v.Style.Padding = e
	return v
}

// Margin sets margin using CSS shorthand (1, 2, 3, or 4 values).
func (v *View) Margin(m ...Points) *View {
	if len(m) > 0 {
		v.Style.Margin = edgesOf(m)
	}
	return v
}

// Gap sets the gap between children.
func (v *View) Gap(pt Points) *View {
	v.Style.Gap = pt
	return v
}

// Width sets an explicit width in points.
func (v *View) Width(pt Points) *View {
	v.Style.Width = Pt(pt)
	return v
}

// Height sets an explicit height in points.
func (v *View) Height(pt Points) *View {
	v.Style.Height = Pt(pt)
	return v
}

// WidthPct sets width as a percentage of the containing box.
func (v *View) WidthPct(pct float32) *View {
	v.Style.Width = Pct(pct)
	return v
}

// HeightPct sets height as a percentage of the containing box.
func (v *View) HeightPct(pct float32) *View {
	v.Style.Height = Pct(pct)
	return v
}

// Size sets both width and height in points.
func (v *View) Size(w, h Points) *View {
	v.Style.Width, v.Style.Height = Pt(w), Pt(h)
	return v
}

// MinWidth sets the minimum width in points.
func (v *View) MinWidth(pt Points) *View {
	v.Style.MinWidth = Pt(pt)
	return v
}

// MinHeight sets the minimum height in points.
func (v *View) MinHeight(pt Points) *View {
	v.Style.MinHeight = Pt(pt)
	return v
}

// MaxWidth sets the maximum width in points.
func (v *View) MaxWidth(pt Points) *View {
	v.Style.MaxWidth = Pt(pt)
	return v
}

// MaxHeight sets the maximum height in points.
func (v *View) MaxHeight(pt Points) *View {
	v.Style.MaxHeight = Pt(pt)
	return v
}

// Fill sets width and height to 100%.
func (v *View) Fill() *View {
	v.Style.Width, v.Style.Height = Pct(100), Pct(100)
	return v
}

// Grow sets FlexGrow to 1 when called with no arguments, or to factor[0].
func (v *View) Grow(factor ...float32) *View {
	if len(factor) == 0 {
		v.Style.FlexGrow = 1
	} else {
		v.Style.FlexGrow = factor[0]
	}
	return v
}

// NoShrink prevents the view from shrinking below its content or basis size.
func (v *View) NoShrink() *View {
	v.Style.FlexShrink = NoShrink
	return v
}

// AlignStart aligns children to the start of the cross axis.
func (v *View) AlignStart() *View {
	v.Style.AlignItems = AlignStart
	return v
}

// AlignCenter centers children along the cross axis.
func (v *View) AlignCenter() *View {
	v.Style.AlignItems = AlignCenter
	return v
}

// AlignEnd aligns children to the end of the cross axis.
func (v *View) AlignEnd() *View {
	v.Style.AlignItems = AlignEnd
	return v
}

// AlignStretch stretches children across the cross axis.
func (v *View) AlignStretch() *View {
	v.Style.AlignItems = AlignStretch
	return v
}

// AlignBaseline aligns children along their text baselines.
func (v *View) AlignBaseline() *View {
	v.Style.AlignItems = AlignBaseline
	return v
}

// JustifyStart aligns children to the start of the main axis.
func (v *View) JustifyStart() *View {
	v.Style.JustifyContent = JustifyStart
	return v
}

// JustifyCenter centers children along the main axis.
func (v *View) JustifyCenter() *View {
	v.Style.JustifyContent = JustifyCenter
	return v
}

// JustifyEnd aligns children to the end of the main axis.
func (v *View) JustifyEnd() *View {
	v.Style.JustifyContent = JustifyEnd
	return v
}

// JustifyBetween distributes space evenly between children along the main axis.
func (v *View) JustifyBetween() *View {
	v.Style.JustifyContent = JustifySpaceBetween
	return v
}

// Center centers children along both axes.
func (v *View) Center() *View {
	v.Style.AlignItems = AlignCenter
	v.Style.JustifyContent = JustifyCenter
	return v
}

// AlignSelf overrides cross-axis alignment for this view inside its parent.
func (v *View) AlignSelf(a Align) *View {
	v.Style.AlignSelf = a
	return v
}

// Wrap allows flex children to wrap onto multiple lines.
func (v *View) Wrap() *View {
	v.Style.Wrap = Wrap
	return v
}

// Bg sets the view's background color from a literal Color, ColorRole, or
// DeferredColor.
func (v *View) Bg(c ColorSource) *View {
	if lit, ok := c.(Color); ok && v.Style.DeferredColors == nil {
		v.Style.Background = lit
		return v
	}
	v.Style.setBgSource(c)
	return v
}

// Rounded sets the view's uniform corner radius in points.
func (v *View) Rounded(r Points) *View {
	v.Style.CornerRadius = r
	return v
}

// RoundedContinuous sets a uniform corner radius with continuous (squircle)
// corner smoothing.
func (v *View) RoundedContinuous(r Points) *View {
	v.Style.CornerRadius = r
	v.Style.BorderCurve = BorderCurveContinuous
	return v
}

// Border sets a uniform border width and color from a literal Color,
// ColorRole, or DeferredColor.
func (v *View) Border(width Points, c ColorSource) *View {
	v.Style.BorderWidth = width
	if lit, ok := c.(Color); ok && v.Style.DeferredColors == nil {
		v.Style.BorderColor = lit
		return v
	}
	v.Style.setBorderColorSource(c)
	return v
}

func (v *View) ensureBorderEdges() {
	if v.Style.Borders == (Edges{}) && v.Style.BorderWidth != 0 {
		v.Style.Borders = All(v.Style.BorderWidth)
	}
}

// BorderTop sets the top border width and color from a literal Color,
// ColorRole, or DeferredColor without overwriting other edges.
func (v *View) BorderTop(width Points, c ColorSource) *View {
	v.ensureBorderEdges()
	v.Style.Borders.Top = width
	if lit, ok := c.(Color); ok && v.Style.DeferredColors == nil {
		v.Style.BorderColors.Top = lit
		return v
	}
	v.Style.setBorderSideSource(borderSideTop, c)
	return v
}

// BorderBottom sets the bottom border width and color from a literal Color,
// ColorRole, or DeferredColor without overwriting other edges.
func (v *View) BorderBottom(width Points, c ColorSource) *View {
	v.ensureBorderEdges()
	v.Style.Borders.Bottom = width
	if lit, ok := c.(Color); ok && v.Style.DeferredColors == nil {
		v.Style.BorderColors.Bottom = lit
		return v
	}
	v.Style.setBorderSideSource(borderSideBottom, c)
	return v
}

// BorderLeft sets the left border width and color from a literal Color,
// ColorRole, or DeferredColor without overwriting other edges.
func (v *View) BorderLeft(width Points, c ColorSource) *View {
	v.ensureBorderEdges()
	v.Style.Borders.Left = width
	if lit, ok := c.(Color); ok && v.Style.DeferredColors == nil {
		v.Style.BorderColors.Left = lit
		return v
	}
	v.Style.setBorderSideSource(borderSideLeft, c)
	return v
}

// BorderRight sets the right border width and color from a literal Color,
// ColorRole, or DeferredColor without overwriting other edges.
func (v *View) BorderRight(width Points, c ColorSource) *View {
	v.ensureBorderEdges()
	v.Style.Borders.Right = width
	if lit, ok := c.(Color); ok && v.Style.DeferredColors == nil {
		v.Style.BorderColors.Right = lit
		return v
	}
	v.Style.setBorderSideSource(borderSideRight, c)
	return v
}

// Shadow applies a standard elevation shadow level (1..4); level <= 0 clears
// shadows.
func (v *View) Shadow(level int) *View {
	if level <= 0 {
		v.Style.Shadows = nil
		return v
	}
	if level >= len(elevationShadows) {
		level = len(elevationShadows) - 1
	}
	v.Style.Shadows = elevationShadows[level]
	return v
}

// Opacity sets the view's opacity (0 to 1).
func (v *View) Opacity(alpha float32) *View {
	v.Style.Opacity = Alpha(alpha)
	return v
}

// Clip clips the view's descendants to its padding box (Overflow: Hidden).
func (v *View) Clip() *View {
	v.Style.Overflow = Hidden
	return v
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

// Hover merges s into the view's Hover state style.
func (v *View) Hover(s Style) *View {
	mergeStateStyle(&v.Style.Hover, s)
	return v
}

// Active merges s into the view's Active (pressed) state style.
func (v *View) Active(s Style) *View {
	mergeStateStyle(&v.Style.Active, s)
	return v
}

// SelectedStyle merges s into the view's Selected state style.
func (v *View) SelectedStyle(s Style) *View {
	mergeStateStyle(&v.Style.Selected, s)
	return v
}

// FocusVisible merges s into the view's FocusVisible state style.
func (v *View) FocusVisible(s Style) *View {
	mergeStateStyle(&v.Style.FocusVisible, s)
	return v
}

// With merges s over the view's Style.
func (v *View) With(s Style) *View {
	v.Style = v.Style.Merge(s)
	return v
}

// WithStyleFunc sets the view's reactive StyleFunc.
func (v *View) WithStyleFunc(fn func() Style) *View {
	v.StyleFunc = fn
	return v
}

// WithClass sets or appends Tailwind classes on the view.
func (v *View) WithClass(c string) *View {
	if v.Class == "" {
		v.Class = c
	} else if c != "" {
		v.Class += " " + c
	}
	return v
}

// WithOnPress sets the view's OnPress handler.
func (v *View) WithOnPress(fn func(PressEvent)) *View {
	v.OnPress = fn
	return v
}

// WithRole sets the view's accessibility Role.
func (v *View) WithRole(r Role) *View {
	v.Role = r
	return v
}

// WithLabel sets the view's accessibility Label.
func (v *View) WithLabel(label string) *View {
	v.Label = label
	return v
}

// WithSelected sets the view's reactive Selected state function.
func (v *View) WithSelected(fn func() bool) *View {
	v.Selected = fn
	return v
}

// WithExpanded sets the view's reactive Expanded state function.
func (v *View) WithExpanded(fn func() bool) *View {
	v.Expanded = fn
	return v
}

// WithTestID sets the view's TestID.
func (v *View) WithTestID(id string) *View {
	v.TestID = id
	return v
}

// Pointer-receiver fluent modifiers on *Text.

// Size sets the text's font size in points.
func (t *Text) Size(pt Points) *Text {
	t.Style.FontSize = pt
	return t
}

// LineHeight sets the text's explicit line height in points.
func (t *Text) LineHeight(pt Points) *Text {
	t.Style.LineHeight = pt
	return t
}

// FontFamily sets the text's font family name.
func (t *Text) FontFamily(name string) *Text {
	t.Style.FontFamily = name
	return t
}

// Padding sets padding on the text using CSS shorthand (1, 2, 3, or 4 values).
func (t *Text) Padding(p ...Points) *Text {
	if len(p) > 0 {
		t.Style.Padding = edgesOf(p)
	}
	return t
}

// Width sets an explicit width in points on the text.
func (t *Text) Width(pt Points) *Text {
	t.Style.Width = Pt(pt)
	return t
}

// Weight sets the text's font weight.
func (t *Text) Weight(w FontWeight) *Text {
	t.Style.FontWeight = w
	return t
}

// Medium sets the text's font weight to FontWeightMedium.
func (t *Text) Medium() *Text {
	t.Style.FontWeight = FontWeightMedium
	return t
}

// Semibold sets the text's font weight to FontWeightSemibold.
func (t *Text) Semibold() *Text {
	t.Style.FontWeight = FontWeightSemibold
	return t
}

// Bold sets the text's font weight to FontWeightBold.
func (t *Text) Bold() *Text {
	t.Style.FontWeight = FontWeightBold
	return t
}

// Color sets the text's color from a literal Color, ColorRole, or
// DeferredColor.
func (t *Text) Color(c ColorSource) *Text {
	if lit, ok := c.(Color); ok && t.Style.DeferredColors == nil {
		t.Style.Color = lit
		return t
	}
	t.Style.setTextColorSource(c)
	return t
}

// Lines limits the text to at most n lines (setting Text.MaxLines).
func (t *Text) Lines(n int) *Text {
	t.MaxLines = n
	return t
}

// AlignCenter centers the text horizontally.
func (t *Text) AlignCenter() *Text {
	t.Style.TextAlign = TextAlignCenter
	return t
}

// AlignEnd aligns the text to the trailing edge.
func (t *Text) AlignEnd() *Text {
	t.Style.TextAlign = TextAlignEnd
	return t
}

// Tabular enables tabular (monospaced) figures on the text.
func (t *Text) Tabular() *Text {
	t.Style.FontVariant |= FontTabularNums
	return t
}

// Grow sets FlexGrow to 1 when called with no arguments, or to factor[0].
func (t *Text) Grow(factor ...float32) *Text {
	if len(factor) == 0 {
		t.Style.FlexGrow = 1
	} else {
		t.Style.FlexGrow = factor[0]
	}
	return t
}

// With merges s over the text's Style.
func (t *Text) With(s Style) *Text {
	t.Style = t.Style.Merge(s)
	return t
}

// WithStyleFunc sets the text's reactive StyleFunc.
func (t *Text) WithStyleFunc(fn func() Style) *Text {
	t.StyleFunc = fn
	return t
}

// WithClass sets or appends Tailwind classes on the text.
func (t *Text) WithClass(c string) *Text {
	if t.Class == "" {
		t.Class = c
	} else if c != "" {
		t.Class += " " + c
	}
	return t
}

// WithOnPress sets the text's OnPress handler.
func (t *Text) WithOnPress(fn func(PressEvent)) *Text {
	t.OnPress = fn
	return t
}

// WithRole sets the text's accessibility Role.
func (t *Text) WithRole(r Role) *Text {
	t.Role = r
	return t
}

// WithTestID sets the text's TestID.
func (t *Text) WithTestID(id string) *Text {
	t.TestID = id
	return t
}
