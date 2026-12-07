package input

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ListFieldOptions tune a ListField.
type ListFieldOptions struct {
	// Add and Item are caller copy.
	Add, Item string
}

// ListField edits rows of strings with add and remove.
func ListField(label string, items *[]string, o ListFieldOptions) ui.Element {
	c := ui.Current()
	if items == nil {
		panic("input: ListField needs items")
	}
	if o.Add == "" {
		o.Add = "Add item"
	}
	if o.Item == "" {
		o.Item = "Item"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		// revised counts a row added or dropped; the rows are remade from it, since
		// a slice of strings is not something a signal can hold.
		revised := ui.NewSignal[int](0)
		ui.Dynamic(func() {
			revised.Get()
			for i := range *items {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true})).Key(i)
				row.Children(func() {
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					in := ui.TextInput(ptrString(&(*items)[i])).Placeholder(o.Item).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
					wireChanged(root, in, nil)
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					remove := ui.ButtonBase().Label("Remove "+o.Item).Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
					kit.Press(remove).Children(func() { ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
					kit.Click(remove, sound.Delete, func() {
						*items = append((*items)[:i], (*items)[i+1:]...)
						revised.Set(revised.Peek() + 1)
						root.SetChanged()
						kit.Log("ListField", "removed", "count", len(*items))
					})
				})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		add := ui.ButtonBase().Label(o.Add).Style(s.Gap(t.Space(1)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		kit.Press(add).Children(func() {
			ui.Icon(icon.Must("plus")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(o.Add)
		})
		kit.Click(add, sound.Pop, func() {
			*items = append(*items, "")
			revised.Set(revised.Peek() + 1)
			root.SetChanged()
			kit.Log("ListField", "added", "count", len(*items))
		})
	})
}
