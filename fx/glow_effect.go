package fx

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GlowMode 选光晕的运动方式，源自 React 系的 glow 变体。
type GlowMode string

// The halo either turns, swells, drifts hue, flows sideways, or holds.
const (
	GlowRotate  GlowMode = "rotate"
	GlowPulse   GlowMode = "pulse"
	GlowBreathe GlowMode = "breathe"
	GlowShift   GlowMode = "shift"
	GlowFlow    GlowMode = "flow"
	GlowStatic  GlowMode = "static"
)

// GlowEffectOptions 配置 GlowEffect 的那圈光晕。
type GlowEffectOptions struct {
	// Mode 决定光晕怎么动，零值走 GlowRotate。
	Mode GlowMode
	// Colors 是光晕取用的色；少于两条时改用主题信号色。
	Colors []s.Color
	// Blur 是光晕外扩的模糊半径。
	Blur float32
	// Scale 是光晕盒相对内容的放大。
	Scale float32
	// Duration 是一整圈或一次呼吸的周期。
	Duration time.Duration
	// Radius 是光晕盒的圆角。
	Radius float32
	// Opacity 是光晕的峰值不透明度。
	Opacity float32
}

// GlowEffect 给内容包一圈多色流动的柔和光晕。
func GlowEffect(o GlowEffectOptions, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: GlowEffect needs content")
	}
	t := c.Theme()
	o = fillGlow(o, t)
	colors := o.Colors
	if len(colors) < 2 {
		// 默认色走主题信号色而非硬编码 hex，随强调色与明暗一起变。
		colors = palette(t)
	}
	host := ui.Box().Style(s.AlignSelf(s.Start))
	// static 模式不算 phase：e.Loop 会持续要帧，静帧视图不该空转。
	ph, wave := float32(0), float32(0)
	if o.Mode != GlowStatic {
		ph = phase(host, o.Duration)
		wave = float32(0.5 - 0.5*math.Cos(float64(ph)*2*math.Pi))
	}
	host.Children(func() {
		// TODO(mygo 1.0): .Radius(o.Radius + 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		halo := ui.Box().Style(s.Position(s.Absolute), s.Top(-2), s.Right(-2), s.Bottom(-2), s.Left(-2), s.Radius(o.Radius+2)).Blur(o.Blur).PassThrough(true)
		stops := glowStops(colors)
		switch o.Mode {
		case GlowPulse:
			sc := lerp32(0.97, 1.06, wave) * o.Scale
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): .ConicGradient is an attribute now: put s.ConicGradient(…) in the element's Style, given a signal or a function of the state
			halo.Style(ui.GradientFill(ui.ConicGradient{Angle: 45, Stops: stops, Oklab: true})).Style(s.ScaleX(sc), s.ScaleY(sc)).Style(ui.LiveOpacity(lerp32(0.45, 1, wave) * o.Opacity))
		case GlowBreathe:
			sc := lerp32(0.98, 1.04, wave) * o.Scale
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .LinearGradient is an attribute now: put s.LinearGradient(…) in the element's Style, given a signal or a function of the state
			halo.Style(ui.GradientFill(ui.LinearGradient{Angle: 135, Stops: stops, Oklab: true})).Style(s.ScaleX(sc), s.ScaleY(sc)).Style(ui.LiveOpacity(lerp32(0.60, 1, wave) * o.Opacity))
		case GlowShift:
			n := len(colors)
			i := int(ph*float32(n)) % n
			local := fract(ph * float32(n))
			a := colors[i].Mix(colors[(i+1)%n], local)
			b := colors[(i+2)%n].Mix(colors[(i+3)%n], local)
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .LinearGradient is an attribute now: put s.LinearGradient(…) in the element's Style, given a signal or a function of the state
			halo.Style(ui.GradientFill(ui.LinearGradient{From: a, To: b, Angle: 120, Oklab: true})).Style(s.ScaleX(o.Scale), s.ScaleY(o.Scale)).Style(ui.LiveOpacity(o.Opacity))
		case GlowFlow:
			shift := int(ph * float32(len(colors)))
			flow := make([]ui.GradientStop, len(colors))
			for i := range colors {
				flow[i] = at(colors[(i+shift)%len(colors)], float32(i)/float32(max(len(colors)-1, 1)))
			}
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .LinearGradient is an attribute now: put s.LinearGradient(…) in the element's Style, given a signal or a function of the state
			halo.Style(ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: flow, Oklab: true})).Style(s.ScaleX(o.Scale), s.ScaleY(o.Scale)).Style(ui.LiveOpacity(o.Opacity))
		case GlowStatic:
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .LinearGradient is an attribute now: put s.LinearGradient(…) in the element's Style, given a signal or a function of the state
			halo.Style(ui.GradientFill(ui.LinearGradient{Angle: 125, Stops: stops, Oklab: true})).Style(s.ScaleX(o.Scale), s.ScaleY(o.Scale)).Style(ui.LiveOpacity(o.Opacity))
		default: // GlowRotate：转一整圈。
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .ConicGradient is an attribute now: put s.ConicGradient(…) in the element's Style, given a signal or a function of the state
			halo.Style(ui.GradientFill(ui.ConicGradient{Angle: 360 * ph, Stops: stops, Oklab: true})).Style(s.ScaleX(o.Scale), s.ScaleY(o.Scale)).Style(ui.LiveOpacity(o.Opacity))
		}
		ui.Box().Style(s.ZIndex(1), s.Width(s.Percent(100))).Children(content)
	})
	return host
}

// fillGlow 给零值字段兜上可用的默认，圆角跟着主题走。
func fillGlow(o GlowEffectOptions, t *ui.Theme) GlowEffectOptions {
	if o.Mode == "" {
		o.Mode = GlowRotate
	}
	if o.Blur <= 0 {
		o.Blur = 14
	}
	if o.Scale <= 0 {
		o.Scale = 1.02
	}
	if o.Duration <= 0 {
		o.Duration = 4 * time.Second
	}
	if o.Radius <= 0 {
		o.Radius = float32(t.Radius)
	}
	if o.Opacity <= 0 {
		o.Opacity = 0.72
	}
	return o
}

// glowStops 把首色补到末尾，让环形渐变接缝闭合。
func glowStops(colors []s.Color) []ui.GradientStop {
	stops := make([]ui.GradientStop, 0, len(colors)+1)
	for i, col := range append(colors, colors[0]) {
		stops = append(stops, at(col, float32(i)/float32(len(colors))))
	}
	return stops
}

// lerp32 在 a 到 b 之间按 t 线性插值。
func lerp32(a, b, t float32) float32 {
	return a + (b-a)*t
}
