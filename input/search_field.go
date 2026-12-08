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
//
// 指针版在这里把 *string 镜像成信号，控件读的是那份镜像；调用方若还要自己盯着
// 输入内容（比如边打边过滤），那它得和控件读同一个信号——同一指针镜像两次会各回灌
// 各的，谁也看不见对方的写入，那种调用方该直接用 ui.SearchField(*Signal[string])。
func SearchField(value *string, o SearchFieldOptions) ui.Element {
	if value == nil {
		panic("input: SearchField needs a value")
	}
	return searchField(ptrString(value), o)
}

func searchField(sig_value *ui.Signal[string], o SearchFieldOptions) ui.Element {
	c := ui.Current()
	if o.Placeholder == "" {
		o.Placeholder = "Search"
	}
	t := ui.Untrack(c.Theme)
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(0, t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
		Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	cleared := ui.NewSignal[bool](false)
	ui.Watch(cleared.Get, func(on, was bool) {
		if !on || on == was {
			return
		}
		cleared.Set(false)
		root.SetChanged()
		sound.Play(sound.Close)
		kit.Log("SearchField", "cleared")
	})
	return root.Children(func() {
		ui.Icon(icon.Must("search")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInputBase(sig_value)
		in.Placeholder(o.Placeholder)
		in.Style(s.Grow(1), s.Padding(t.Space(2), 0))
		in.OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEscape || k.Text() == "" {
				return false
			}
			k.SetText("")
			cleared.Set(true)
			return true
		})
		wireChanged(root, in, nil)
		// the clear button only stands while there is a query to clear
		ui.Show(func() bool { return sig_value.Get() != "" }, func() {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			clear := ui.ButtonBase()
			clear.Key("clear")
			clear.Label("Clear search")
			clear.Style(s.Padding(t.Space(1)), s.TextColor(s.Palette.TextMuted))
			kit.Arrive(kit.Press(clear), s.Transform{Scale: 0.5}, 0).Children(func() {
				ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			})
			kit.Click(clear, sound.Close, func() {
				sig_value.Set("")
				root.SetChanged()
				kit.Log("SearchField", "cleared")
			})
		})
	})
}
