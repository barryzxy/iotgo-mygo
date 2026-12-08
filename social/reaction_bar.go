package social

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Reaction is one reaction and count.
type Reaction struct {
	ID, Name, Icon string
	Count          int
	Active         bool
}

// ReactionBar toggles reactions and counts; cue Pop.
func ReactionBar(reactions *[]Reaction) ui.Element {
	c := ui.Current()
	if reactions == nil || len(*reactions) == 0 {
		panic("social: ReactionBar needs reactions")
	}
	ids := make([]string, len(*reactions))
	for i, reaction := range *reactions {
		if reaction.Name == "" || reaction.Icon == "" || reaction.Count < 0 || reaction.Active && reaction.Count == 0 {
			panic(fmt.Sprintf("social: ReactionBar reaction %q is invalid", reaction.ID))
		}
		ids[i] = reaction.ID
	}
	unique("ReactionBar", ids)
	t := ui.Untrack(c.Theme)
	locale := localeNow()
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for i := range *reactions {
			reaction := &(*reactions)[i]
			// Each chip owns two mirrors of the caller's slice: the tick and the count.
			// Writing a mirror moves the row, and the watch writes the field back.
			active, count := ptrBool(&reaction.Active), ptrInt(&reaction.Count)
			b := kit.Press(ui.ButtonBase().Label(reaction.Name).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.NoShrink(true), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999)).Checked(active).Disabled(func() bool { return !active.Get() && count.Get() == math.MaxInt }))
			hovered := ui.NewSignal(false)
			b.OnHover(hovered.Set)
			hover := func() float32 { return unit(hovered.Get()) }
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Surface.Mix(t.SurfaceHover, hover()).Mix(s.Palette.Accent.Alpha(0.14), unit(active.Get()))
			}, ui.Snappy).Get))
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return s.Palette.Border.Alpha(0).Mix(t.Accent, unit(active.Get())) }, ui.Snappy).Get))
			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(active.Get())) }, ui.Snappy).Get))
			kit.Stagger(root, b, i).Children(func() {
				// Show remounts the branch as the tick flips, replaying the arrival the
				// old c.Key(on) got by tearing the glyph down and building it again.
				ui.Show(active, func() {
					kit.Arrive(glyph(reaction.Icon, 16), s.Transform{Scale: 1.6, Rotate: -15}, 0)
				}, func() {
					glyph(reaction.Icon, 16)
				})
				kit.Numeric(func() string { return grouped(locale, count.Get()) }).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			b.OnClick(func() {
				if active.Get() || count.Get() < math.MaxInt {
					if active.Get() {
						count.Set(count.Get() - 1)
					} else {
						count.Set(count.Get() + 1)
					}
					active.Set(!active.Get())
					sound.Play(sound.Pop)
					kit.Log("ReactionBar", "toggled", "index", i, "count", count.Get())
				}
			})
		}
	})
	return root
}
