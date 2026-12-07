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
	// revised counts a row added or dropped; the rows are remade from it, since a
	// slice of rows is not something a signal can hold.
	revised := ui.NewSignal[int](0)
	return root.Children(func() {
		ui.Dynamic(func() {
			revised.Get()
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			for i := range *rows {
				row := ui.Row().Key(i)
				row.Style(s.Width(s.Fill), s.Gap(t.Space(2)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true, Size: true}))
				row.Children(func() {
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					key := ui.TextInput(ptrString(&(*rows)[i].Key))
					key.Placeholder(o.Key)
					key.Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
					wireChanged(root, key, nil)
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					value := ui.TextInput(ptrString(&(*rows)[i].Value))
					value.Placeholder(o.Value)
					value.Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
					wireChanged(root, value, nil)
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					remove := ui.ButtonBase()
					remove.Label("Remove row")
					remove.Style(s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted))
					kit.Press(remove).Children(func() { ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
					kit.Click(remove, sound.Delete, func() {
						*rows = append((*rows)[:i], (*rows)[i+1:]...)
						revised.Set(revised.Peek() + 1)
						root.SetChanged()
						kit.Log("KeyValueField", "removed", "count", len(*rows))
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
			*rows = append(*rows, KeyValueRow{})
			revised.Set(revised.Peek() + 1)
			root.SetChanged()
			kit.Log("KeyValueField", "added", "count", len(*rows))
		})
	})
}
