package code

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EnvVar is one environment variable.
type EnvVar struct {
	Key, Value string
}

// EnvOptions are the copy knobs of Env.
type EnvOptions struct {
	Show, Hide, Empty string
}

// mask hides a value without telling its length.
const mask = "••••••••"

// Env shows KEY=value rows, values masked until shown; cue Toggle.
func Env(label string, vars []EnvVar, shown *bool, o EnvOptions) ui.Element {
	c := ui.Current()
	if label == "" || shown == nil {
		panic(fmt.Sprintf("code: Env %q needs a label and a bound toggle", label))
	}
	seen := map[string]bool{}
	for _, v := range vars {
		if v.Key == "" || seen[v.Key] {
			panic(fmt.Sprintf("code: Env %q needs a unique key in every variable", label))
		}
		seen[v.Key] = true
	}
	def(&o.Show, "Show values")
	def(&o.Hide, "Hide values")
	def(&o.Empty, "No variables")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	var toggle ui.Element
	root.Children(func() {
		kit.CardHead("key-round", label, func() {
			name, glyph := o.Show, "eye"
			if *shown {
				name, glyph = o.Hide, "eye-off"
			}
			toggle = round(name, glyph).Size(t.Space(7), t.Space(7))
			toggle.Background(toggle.AnimateColor("on", s.Palette.SurfaceHover.Alpha(unit(toggle.Hovered())).Mix(s.Palette.Accent.Alpha(0.14), unit(*shown)), ui.Snappy))
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).Children(func() {
			if len(vars) == 0 {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)), s.Padding(t.Space(3)), s.AlignSelf(s.Center))
			}
			for i, v := range vars {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(v.Key)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .BorderColor(s.Palette.Border.Alpha(unit(i < len(vars)-1))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.25), t.Space(3)), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(vars)-1))), s.BorderWidth(0, 0, 1, 0))
				kit.Stagger(root, row, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(v.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted("=").Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
					value, ink := v.Value, s.Palette.Text
					if !*shown {
						value, ink = mask, s.Palette.TextMuted
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(ink), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).
						ContentTransition(ui.ContentTransition{})
					lock := ui.Icon(icon.Must("lock")).Size(12, 12).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					lock.Style(ui.LiveOpacity(lock.AnimateTo("hidden", unit(!*shown), ui.Snappy)))
				})
			}
		})
	})
	if toggle.Clicked() {
		*shown = !*shown
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Env", "shown", "on", *shown)
	}
	return root
}
