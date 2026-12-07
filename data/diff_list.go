package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DiffItem is an item and how it changed.
type DiffItem struct {
	Change Change
	Text   string
}

// DiffListOptions tune a DiffList.
type DiffListOptions struct {
	// Added, Removed and Edited name the marks.
	Added, Removed, Edited string
}

// DiffList marks added, removed and changed items.
func DiffList(label string, items []DiffItem, o DiffListOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(items) == 0 {
		panic(fmt.Sprintf("data: DiffList %q needs items", label))
	}
	for _, it := range items {
		if it.Change > ChangeEdited || it.Text == "" {
			panic(fmt.Sprintf("data: DiffList %q items need text and a known change", label))
		}
	}
	def(&o.Added, "Added")
	def(&o.Removed, "Removed")
	def(&o.Edited, "Changed")
	t := c.Theme()
	ink := map[Change]s.Color{ChangeSame: s.Palette.TextMuted, ChangeAdded: s.Palette.Success, ChangeRemoved: s.Palette.Danger, ChangeEdited: s.Palette.Warning}
	mark := map[Change]string{ChangeAdded: "+", ChangeRemoved: "−", ChangeEdited: "~"}
	name := map[Change]string{ChangeAdded: o.Added, ChangeRemoved: o.Removed, ChangeEdited: o.Edited}
	root := frame(label).Role(ui.RoleList)
	return root.Children(func() {
		for i, it := range items {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(ink[it.Change].Alpha(0.1 * unit(it.Change != ChangeSame))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Background(ink[it.Change].Alpha(0.1*unit(it.Change != ChangeSame))))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{X: t.Space(-2)}, time.Duration(i)*30*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .TextColor(ink[it.Change]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(mark[it.Change]).Style(s.FontWeight(s.Bold), s.TextColor(ink[it.Change]), s.Width(t.Space(4)), s.NoShrink(true)).Label(name[it.Change])
				text := ui.Text(it.Text).Style(s.Grow(1))
				if it.Change == ChangeRemoved {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
					text.Strikethrough().TextColor(s.Palette.TextMuted)
				}
			})
		}
	})
}
