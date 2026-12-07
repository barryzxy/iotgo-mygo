package agent

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AgentAvatar is an avatar whose ring pulses while working.
func AgentAvatar(name string, image *ui.Bitmap, working bool) ui.Element {
	c := ui.Current()
	if name == "" {
		panic(fmt.Sprintf("agent: AgentAvatar %q needs a name", name))
	}
	t := c.Theme()
	w := t.Space(0.75)
	// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Padding(t.Space(1.25))).Label(name).Role(ui.RoleImage)
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	on := root.AnimateTo("on", unit(working), ui.Smooth)
	turn, glow := float32(0), float32(0)
	if working {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		turn = 360 * float32(root.Loop("turn", 1600*time.Millisecond, ui.Linear))
		glow = float32(0.5 + 0.5*math.Sin(2*math.Pi*float64(root.Loop("pulse", 1400*time.Millisecond, ui.Linear))))
	}
	root.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)/2-w/2
		var ring, arc ui.Path
		p.StrokePath(ring.Circle(cx, cy, rad), w, t.Border.Mix(s.Palette.Accent.Alpha(0.3+0.4*glow), on))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if on > 0 {
			p.Transform(ui.Rotation(turn).Around(cx, cy), func() { p.StrokePath(arc.Circle(cx, cy, rad).Trim(0, 0.3*on), w, s.Palette.Accent) })
		}
	}))
	return root.Children(func() {
		display.Avatar(name, image)
		badge := ui.Box().Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
			Accent), s.TextColor(s.Palette.
			AccentText), s.BorderWidth(2), s.BorderColor(s.Palette.
			Background)).Style(s.Width(t.Space(4.5)), s.Height(t.Space(4.5)))

		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		badge.Style(s.ScaleX(on), s.ScaleY(on)).Style(ui.LiveOpacity(on)).Children(func() { ui.Icon(icon.Must("sparkles")).Style(s.Width(10), s.Height(10)) })
	})
}
