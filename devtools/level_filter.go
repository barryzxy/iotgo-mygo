package devtools

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LevelFilterOptions name Debug to Error.
type LevelFilterOptions struct{ Levels [4]string }

// LevelFilter toggles Debug to Error chips with counts; cue Toggle.
func LevelFilter(on *[4]bool, counts [4]int, o LevelFilterOptions) ui.Element {
	c := ui.Current()
	if on == nil {
		panic("devtools: LevelFilter needs state")
	}
	for i, n := range counts {
		if n < 0 {
			panic(fmt.Sprintf("devtools: LevelFilter count %d for level %d is negative", n, i))
		}
	}
	for i, name := range [...]string{"Debug", "Info", "Warn", "Error"} {
		def(&o.Levels[i], name)
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		for i := range 4 {
			ink := levelInk(t, Level(i))
			sel := on[i]
			// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(o.Levels[i]).Style(s.Padding(t.Space(1.25), t.Space(2.5)), s.Radius(999)).Checked(sel))
			b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(ink.Alpha(0.14), unit(sel)), ui.Snappy))
			b.Border(1, b.AnimateColor("line", t.Border.Mix(ink, unit(sel)), ui.Snappy))
			b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(ink, unit(sel)), ui.Snappy))
			kit.Stagger(root, b, i).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					dot := ui.Box().Size(t.Space(2), t.Space(2)).Style(s.Radius(999), s.Background(ink))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					k := dot.AnimateTo("dot", 0.6+0.4*unit(sel), ui.Bouncy)
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					dot.Scale(k, k)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Levels[i]).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
					kit.Numeric(fmt.Sprint(counts[i])).FontSize(t.Rem(0.72)).TextColor(s.Palette.TextMuted).Shrink(0).
						ContentTransition(ui.ContentTransition{Numeric: true})
				})
			})
			if b.Clicked() {
				on[i] = !sel
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("LevelFilter", "toggled", "level", i, "on", !sel)
			}
		}
	})
	return root
}
