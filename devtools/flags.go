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
	t := ui.Untrack(c.Theme)
	on := 0
	for _, f := range *flags {
		if f.On {
			on++
		}
	}
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("flag", o.Title, func() { kit.Chip(fmt.Sprintf(o.Count, on, len(*flags)), s.Palette.Accent) })
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, f := range *flags {
				row := kit.Press(ui.ButtonBase().Label(f.Key).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(2)), s.Radius(t.Radius)).
					Role(ui.RoleSwitch).Checked(f.On)).Key(f.Key)
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get())) }, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							ui.Text(f.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							if f.Description != "" {
								kit.Muted(f.Description).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill))
							}
						})
						ui.Column().Style(s.Width(t.Space(16)), s.NoShrink(true), s.Gap(t.Space(0.75)), s.Align(s.End)).Children(func() {
							kit.Numeric(fmt.Sprintf(o.Rollout, f.Rollout)).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
							ink := s.Palette.TextMuted
							if f.On {
								ink = s.Palette.Accent
							}
							meter(float32(f.Rollout)/100, ink).Style(s.Height(t.Space(1)))
						})
						track(f.On, rowHot.Get)
					})
				})
				row.OnClick(func() {
					(*flags)[i].On = !f.On
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("Flags", "toggled", "index", i, "on", !f.On)
				})
			}
		})
	})
	return root
}
