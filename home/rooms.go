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
	t := ui.Untrack(c.Theme)
	pickedSig := ptr(picked)
	root := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Role(ui.RoleGroup).Label(o.Label)
	root.Children(func() {
		strip := ui.Row().Style(s.Gap(t.Space(2)), s.Padding(t.Space(1), 0))
		strip.Children(func() {
			for i, r := range rooms {
				b := kit.Press(ui.ButtonBase().Label(r.Name).Style(
					s.NoShrink(true), s.Padding(t.Space(2), t.Space(3.5)), s.Radius(999),
				)).Key(strconv.Quote(r.Name))
				b.Checked(func() bool { return pickedSig.Get() == r.Name })
				hover := wireHover(b)
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
					return t.Border.Mix(t.Accent, unit(pickedSig.Get() == r.Name))
				}, ui.Snappy).Get))
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(hover.Get())).Mix(t.Accent, unit(pickedSig.Get() == r.Name))
				}, ui.Snappy).Get))
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
					return t.Text.Mix(t.AccentText, unit(pickedSig.Get() == r.Name))
				}, ui.Snappy).Get))
				kit.Stagger(strip, b, i).Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						glyph(r.Icon, 16)
						ui.Text(r.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
						if r.On > 0 {
							kit.Numeric(fmt.Sprintf(o.On, r.On)).Style(s.FontSize(t.Rem(0.66)), s.NoShrink(true), s.Padding(0, t.Space(1.5)), s.Radius(999),
								s.Background(ui.AnimateColorTo(func() s.Color {
									on := unit(pickedSig.Get() == r.Name)
									return s.Palette.Background.Alpha(0.2*on).Mix(t.SurfaceHover, 1-on)
								}, ui.Snappy).Get)).Key("count")
						}
					})
				})
				b.OnClick(func() {
					if pickedSig.Get() != r.Name {
						pickedSig.Set(r.Name)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Rooms", "picked", "index", i)
					}
				})
			}
		})
	})
	return root
}
