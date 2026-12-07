package flow

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Palette is a screen's set of semantic colors and measures. Its defaults
// follow the window's theme, so a screen reads in either appearance; a
// caller that wants the look of a control room passes its own.
type Palette struct {
	// Canvas is behind the whole screen, NodeFill the face of a node and
	// NodeBorder its outline.
	Canvas     style.Color
	NodeFill   style.Color
	NodeBorder style.Color
	// Pipe is a dead line, PipeLive one that carries, PipeAlarm one whose
	// tag says the operator must act, and Flow the dash that runs along it.
	Pipe      style.Color
	PipeLive  style.Color
	PipeAlarm style.Color
	Flow      style.Color
	// Grid tiles the canvas when it is not transparent.
	Grid style.Color

	Text      style.Color
	TextMuted style.Color
	Accent    style.Color

	// The state colors, for dots and for a node whose tag says that much.
	StateOn      style.Color
	StateOff     style.Color
	StateWarn    style.Color
	StateAlarm   style.Color
	StateFault   style.Color
	StateUnknown style.Color
	// DotBorder outlines a state dot, so a dark dot shows on a dark face.
	DotBorder style.Color

	// Measures, in the screen's units.
	NodeRadius  float32
	BorderWidth float32
	PipeWidth   float32
	TitleSize   float32
	RowSize     float32
	DotSize     float32
	// Stub is how far a pipe leaves its port before it turns.
	Stub float32
	// Corner is the largest radius a pipe's bend takes.
	Corner float32
	// Arrow is the length of an arrowhead.
	Arrow float32
	// PortSize is the side of the square drawn over a pipe's end when the
	// screen shows where its leads plug in, in the screen's units.
	PortSize float32
	// GridStep and GridLine are the spacing and the weight of a canvas's
	// shading, in the screen's units.
	GridStep float32
	GridLine float32
}

// DefaultPalette takes the theme's colors and adds what a theme has no word
// for: the live line, the flow, the states.
func DefaultPalette(t *ui.Theme) Palette {
	if t == nil {
		t = &ui.Theme{}
	}
	p := Palette{
		Canvas:     t.Background,
		NodeFill:   t.Surface,
		NodeBorder: t.Border,
		Pipe:       t.Border,
		PipeLive:   t.Accent,
		PipeAlarm:  t.Danger,
		Flow:       t.Warning,
		Text:       t.Text,
		TextMuted:  t.TextMuted,
		Accent:     t.Accent,

		StateOn:      t.Success,
		StateWarn:    t.Warning,
		StateAlarm:   t.Danger,
		StateUnknown: t.Border,

		DotBorder: t.Background,

		NodeRadius:  8,
		BorderWidth: 1.5,
		PipeWidth:   4,
		TitleSize:   15,
		RowSize:     13,
		DotSize:     12,
		Stub:        16,
		Corner:      8,
		Arrow:       12,
		PortSize:    9,
		GridStep:    40,
		GridLine:    1,
	}
	p.StateOff = t.TextMuted.Alpha(0.45)
	p.StateFault = t.Danger.Mix(t.Warning, 0.5)
	p.Grid = style.Transparent
	// A lamp sitting on a face as light as the reference screens' is edged
	// dark, which is what makes a red heart read as a heart rather than as
	// a smudge. On a face as dark as the canvas the canvas's own color
	// separates it, since a black edge there would be the face again.
	if luminance(t.Surface) >= 0.5 {
		p.DotBorder = t.Border.Mix(t.Text, 0.7)
	}
	return p
}

// StateColor is the color a state shows in.
func (p Palette) StateColor(s State) style.Color {
	switch s {
	case StateOff:
		return p.StateOff
	case StateOn:
		return p.StateOn
	case StateWarn:
		return p.StateWarn
	case StateAlarm:
		return p.StateAlarm
	case StateFault:
		return p.StateFault
	}
	return p.StateUnknown
}

// Background is the canvas color, with the screen's own override if it has
// one.
func (p Palette) Background(d *Doc) style.Color {
	if d != nil && d.Background != "" {
		if c, ok := parseColor(d.Background); ok {
			return c
		}
	}
	return p.Canvas
}

// nodePaint is a node's look once the palette and its own style are added
// up.
type nodePaint struct {
	Fill, Border, Text  style.Color
	Radius, BorderWidth float32
}

