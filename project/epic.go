package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EpicOptions word the epic; Key is an optional issue key.
type EpicOptions struct{ Done, Key string }

// Epic shows an epic with child progress.
func Epic(title string, children []Task, o EpicOptions) ui.Element {
	c := ui.Current()
	if title == "" || len(children) == 0 {
		panic(fmt.Sprintf("project: Epic %q needs a title and children", title))
	}
	ids := make([]string, len(children))
	done := 0
	for i, child := range children {
		validTask("Epic", child)
		ids[i] = child.ID
		if child.Done {
			done++
		}
	}
	unique("Epic", ids)
	def(&o.Done, "%d of %d done")
	t := ui.Untrack(c.Theme)
	share := float64(done) / float64(len(children))
	ink := s.Palette.Accent
	if done == len(children) {
		ink = s.Palette.Success
	}
	root := card()
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
				tile("zap", s.Palette.Warning)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					if o.Key != "" {
						kit.Muted(o.Key).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.SingleLine(true))
					}
					ui.Text(title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill))
				})
				kit.Chip(fmt.Sprintf("%d%%", done*100/len(children)), ink)
			})
			progress(share, ink)
			kit.Numeric(fmt.Sprintf(o.Done, done, len(children))).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted))
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(1.5), t.Space(2), t.Space(1.5)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0))
		list.Children(func() {
			for i, child := range children {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5))).Key(child.ID)
				kit.Stagger(list, row, i).Children(func() {
					status := Todo
					if child.Done {
						status = Done
					}
					name, mark := statusLook(t, status)
					glyph(name, 16).Style(s.TextColor(mark))
					text := ui.Text(child.Title).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					if child.Done {
						text.Style(s.Strikethrough(true), s.TextColor(s.Palette.TextMuted))
					}
					if child.Assignee != "" {
						display.Avatar(child.Assignee, nil).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.FontSize(t.Rem(0.55)))
					}
				})
			}
		})
	})
	return root
}
