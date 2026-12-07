package home

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Room is one tab; On counts devices switched on.
type Room struct {
	Name, Icon string
	On         int
}

// RoomsOptions word the tabs; On takes the count.
type RoomsOptions struct{ Label, On string }

// Rooms picks a room from a tab strip; cue Select.
func Rooms(rooms []Room, picked *string, o RoomsOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Rooms")
	def(&o.On, "%d on")
	names := make([]string, len(rooms))
	for i, r := range rooms {
		if r.Icon == "" || r.On < 0 {
			panic(fmt.Sprintf("home: Rooms room %q needs an icon and an on count of 0 or more", r.Name))
		}
		names[i] = r.Name
	}
	if len(rooms) == 0 || picked == nil || !slices.Contains(names, *picked) {
		panic(fmt.Sprintf("home: Rooms %q needs rooms and a picked name among them", o.Label))
	}
	unique("Rooms", names)
	t := c.Theme()
	root := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Role(ui.RoleGroup).Label(o.Label)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		strip := ui.Row().Style(s.Gap(t.Space(2)), s.Padding(t.Space(1), 0))
		strip.Children(func() {
			for i, r := range rooms {
				on := r.Name == *picked
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(r.Name))
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(r.Name).Checked(on).Style(s.NoShrink(true), s.Padding(t.Space(2), t.Space(3.5)), s.Radius(999)))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.Border(1, b.AnimateColor("edge", t.Border.Mix(t.Accent, unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(t.Accent, unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				b.TextColor(b.AnimateColor("ink", t.Text.Mix(t.AccentText, unit(on)), ui.Snappy))
				kit.Stagger(strip, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						glyph(r.Icon, 16)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(r.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
						if r.On > 0 {
							c.Key("count")
							// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Background(s.Palette.Background.Alpha(0.2*unit(on)).Mix(t.SurfaceHover, 1-unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Numeric(fmt.Sprintf(o.On, r.On)).Style(s.FontSize(t.Rem(0.66)), s.NoShrink(true), s.Padding(0, t.Space(1.5)), s.Radius(999), s.Background(s.Palette.Background.Alpha(0.2*unit(on)).Mix(t.SurfaceHover, 1-unit(on))))
						}
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*picked = r.Name
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Rooms", "picked", "index", i)
				}
			}
		})
	})
	return root
}
