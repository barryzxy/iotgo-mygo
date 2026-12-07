package learn

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HintRevealOptions word the card and its button.
type HintRevealOptions struct{ Title, Ask, Note string }

// HintReveal keeps a hint hidden until asked; cue Open.
func HintReveal(hint string, shown *bool, o HintRevealOptions) ui.Element {
	c := ui.Current()
	if shown == nil || strings.TrimSpace(hint) == "" {
		panic(fmt.Sprintf("learn: HintReveal %q needs a hint and a state", hint))
	}
	def(&o.Title, "Hint")
	def(&o.Ask, "Show hint")
	def(&o.Note, "Try once more before you look.")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			bulb := tile("lightbulb", s.Palette.Warning, t.Space(9))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			bulb.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Warning.Alpha(0.12).Mix(s.Palette.Warning.Alpha(0.28), unit(*shown)) }, ui.Snappy).Get))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		})
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(*shown)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *shown {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			body := ui.Text(hint).Style(s.FontSize(t.Rem(0.88)), s.Width(s.Fill))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(body, s.Transform{Y: t.Space(2)}, 0)
			return
		}
		// Hidden lines stand in for the hint.
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		lines := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
		lines.Children(func() {
			for i, w := range []float32{1, 0.82, 0.55} {
				row := ui.Row().Style(s.Width(s.Fill))
				kit.Stagger(lines, row, i).Children(func() {
					// TODO(mygo 1.0): .Grow(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Height(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(t.SurfaceHover.Mix(t.Border, 0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Grow(w), s.Basis(0), s.Height(t.Space(2.5)), s.Radius(999), s.Background(t.SurfaceHover.Mix(t.Border, 0.3)))
					// TODO(mygo 1.0): .Grow(1 - w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Grow(1-w), s.Basis(0))
				})
			}
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.Wrap(true))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(o.Ask).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true)))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(b.Hovered())) }, ui.Snappy).Get))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("eye", 14)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Ask).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		b.OnClick(func() {
			if !*shown {
				*shown = true
				root.SetChanged()
				sound.Play(sound.Open)
				kit.Log("HintReveal", "revealed")
			}
		})
	})
	return root
}
