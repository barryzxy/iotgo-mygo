package choice

import (
	"cmp"

	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectOptions tune a Select.
type SelectOptions[T comparable] struct {
	// Items are the choices, never repeated.
	Items []T
	// Text names an item; needed beyond strings.
	Text func(T) string
	// Selected holds the choice.
	Selected *T
	// Width pins the trigger in a growing row.
	Width float32
	// Search filters options as you type.
	Search bool
	// Placeholder fills the empty filter; "Search" when empty.
	Placeholder string
	// Empty shows when nothing matches; "No results" when empty.
	Empty string
	// Changed runs after a new choice.
	Changed func(T)
}

// Select picks one item of any comparable value.
func Select[T comparable](label string, o SelectOptions[T]) ui.Element {
	text := o.Text
	if text == nil {
		var zero T
		if _, ok := any(zero).(string); !ok {
			panic("choice: " + who("Select", label) + " needs Text naming its values")
		}
		text = func(v T) string { return any(v).(string) }
	}
	distinctValues(who("Select", label), o.Items, text)
	if label == "" || o.Selected == nil || !slices.Contains(o.Items, *o.Selected) {
		panic("choice: " + who("Select", label) + " needs a label and a valid selection")
	}
	var root ui.Element
	if o.Search {
		root = typedSelect(label, o, text)
	} else {
		root = listedSelect(label, o, text)
	}
	if kit.Changed(root, sound.Select) && o.Changed != nil {
		o.Changed(*o.Selected)
	}
	return root
}

// listedSelect is a Select whose popup lists every option.
func listedSelect[T comparable](label string, o SelectOptions[T], text func(T) string) ui.Element {
	c := ui.Current()
	sel := ui.SelectBase(o.Selected)
	shown := text(*o.Selected)
	root := trigger(sel.Trigger.Label(label), sel.Open(), o.Width, func() { ui.Text(shown).Style(s.SingleLine(true)) })
	// 框里写着什么就该念什么，而 MyGo 把选中项的原值当作 accValue 念给读
	// 屏（整数 0），所以这里换成给人看的文案。
	root.Value(shown)
	sel.Popup(func(p ui.Element) {
		panel(p)
		optionList(func() {
			for _, option := range o.Items {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(option)
				item := sel.Item(option)
				entry(item, text(option), option == *o.Selected, item.Highlighted())
			}
		})
	})
	return root
}

// typedSelect is a Select whose popup filters as you type.
func typedSelect[T comparable](label string, o SelectOptions[T], text func(T) string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := ui.ButtonBase().Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() bool { return false })
	query := ui.Local(root, "query", func() string { return "" })
	// TODO(mygo 1.0): this handler changes *open, *query, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*open, *query = !*open, ""
	})
	shown := text(*o.Selected)
	// 门面是个 ButtonBase，得自己说清这是个选择框：否则读屏、键盘和按名字
	// 找件的测试都只看到一个按钮，也念不出当前选的是什么。
	root.Role(ui.RolePopUpButton).Expanded(*open).Value(shown)
	trigger(root, *open, o.Width, func() { ui.Text(shown).Style(s.SingleLine(true)) })
	w := root.LayoutBounds().W
	kit.Settle(root, []float32{w}, func() []float32 { return []float32{root.LayoutBounds().W} })
	// 那两句文案不填就取内置值（文档早已这么承诺）：过滤框没有名字就读不出
	// 无障碍名，空结果没有文字就只剩一片空白。
	placeholder, empty := cmp.Or(o.Placeholder, "Search"), cmp.Or(o.Empty, "No results")
	ui.PopoverBase(root, open, func(p ui.Element) {
		// TODO(mygo 1.0): .MinWidth(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		panel(p).Style(s.MinWidth(w), s.Gap(t.Space(1)))
		var matches []T
		q := strings.ToLower(strings.TrimSpace(*query))
		for _, option := range o.Items {
			if strings.Contains(strings.ToLower(text(option)), q) {
				matches = append(matches, option)
			}
		}
		var pick T
		found := false
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2.5)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Icon(icon.Must("search")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("filter")
			in := ui.TextInputBase(query).Placeholder(placeholder).Style(s.Grow(1)).Label(placeholder).AutoFocus()
			// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
			if in.Submitted() && len(matches) > 0 {
				pick, found = matches[0], true
			}
		})
		optionList(func() {
			if len(matches) == 0 {
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				kit.Muted(empty).Style(s.Padding(t.Space(1.5), t.Space(2.5))).Transition(kit.Enter)
			}
			for _, option := range matches {
				c.Key(option)
				item := ui.ButtonBase().Label(text(option)).Style(s.Justify(s.Start))
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				entry(item, text(option), option == *o.Selected, item.Hovered()).Transition(kit.Enter)
				// TODO(mygo 1.0): this handler changes pick, found, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				item.OnClick(func() {
					pick, found = option, true
				})
			}
		})
		if !found {
			return
		}
		*open = false
		if pick != *o.Selected {
			*o.Selected = pick
			root.SetChanged()
		}
	})
	return root
}
