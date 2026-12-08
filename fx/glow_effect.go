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
	t := ui.Untrack(c.Theme)
	o = fillGlow(o, t)
	colors := o.Colors
	if len(colors) < 2 {
		// 默认色走主题信号色而非硬编码 hex，随强调色与明暗一起变。
		colors = palette(t)
	}
	host := ui.Box().Style(s.AlignSelf(s.Start))
	// static 模式不建 loop：1.0 的 loop 只要组件活着就逐帧要帧，静帧光晕不该空转。
	// 其余模式建一次动画值，交给下面的 s.Dynamic 逐帧跟随——组件体只运行一次，
	// 在体里算不出「当帧」的相位。
	var loop *ui.Animated
	if o.Mode != GlowStatic {
		loop = spin(o.Duration)
	}
	// phase 读动画值，只该在绑定里调用；走到 nil 的只有 static，而它不读相位。
	phase := func() float32 {
		if loop == nil {
			return 0
		}
		return loop.Get()
	}
	host.Children(func() {
		halo := ui.Box().Style(s.Position(s.Absolute), s.Top(-2), s.Right(-2), s.Bottom(-2), s.Left(-2), s.Radius(o.Radius+2)).Blur(o.Blur).PassThrough(true)
		stops := glowStops(colors)
		switch o.Mode {
		case GlowPulse:
			halo.Style(ui.GradientFill(ui.ConicGradient{Angle: 45, Stops: stops, Oklab: true})).Style(s.Dynamic(func() s.Attr {
				wave := float32(0.5 - 0.5*math.Cos(float64(phase())*2*math.Pi))
				sc := lerp32(0.97, 1.06, wave) * o.Scale
				return s.Of(s.ScaleX(sc), s.ScaleY(sc), s.Opacity(lerp32(0.45, 1, wave)*o.Opacity))
			}))
		case GlowBreathe:
			halo.Style(ui.GradientFill(ui.LinearGradient{Angle: 135, Stops: stops, Oklab: true})).Style(s.Dynamic(func() s.Attr {
				wave := float32(0.5 - 0.5*math.Cos(float64(phase())*2*math.Pi))
				sc := lerp32(0.98, 1.04, wave) * o.Scale
				return s.Of(s.ScaleX(sc), s.ScaleY(sc), s.Opacity(lerp32(0.60, 1, wave)*o.Opacity))
			}))
		case GlowShift:
			halo.Style(s.Dynamic(func() s.Attr {
				n := len(colors)
				ph := phase()
				i := int(ph*float32(n)) % n
				local := fract(ph * float32(n))
				a := colors[i].Mix(colors[(i+1)%n], local)
				b := colors[(i+2)%n].Mix(colors[(i+3)%n], local)
				return s.Of(ui.GradientFill(ui.LinearGradient{From: a, To: b, Angle: 120, Oklab: true}),
					s.ScaleX(o.Scale), s.ScaleY(o.Scale), s.Opacity(o.Opacity))
			}))
		case GlowFlow:
			halo.Style(s.Dynamic(func() s.Attr {
				shift := int(phase() * float32(len(colors)))
				flow := make([]ui.GradientStop, len(colors))
				for i := range colors {
					flow[i] = at(colors[(i+shift)%len(colors)], float32(i)/float32(max(len(colors)-1, 1)))
				}
				return s.Of(ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: flow, Oklab: true}),
					s.ScaleX(o.Scale), s.ScaleY(o.Scale), s.Opacity(o.Opacity))
			}))
		case GlowStatic:
			halo.Style(ui.GradientFill(ui.LinearGradient{Angle: 125, Stops: stops, Oklab: true})).Style(s.ScaleX(o.Scale), s.ScaleY(o.Scale), s.Opacity(o.Opacity))
		default: // GlowRotate：转一整圈。
			halo.Style(s.Dynamic(func() s.Attr {
				return s.Of(ui.GradientFill(ui.ConicGradient{Angle: 360 * phase(), Stops: stops, Oklab: true}),
					s.ScaleX(o.Scale), s.ScaleY(o.Scale), s.Opacity(o.Opacity))
			}))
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
