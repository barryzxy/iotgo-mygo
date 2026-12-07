package input

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SearchFieldOptions tune a SearchField.
type SearchFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// SearchField has a search icon, clear button and Escape clearing.
func SearchField(value *string, o SearchFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: SearchField needs a value")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(0, t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
		Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	cleared := ui.Local(root, "cleared", func() bool { return false })
	return root.Children(func() {
		ui.Icon(icon.Must("search")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInputBase(value).Placeholder(o.Placeholder).Style(s.Grow(1), s.Padding(t.Space(2), 0))
		in.OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEscape || k.Text() == "" {
				return false
			}
			k.SetText("")
			*cleared = true
			return true
		})
		if *cleared {
			*cleared = false
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("SearchField", "cleared")
		}
		changed(root, in)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *value != "" {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			clear := ui.ButtonBase().Key("clear").Label("Clear search").Style(s.Padding(t.Space(1)), s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(kit.Press(clear), s.Transform{Scale: 0.5}, 0).Children(func() {
				ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			})
			kit.Click(clear, sound.Close, func() {
				*value = ""
				root.SetChanged()
				kit.Log("SearchField", "cleared")
			})
		}
	})
}
