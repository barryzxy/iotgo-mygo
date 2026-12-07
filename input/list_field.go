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
		removed := false
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i := range *items {
			if removed {
				break
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true}))
			row.Children(func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep (*items)[i] in a *ui.Signal and pass it
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				in := ui.TextInput(&(*items)[i]).Placeholder(o.Item).Style(s.Grow(1), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				changed(root, in)
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				remove := ui.ButtonBase().Label("Remove "+o.Item).Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
				kit.Press(remove).Children(func() { ui.Icon(icon.Must("x")).Size(theme.IconSizePx, theme.IconSizePx) })
				if kit.Clicked(remove, sound.Delete) {
					*items = append((*items)[:i], (*items)[i+1:]...)
					root.SetChanged()
					kit.Log("ListField", "removed", "count", len(*items))
					removed = true
				}
			})
		}
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		add := ui.ButtonBase().Label(o.Add).Style(s.Gap(t.Space(1)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		kit.Press(add).Children(func() {
			ui.Icon(icon.Must("plus")).Size(theme.IconSizePx, theme.IconSizePx)
			ui.Text(o.Add)
		})
		if kit.Clicked(add, sound.Pop) {
			*items = append(*items, "")
			root.SetChanged()
			kit.Log("ListField", "added", "count", len(*items))
		}
	})
}
