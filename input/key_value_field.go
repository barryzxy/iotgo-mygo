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

// KeyValueRow is one key and value input row.
type KeyValueRow struct{ Key, Value string }

// KeyValueFieldOptions tune a KeyValueField.
type KeyValueFieldOptions struct {
	// Add, Key and Value are caller copy.
	Add, Key, Value string
}

// KeyValueField edits rows of keys and values.
func KeyValueField(rows *[]KeyValueRow, o KeyValueFieldOptions) ui.Element {
	c := ui.Current()
	if rows == nil {
		panic("input: KeyValueField needs rows")
	}
	if o.Add == "" {
		o.Add = "Add row"
	}
	if o.Key == "" {
		o.Key = "Key"
	}
	if o.Value == "" {
		o.Value = "Value"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		removed := false
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i := range *rows {
			if removed {
				break
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true}))
			row.Children(func() {
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep (*rows)[i].Key in a *ui.Signal and pass it
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				key := ui.TextInput(&(*rows)[i].Key).Placeholder(o.Key).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				changed(root, key)
				// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep (*rows)[i].Value in a *ui.Signal and pass it
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				value := ui.TextInput(&(*rows)[i].Value).Placeholder(o.Value).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				changed(root, value)
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				remove := ui.ButtonBase().Label("Remove row").Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
				kit.Press(remove).Children(func() { ui.Icon(icon.Must("x")).Size(theme.IconSizePx, theme.IconSizePx) })
				if kit.Clicked(remove, sound.Delete) {
					*rows = append((*rows)[:i], (*rows)[i+1:]...)
					root.SetChanged()
					kit.Log("KeyValueField", "removed", "count", len(*rows))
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
			*rows = append(*rows, KeyValueRow{})
			root.SetChanged()
			kit.Log("KeyValueField", "added", "count", len(*rows))
		}
	})
}
