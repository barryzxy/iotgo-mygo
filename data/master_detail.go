package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MasterDetailOptions tune a MasterDetail.
type MasterDetailOptions struct {
	// Empty shows while nothing is chosen.
	Empty string
}

// MasterDetail lists items beside the chosen one's detail.
func MasterDetail(label string, items []string, chosen *int, detail func(i int), o MasterDetailOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(items) == 0 || chosen == nil || detail == nil || *chosen < -1 || *chosen >= len(items) {
		panic(fmt.Sprintf("data: MasterDetail %q needs items, a choice or -1, and a detail", label))
	}
	unique("MasterDetail", label, items)
	def(&o.Empty, "Choose an item")
	t := c.Theme()
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(label)
	shown := *chosen
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	fade := ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	return root.Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(t.Space(56)), s.NoShrink(true), s.Padding(t.Space(1)), s.Gap(t.Space(0.5)), s.Background(s.Palette.Surface)).
			Role(ui.RoleList).FocusGroup(ui.Vertical).Children(func() {
			for i, it := range items {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(it)
				on := i == shown
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(it).Style(s.Width(s.Fill), s.Justify(s.Start), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.14), unit(on)), ui.Snappy)).
					Children(func() { ui.Text(it).Style(s.SingleLine(true)) })
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*chosen = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("MasterDetail", "chose", "index", i)
				}
			}
		})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Grow(1), s.Padding(theme.InsetCard.Pad())).Children(func() {
			c.Key(shown)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Transition(fade).Children(func() {
				if shown < 0 {
					kit.Muted(o.Empty)
					return
				}
				detail(shown)
			})
		})
	})
}