// Node resolves a node's style over the palette, bg being the canvas the
// screen sits on. A group's face stays transparent, so its frame reads as a
// frame rather than a box to click, and a symbol stays line art, so its
// strokes are what show rather than a filled blob of its own outline.
func (p Palette) Node(s Style, shape ShapeKind, bg style.Color) nodePaint {
	n := nodePaint{
		Fill:        p.NodeFill,
		Border:      p.NodeBorder,
		Text:        p.Text,
		Radius:      p.NodeRadius,
		BorderWidth: p.BorderWidth,
	}
	switch shape {
	case ShapeGroup, ShapePath:
		n.Fill = style.Transparent
	}
	if c, ok := parseColor(s.Fill); ok && s.Fill != "" {
		n.Fill = c
	}
	if c, ok := parseColor(s.Border); ok && s.Border != "" {
		n.Border = c
	}
	if c, ok := parseColor(s.Text); ok && s.Text != "" {
		n.Text = c
	}
	if s.Radius > 0 {
		n.Radius = s.Radius
	}
	if s.BorderWidth > 0 {
		n.BorderWidth = s.BorderWidth
	}
	// Text the screen did not name is written on whatever is under it: a
	// node's own face when it has one, the canvas when it has none. The
	// theme's text is meant for the theme's surfaces, and a control room's
	// canvas may be the opposite of them.
	if n.Fill.A == 0 && s.Text == "" && luminance(bg) < 0.5 {
		n.Text = n.Text.Mix(style.Hex("#f8fafc"), 0.9)
	}
	return n
}

// luminance is how bright a color reads, 0 for black and 1 for white: enough
// to tell a canvas an operator can read light text on from one they cannot.
func luminance(c style.Color) float32 {
	return (0.2126*float32(c.R) + 0.7152*float32(c.G) + 0.0722*float32(c.B)) / 255
}

// Row resolves a row's style over the palette and its node's look.
func (p Palette) Row(s Style, node nodePaint) style.Color {
	if c, ok := parseColor(s.Text); ok && s.Text != "" {
		return c
	}
	if c, ok := parseColor(s.Fill); ok && s.Fill != "" {
		return c
	}
	return node.Text
}

// linkPaint is a link's look once resolved, with both its colors so the
// painter can mix them by whether the line is live.
type linkPaint struct {
	Dead, Live, Alarm style.Color
	Width             float32
	Dash              []float32
	Arrows            ArrowMode
}

// Link resolves a link's style over the palette.
func (p Palette) Link(s LinkStyle) linkPaint {
	l := linkPaint{
		Dead:   p.Pipe,
		Live:   p.PipeLive,
		Alarm:  p.PipeAlarm,
		Width:  p.PipeWidth,
		Dash:   s.Dash,
		Arrows: s.Arrows,
	}
	if c, ok := parseColor(s.Color); ok && s.Color != "" {
		l.Dead = c
	}
	if c, ok := parseColor(s.Live); ok && s.Live != "" {
		l.Live = c
	}
	if s.Width > 0 {
		l.Width = s.Width
	}
	return l
}

// parseColor reads "#rgb", "#rgba", "#rrggbb" and "#rrggbbaa", as a
// screen's style fields write them. Unlike ui.Hex it does not panic,
// because the string may come from a config file the app edited.
func parseColor(s string) (style.Color, bool) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if h == "" || len(h)%4 != 0 && len(h) != 3 && len(h) != 6 {
		return style.Color{}, false
	}
	digits := make([]uint8, 0, len(h))
	for i := 0; i < len(h); i++ {
		v, err := strconv.ParseUint(h[i:i+1], 16, 8)
		if err != nil {
			return style.Color{}, false
		}
		digits = append(digits, uint8(v))
	}
	at := func(i int) uint8 { return digits[i]<<4 | digits[i] }
	switch len(digits) {
	case 3:
		return style.RGB(at(0), at(1), at(2)), true
	case 4:
		return style.RGBA(at(0), at(1), at(2), float32(digits[3])/15), true
	case 6:
		return style.RGB(digits[0]<<4|digits[1], digits[2]<<4|digits[3], digits[4]<<4|digits[5]), true
	case 8:
		r := digits[0]<<4 | digits[1]
		g := digits[2]<<4 | digits[3]
		b := digits[4]<<4 | digits[5]
		return style.RGBA(r, g, b, float32(digits[6]<<4|digits[7])/255), true
	}
	return style.Color{}, false
}
