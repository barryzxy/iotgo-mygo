package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Channel is one row of a ChannelList.
type Channel struct {
	Name   string
	Unread int
}

// ChannelList shows "#" channels with unread dots.
func ChannelList(label string, channels []Channel, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(channels) == 0 || selected == nil || *selected < -1 || *selected >= len(channels) {
		panic(fmt.Sprintf("chat: ChannelList %q needs a label, channels and a choice or -1", label))
	}
	for _, ch := range channels {
		if ch.Name == "" || ch.Unread < 0 {
			panic(fmt.Sprintf("chat: ChannelList %q channels need a name and a count", label))
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		for i, ch := range channels {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			on := i == *selected
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(ch.Name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)).Checked(on))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(b, s.Transform{Y: t.Space(1.5)}, time.Duration(i)*30*time.Millisecond)
			bg := s.Palette.SurfaceHover.Alpha(unit(b.Hovered()))
			if on {
				bg = s.Palette.Accent.Alpha(0.1)
			}
			fg := s.Palette.Text
			if on {
				fg = s.Palette.Accent
			}
			b.Background(b.AnimateColor(fmt.Sprint("bg.", i), bg, ui.Snappy)).TextColor(b.AnimateColor(fmt.Sprint("fg.", i), fg, ui.Snappy)).
				Children(func() {
					ui.Icon(icon.Must("hash")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.TextMuted))
					ui.Text(ch.Name).Style(s.Grow(1), s.SingleLine(true))
					if ch.Unread > 0 {
						dot := ui.Box().Size(t.Space(2), t.Space(2)).Style(s.Radius(999), s.Background(s.Palette.Accent))
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(dot, s.Transform{Scale: 0.5}, 0)
					}
				})
			if b.Clicked() && !on {
				*selected = i
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("ChannelList", "selected", "index", i)
			}
		}
	})
}
