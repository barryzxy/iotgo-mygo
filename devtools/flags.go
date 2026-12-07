package devtools

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Flag is one feature flag; Rollout is a percent.
type Flag struct {
	Key, Description string
	On               bool
	Rollout          int
}

// FlagsOptions word the panel; Count and Rollout are formats.
type FlagsOptions struct{ Title, Count, Rollout string }

// Flags toggles feature flags; cue Toggle.
func Flags(flags *[]Flag, o FlagsOptions) ui.Element {
	c := ui.Current()
	if flags == nil || len(*flags) == 0 {
		panic("devtools: Flags needs flags")
	}
	keys := make([]string, len(*flags))
	for i, f := range *flags {
		if f.Rollout < 0 || f.Rollout > 100 {
			panic(fmt.Sprintf("devtools: Flags %q rollout %d is outside 0..100", f.Key, f.Rollout))
		}
		keys[i] = f.Key
	}
	unique("Flags", keys)
	def(&o.Title, "Feature flags")
	def(&o.Count, "%d of %d on")
	def(&o.Rollout, "%d%%")
	t := c.Theme()
	on := 0
	for _, f := range *flags {
		if f.On {
			on++
		}
	}
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("flag", o.Title, func() { kit.Chip(fmt.Sprintf(o.Count, on, len(*flags)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5)))
		list.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, f := range *flags {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(f.Key)
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := kit.Press(ui.ButtonBase().Label(f.Key).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(2)), s.Radius(t.Radius)).
					Role(ui.RoleSwitch).Checked(f.On))
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(f.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							if f.Description != "" {
								kit.Muted(f.Description).FontSize(t.Rem(0.75)).Wrap().FillWidth()
							}
						})
						// TODO(mygo 1.0): .Width(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Width(t.Space(16)), s.NoShrink(true), s.Gap(t.Space(0.75)), s.Align(s.End)).Children(func() {
							kit.Numeric(fmt.Sprintf(o.Rollout, f.Rollout)).FontSize(t.Rem(0.7)).TextColor(s.Palette.TextMuted).Shrink(0)
							ink := s.Palette.TextMuted
							if f.On {
								ink = s.Palette.Accent
							}
							// TODO(mygo 1.0): .Height(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							meter(float32(f.Rollout)/100, ink).Style(s.Height(t.Space(1)))
						})
						track(f.On, row.Hovered())
					})
				})
				if row.Clicked() {
					(*flags)[i].On = !f.On
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("Flags", "toggled", "index", i, "on", !f.On)
				}
			}
		})
	})
	return root
}
