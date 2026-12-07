package chat

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChatSearchOptions tune a ChatSearch.
type ChatSearchOptions struct {
	Placeholder, Empty string
}

// ChatSearch finds messages; a click on one jumps to it.
func ChatSearch(label string, list []Message, query *string, jump *int, o ChatSearchOptions) (root, field ui.Element) {
	c := ui.Current()
	if label == "" || query == nil || jump == nil {
		panic(fmt.Sprintf("chat: ChatSearch %q needs a label, a query and a jump", label))
	}
	messages("ChatSearch", list)
	def(&o.Placeholder, "Search messages")
	def(&o.Empty, "No messages match")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		field = input.SearchField(query, input.SearchFieldOptions{Placeholder: o.Placeholder})
		q := strings.ToLower(strings.TrimSpace(*query))
		if q == "" {
			return
		}
		var hits []int
		for i, m := range list {
			if strings.Contains(strings.ToLower(m.Text), q) {
				hits = append(hits, i)
			}
		}
		if len(hits) == 0 {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(kit.Muted(o.Empty).Padding(t.Space(2)), s.Transform{}, 0)
			return
		}
		// TODO(mygo 1.0): .MaxHeight(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(60)), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Children(func() {
			for n, i := range hits {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				m := list[i]
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(m.Text).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(b, s.Transform{Y: t.Space(1)}, time.Duration(n)*20*time.Millisecond)
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(m.Sender).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.Grow(1), s.SingleLine(true))
						kit.Muted(when(m.At)).FontSize(t.Rem(0.75))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(m.Text).Style(s.SingleLine(true), s.FontSize(t.Rem(0.9)))
				})
				if b.Clicked() {
					*jump = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("ChatSearch", "jumped", "index", i, "hits", len(hits))
				}
			}
		})
	})
	return root, field
}
