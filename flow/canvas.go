package flow

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Palette 是画面的语义色与度量集。默认跟随窗口 theme，
// 任意外观下可读；要控制室外观的调用方传入自有 Palette。
type Palette struct {
	// Canvas 衬整屏，NodeFill 为节点面，NodeBorder 为轮廓。
	Canvas     style.Color
	NodeFill   style.Color
	NodeBorder style.Color
	// Pipe 为静止线，PipeLive 为载流线，PipeAlarm 为须操作的 tag 线，Flow 为沿线流动的虚线。
	Pipe      style.Color
	PipeLive  style.Color
	PipeAlarm style.Color
	Flow      style.Color
	// Grid 在画布非透明时铺格。
	Grid style.Color

	Text      style.Color
	TextMuted style.Color
	Accent    style.Color

	// 状态色，用于圆点及 tag 报此状态的节点。
	StateOn      style.Color
	StateOff     style.Color
	StateWarn    style.Color
	StateAlarm   style.Color
	StateFault   style.Color
	StateUnknown style.Color
	// DotBorder 勾状态圆点轮廓，使暗点于暗面上可见。
	DotBorder style.Color

	// 度量，单位为画面单位。
	NodeRadius  float32
	BorderWidth float32
	PipeWidth   float32
	TitleSize   float32
	RowSize     float32
	DotSize     float32
	// Stub 为管道离端口后直行距离再拐弯。
	Stub float32
	// Corner 为管道弯折最大半径。
	Corner float32
	// Arrow 为箭头长度。
	Arrow float32
	// PortSize 为画面显示引线插口时在管端所画正方形的边长（画面单位）。
	PortSize float32
	// GridStep、GridLine 为画布底纹间距与线宽（画面单位）。
	GridStep float32
	GridLine float32
}

// DefaultPalette 取 theme 色并补上 theme 无名的：活线、流动、状态。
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
	// 灯坐在与参考屏一样亮的面上时勾暗边，红心才读作心而非污斑。
	// 面暗如画布时用画布色分隔，黑边会与面合一。
	if luminance(t.Surface) >= 0.5 {
		p.DotBorder = t.Border.Mix(t.Text, 0.7)
	}
	return p
}

// StateColor 是状态显示用的颜色。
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

// Background 为画布色，画面自有覆盖时优先用之。
func (p Palette) Background(d *Doc) style.Color {
	if d != nil && d.Background != "" {
		if c, ok := parseColor(d.Background); ok {
			return c
		}
	}
	return p.Canvas
}

// nodePaint 是 palette 与节点样式合并后的节点外观。
type nodePaint struct {
	Fill, Border, Text  style.Color
	Radius, BorderWidth float32
}

// Node 在 palette 上解析节点样式，bg 为画面所依托布。组面保持透明，框读作框而非可点盒；
// 符号保持线稿，显示笔触而非自家轮廓的实心块。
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
	// 画面未命名的文字写在底下：有面用节点面，无面用画布。theme 文字为 theme 面设计，
	// 控制室画布可能与面相反。
	if n.Fill.A == 0 && s.Text == "" && luminance(bg) < 0.5 {
		n.Text = n.Text.Mix(style.Hex("#f8fafc"), 0.9)
	}
	return n
}

// luminance 是颜色主观亮度，0 黑 1 白：足以分辨可读浅字与不可读的画布。
func luminance(c style.Color) float32 {
	return (0.2126*float32(c.R) + 0.7152*float32(c.G) + 0.0722*float32(c.B)) / 255
}

// Row 在 palette 与节点外观上解析行样式。
func (p Palette) Row(s Style, node nodePaint) style.Color {
	if c, ok := parseColor(s.Text); ok && s.Text != "" {
		return c
	}
	if c, ok := parseColor(s.Fill); ok && s.Fill != "" {
		return c
	}
	return node.Text
}

// linkPaint 是解析后的连线外观，含死活色供绘制按是否载流混合。
type linkPaint struct {
	Dead, Live, Alarm style.Color
	Width             float32
	Dash              []float32
	Arrows            ArrowMode
}

// Link 在 palette 上解析连线样式。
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

// parseColor 读取 style 字段所写的 "#rgb"、"#rgba"、"#rrggbb"、"#rrggbbaa"。
// 不像 ui.Hex 不 panic，字符串可能来自应用编辑的配置文件。
func parseColor(s string) (out style.Color, ok bool) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if h == "" || len(h)%4 != 0 && len(h) != 3 && len(h) != 6 {
		return
	}
	digits := make([]uint8, 0, len(h))
	for i := 0; i < len(h); i++ {
		v, err := strconv.ParseUint(h[i:i+1], 16, 8)
		if err != nil {
			return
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
	return
}
