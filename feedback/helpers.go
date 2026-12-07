// Package feedback holds alerts, progress, loaders and states.
package feedback

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var quick = ui.Animation{Duration: 120 * time.Millisecond}

var (
	collapse = s.Of(
		s.Exit(s.Collapse(true)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Size: true}),
	)
	fadeExit = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true}),
	)
	toastMotion = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}),
		s.Exit(s.Translate(40, 0)),
	)
	rowMotion = s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Size: true}),
		s.Exit(s.Collapse(true)),
	)
)

func slideMotion(y float32) s.Attr {
	return s.Of(
		s.Enter(s.Translate(0, y)),
		s.Exit(s.Translate(0, -y)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}),
	)
}

func exitY(y float32) s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Pose: true}),
		s.Exit(s.Translate(0, y)),
	)
}

func exitX(x float32) s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}),
		s.Exit(s.Translate(x, 0)),
	)
}

func exitScale(scale float32) s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Pose: true}),
		s.Exit(s.Scale(scale)),
	)
}

// look is a tone's color and Lucide icon.
func look(t *ui.Theme, tone Tone) (s.Color, string) {
	switch tone {
	case ToneInfo:
		return t.Accent, "info"
	case ToneSuccess:
		return t.Success, "circle-check"
	case ToneWarning:
		return t.Warning, "triangle-alert"
	case ToneDanger:
		return t.Danger, "circle-x"
	}
	panic("feedback: unknown tone")
}

// unit converts on to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// fraction panics unless v is within 0 and 1.
func fraction(component string, v float64) float32 {
	if !(v >= 0 && v <= 1) {
		panic("feedback: " + component + " needs a value from 0 to 1")
	}
	return float32(v)
}

// button is a quiet action button that presses in.
func button(label string, primary bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Label(label).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius))
	if primary {
		b.Style(
			s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
			s.Hover(s.Background(s.Palette.AccentHover), s.TextColor(s.Palette.AccentText)),
			s.Pressed(s.Background(s.Palette.AccentPressed), s.TextColor(s.Palette.AccentText)),
		)
	} else {
		b.Style(
			s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Pressed(s.Background(s.Palette.SurfacePressed)),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		)
	}
	return kit.Press(b).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}

// closer is a small cross button.
func closer(label string) ui.Element { return cross(ui.ButtonBase().Label(label)) }

// cross styles b as a small cross button.
func cross(b ui.Element) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b.Style(s.Width(t.Space(7)), s.Height(t.Space(7)), s.Radius(t.Radius), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.Text.Alpha(0.08))))
	return kit.Press(b).Children(func() { ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
}

// sheen paints a skeleton block with a band sweeping by.
func sheen(e ui.Element, radius float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	base := s.Palette.Text.Alpha(0.07)
	shine := s.Palette.Text.Alpha(0.13)
	return e.Role(ui.RoleNone).Draw(func(p *ui.Painter, r ui.Rect) {
		p.AnimationFrame()
		w, view := t.Space(60), p.Visible()
		phase := float32(p.Now().UnixMilli()%1600) / 1600
		x := view.X - w + (view.W+2*w)*phase
		p.Fill(r, base, radius)
		p.Clip(r, radius, func() {
			p.FillGradient(ui.Rect{X: x, Y: r.Y, W: w, H: r.H},
				ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{{Color: base, At: 0}, {Color: shine, At: 0.5}, {Color: base, At: 1}}}, 0)
		})
	})
}

// polar is the point at angle degrees clockwise from right.
func polar(cx, cy, r float32, deg float64) (float32, float32) {
	a := deg * math.Pi / 180
	return cx + r*float32(math.Cos(a)), cy + r*float32(math.Sin(a))
}
