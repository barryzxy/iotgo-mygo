package chat

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MembersOptions name the two groups.
type MembersOptions struct {
	Online, Offline string
}

// Members lists online and offline groups; a tap picks one.
func Members(label string, online, offline []string, chosen *int, o MembersOptions) ui.Element {
	c := ui.Current()
	total := len(online) + len(offline)
	if label == "" || total == 0 || chosen == nil || *chosen < -1 || *chosen >= total {
		panic(fmt.Sprintf("chat: Members %q needs a label, members and a choice or -1", label))
	}
	for _, n := range online {
		if n == "" {
			panic(fmt.Sprintf("chat: Members %q names must not be empty", label))
		}
	}
	for _, n := range offline {
		if n == "" {
			panic(fmt.Sprintf("chat: Members %q names must not be empty", label))
		}
	}
	def(&o.Online, "Online")
	def(&o.Offline, "Offline")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Role(ui.RoleGroup).Label(label)
	head := func(title string, n int) {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(title+" · "+strconv.Itoa(n)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)), s.Padding(t.Space(1), t.Space(2)))
	}
	row := func(i int, name string, live bool) {
		on := i == *chosen
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		bg := s.Palette.SurfaceHover.Alpha(unit(b.Hovered()))
		if on {
			bg = s.Palette.Accent.Alpha(0.1)
		}
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() {
			dot := s.Palette.TextMuted
			if live {
				dot = s.Palette.Success
			}
			ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Radius(999), s.Background(dot))
			ui.Text(name).Style(s.Grow(1), s.SingleLine(true))
		})
		if !live {
			b.Style(ui.LiveOpacity(0.55))
		}
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		b.OnClick(func() {
			if !on {
				*chosen = i
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Members", "picked", "index", i)
			}
		})
	}
	return root.Children(func() {
		i := 0
		if len(online) > 0 {
			head(o.Online, len(online))
			for _, n := range online {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("on." + n)
				row(i, n, true)
				i++
			}
		}
		if len(offline) > 0 {
			head(o.Offline, len(offline))
			for _, n := range offline {
				c.Key("off." + n)
				row(i, n, false)
				i++
			}
		}
	})
}
