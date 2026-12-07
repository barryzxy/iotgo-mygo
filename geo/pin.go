package geo

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PinOptions tint the pin: accent, good, warning, bad.
type PinOptions struct{ Tint int }

// Pin is a map pin that drops again; cue Drop.
func Pin(label string, o PinOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(label) == "" || o.Tint < 0 || o.Tint > 3 {
		panic(fmt.Sprintf("geo: Pin %q needs a label and tint 0 to 3", label))
	}
	t := c.Theme()
	ink := [4]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}[o.Tint]
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(t.Space(0.5)), s.Padding(t.Space(1)), s.Radius(t.Radius)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	drops := ui.Local(b, "drops", func() int { return 0 })
	// TODO(mygo 1.0): this handler changes *drops, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		*drops++
		sound.Play(sound.Drop)
		kit.Log("Pin", "dropped", "drops", *drops)
	})
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy))
	return b.Children(func() {
		// Each drop rekeys the drawing, replaying the fall.
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(*drops)
		box := ui.Box().Size(t.Space(10), t.Space(16)).Style(s.NoShrink(true))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		lift := box.Keyframes("drop", []ui.Keyframe{
			{Value: t.Space(8)},
			{At: 300 * time.Millisecond, Value: 0, Ease: ui.EaseIn},
			{At: 380 * time.Millisecond, Value: t.Space(1.5), Ease: ui.EaseOut},
			{At: 460 * time.Millisecond, Value: 0, Ease: ui.EaseIn},
		})
		box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			size := t.Space(4)
			tip := r.Y + r.H - size*0.5
			shadow := float32(1) - min(1, lift/t.Space(8))*0.7
			var under ui.Path
			p.FillPath(under.Circle(r.X+r.W/2, tip, size*0.45*shadow), s.Palette.Text.Alpha(0.18*shadow))
			pin(p, r.X+r.W/2, tip-lift, size, ink, s.Palette.Background)
		}))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
	})
}
