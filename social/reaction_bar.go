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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, reaction := range *reactions {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(reaction.ID)
			on := reaction.Active
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(reaction.Name).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.NoShrink(true), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999)).Checked(on).Disabled(!on && reaction.Count == math.MaxInt))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			hover := unit(b.Hovered())
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Surface.Mix(t.SurfaceHover, hover).Mix(s.Palette.Accent.Alpha(0.14), unit(on))
			}, ui.Snappy).Get))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return s.Palette.Border.Alpha(0).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
			kit.Stagger(root, b, i).Children(func() {
				c.Key(on)
				mark := glyph(reaction.Icon, 16)
				if on {
					kit.Arrive(mark, s.Transform{Scale: 1.6, Rotate: -15}, 0)
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(number(reaction.Count)).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			b.OnClick(func() {
				if on || reaction.Count < math.MaxInt {
					(*reactions)[i].Active = !on
					if on {
						(*reactions)[i].Count--
					} else {
						(*reactions)[i].Count++
					}
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("ReactionBar", "toggled", "index", i, "count", (*reactions)[i].Count)
				}
			})
		}
	})
	return root
}
