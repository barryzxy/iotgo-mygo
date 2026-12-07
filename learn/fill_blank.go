package learn

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FillBlankOptions word the gap, the check and the verdicts.
type FillBlankOptions struct{ Gap, Check, Right, Wrong string }

// FillBlank checks a typed missing word; cues Success, Error.
func FillBlank(before, after, answer string, text *string, checked *bool, o FillBlankOptions) ui.Element {
	c := ui.Current()
	if text == nil || checked == nil || strings.TrimSpace(answer) == "" || strings.TrimSpace(before+after) == "" {
		panic(fmt.Sprintf("learn: FillBlank %q needs an answer, words around it and a text", answer))
	}
	def(&o.Gap, "Missing word")
	def(&o.Check, "Check")
	def(&o.Right, "Correct")
	def(&o.Wrong, "The answer is %s")
	t := c.Theme()
	good := strings.EqualFold(strings.TrimSpace(*text), strings.TrimSpace(answer))
	ink := s.Palette.Accent
	if *checked {
		ink = s.Palette.Danger
		if good {
			ink = s.Palette.Success
		}
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	check := func() {
		good := strings.EqualFold(strings.TrimSpace(*text), strings.TrimSpace(answer))
		*checked = true
		root.SetChanged()
		if good {
			sound.Play(sound.Success)
		} else {
			sound.Play(sound.Error)
		}
		kit.Log("FillBlank", "checked", "right", good, "runes", utf8.RuneCountInString(*text))
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		line := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1)), s.Align(s.Center))
		line.Children(func() {
			for _, w := range strings.Fields(before) {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(w).Style(s.FontSize(t.Rem(0.95)), s.NoShrink(true))
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("gap")
			// TODO(mygo 1.0): .Width(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .BorderWidth(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			gap := ui.Box().Style(s.Width(t.Space(30)), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius), s.BorderWidth(0, 0, t.Space(0.5), 0))
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			gap.BorderColor(gap.AnimateColor("line", t.Border.Mix(ink, unit(*checked || gap.FocusWithin())), ui.Snappy))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			gap.Background(gap.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.6).Mix(ink.Alpha(0.1), unit(*checked)), ui.Snappy))
			gap.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(t.Text.Mix(ink, unit(*checked))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				in := ui.TextInputBase(text).Placeholder("…").Label(o.Gap).Style(s.FontSize(t.Rem(0.95)), s.Width(s.Fill), s.MinWidth(0), s.TextColor(t.Text.Mix(ink, unit(*checked))))
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if in.Changed() {
					*checked = false
					root.SetChanged()
				}
				// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
				if in.Submitted() && strings.TrimSpace(*text) != "" && !*checked {
					check()
				}
			})
			for _, w := range strings.Fields(after) {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(w).Style(s.FontSize(t.Rem(0.95)), s.NoShrink(true))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			c.Key(*checked)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *checked {
				mark, word := "circle-x", fmt.Sprintf(o.Wrong, answer)
				if good {
					mark, word = "circle-check", o.Right
				}
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				note := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(ink))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(note, s.Transform{Y: t.Space(1)}, 0).Children(func() {
					glyph(mark, 16)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(word).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				})
			} else {
				ui.Box().Style(s.Grow(1))
			}
			c.Key("check")
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(o.Check).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)).
				Disabled(*checked || strings.TrimSpace(*text) == ""))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Background(b.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(b.Hovered())), ui.Snappy)).TextColor(s.Palette.AccentText)
			b.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Check).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if b.Clicked() && !*checked && strings.TrimSpace(*text) != "" {
				check()
			}
		})
	})
	return root
}
