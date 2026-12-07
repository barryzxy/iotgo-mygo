package learn

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Said is a true-or-false answer.
type Said int

const (
	Unsaid Said = iota
	SaidTrue
	SaidFalse
)

// TrueFalseOptions word the two buttons, verdicts and why.
type TrueFalseOptions struct{ True, False, Right, Wrong, Explain string }

// TrueFalse answers a statement once; cues Success, Error.
func TrueFalse(statement string, truth bool, said *Said, o TrueFalseOptions) ui.Element {
	c := ui.Current()
	if said == nil || strings.TrimSpace(statement) == "" || *said < Unsaid || *said > SaidFalse {
		panic(fmt.Sprintf("learn: TrueFalse %q needs a statement and an answer state", statement))
	}
	def(&o.True, "True")
	def(&o.False, "False")
	def(&o.Right, "Correct")
	def(&o.Wrong, "Not quite")
	t := c.Theme()
	answer := SaidFalse
	if truth {
		answer = SaidTrue
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Start)).Children(func() {
			tile("message-circle-question", style.Palette.Accent, t.Space(9))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(statement).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0))
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			for _, s := range []Said{SaidTrue, SaidFalse} {
				label, mark := o.True, "check"
				if s == SaidFalse {
					label, mark = o.False, "x"
				}
				on := *said == s
				ink := style.Palette.Accent
				switch {
				case *said != Unsaid && s == answer:
					ink = style.Palette.Success
				case on:
					ink = style.Palette.Danger
				}
				lit := *said != Unsaid && (on || s == answer)
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(s)
				// TODO(mygo 1.0): .Height(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(label).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(t.Space(16)), style.Direction(style.Vertical), style.Align(style.Center), style.Justify(style.Center), style.Gap(t.Space(1)), style.Radius(t.Radius*1.2)).Checked(on).Disabled(*said != Unsaid))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(0.6).Mix(t.SurfaceHover, unit(b.Hovered())).Mix(ink.Alpha(0.14), unit(lit)), ui.Snappy))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Border(1, b.AnimateColor("line", t.Border.Mix(ink, unit(lit)), ui.Snappy))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				b.TextColor(b.AnimateColor("ink", t.Text.Mix(ink, unit(lit)), ui.Snappy))
				b.Children(func() {
					g := glyph(mark, 22)
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					k := g.AnimateTo("pop", 1+0.2*unit(on), ui.Bouncy)
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					g.Scale(k, k)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(label).Style(style.FontSize(t.Rem(0.88)), style.FontWeight(style.Bold), style.MaxWidth(t.Space(30)), style.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && *said == Unsaid {
					*said = s
					root.SetChanged()
					if s == answer {
						sound.Play(sound.Success)
					} else {
						sound.Play(sound.Error)
					}
					kit.Log("TrueFalse", "answered", "right", s == answer)
				}
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *said != Unsaid {
			ink, mark, word := style.Palette.Danger, "circle-x", o.Wrong
			if *said == answer {
				ink, mark, word = style.Palette.Success, "circle-check", o.Right
			}
			c.Key("verdict")
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(ink.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			note := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(2.5), t.Space(3)), style.Radius(t.Radius), style.Background(ink.Alpha(0.1)))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(note, style.Transform{Y: t.Space(1.5)}, 0).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center), style.TextColor(ink)).Children(func() {
					glyph(mark, 16)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(word).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.MinWidth(0), style.SingleLine(true))
				})
				if o.Explain != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.TextMuted, 0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Explain).Style(style.FontSize(t.Rem(0.78)), style.TextColor(t.Text.Mix(t.TextMuted, 0.3)), style.Width(style.Fill))
				}
			})
		}
	})
	return root
}
