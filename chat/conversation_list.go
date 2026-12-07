package chat

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Conversation is one row of a ConversationList.
type Conversation struct {
	Name, Last string
	At         time.Time
	Unread     int
	Avatar     *ui.Bitmap
}

// ConversationList shows avatar, name, last line, time and unread.
func ConversationList(label string, items []Conversation, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(items) == 0 || selected == nil || *selected < -1 || *selected >= len(items) {
		panic(fmt.Sprintf("chat: ConversationList %q needs a label, items and a choice or -1", label))
	}
	for _, k := range items {
		if k.Name == "" || k.At.IsZero() || k.Unread < 0 {
			panic(fmt.Sprintf("chat: ConversationList %q items need a name, a time and a count", label))
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		for i, k := range items {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			on := i == *selected
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(k.Name).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Checked(on))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(b, s.Transform{Y: t.Space(1.5)}, time.Duration(i)*30*time.Millisecond)
			bg := s.Palette.SurfaceHover.Alpha(unit(b.Hovered()))
			if on {
				bg = s.Palette.Accent.Alpha(0.1)
			}
			b.Background(b.AnimateColor("bg", bg, ui.Snappy)).Children(func() {
				display.Avatar(k.Name, k.Avatar)
				ui.Column().Style(s.Grow(1)).Children(func() {
					ui.Text(k.Name).Style(s.FontWeight(s.Bold), s.SingleLine(true))
					if k.Last != "" {
						kit.Muted(k.Last).SingleLine().FontSize(t.Rem(0.85))
					}
				})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Align(s.End), s.Gap(t.Space(1)), s.NoShrink(true)).Children(func() {
					kit.Muted(when(k.At)).FontSize(t.Rem(0.75))
					if k.Unread > 0 {
						// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MinHeight(t.Space(4.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						pill := ui.Box().Style(s.Padding(0, t.Space(1.5)), s.MinHeight(t.Space(4.5)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
							Accent), s.TextColor(s.Palette.
							AccentText))
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(pill, s.Transform{Scale: 0.6}, 0).Children(func() {
							kit.Numeric(strconv.Itoa(k.Unread)).FontSize(t.Rem(0.75)).Bold()
						})
					}
				})
			})
			if b.Clicked() && !on {
				*selected = i
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("ConversationList", "selected", "index", i)
			}
		}
	})
}
