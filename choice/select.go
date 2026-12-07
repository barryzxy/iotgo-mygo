package choice

import (
	"cmp"

	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
func Select[T comparable](c *ui.Context, label string, o SelectOptions[T]) ui.Element {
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
		root = typedSelect(c, label, o, text)
	} else {
		root = listedSelect(c, label, o, text)
	}
	if kit.Changed(root, sound.Select) && o.Changed != nil {
		o.Changed(*o.Selected)
	}
	return root
}

// listedSelect is a Select whose popup lists every option.
func listedSelect[T comparable](c *ui.Context, label string, o SelectOptions[T], text func(T) string) ui.Element {
	sel := ui.SelectBase(c, o.Selected)
	shown := text(*o.Selected)
	root := trigger(c, sel.Trigger.Label(label), sel.Open(), o.Width, func() { ui.Text(c, shown).SingleLine() })
	// 框里写着什么就该念什么，而 MyGo 把选中项的原值当作 accValue 念给读
	// 屏（整数 0），所以这里换成给人看的文案。
	root.Value(shown)
	sel.Popup(func(p ui.Element) {
		panel(c, p)
		optionList(c, func() {
			for _, option := range o.Items {
				c.Key(option)
				item := sel.Item(option)
				entry(c, item, text(option), option == *o.Selected, item.Highlighted())
			}
		})
	})
	return root
}

// typedSelect is a Select whose popup filters as you type.
func typedSelect[T comparable](c *ui.Context, label string, o SelectOptions[T], text func(T) string) ui.Element {
	t := c.Theme()
	root := ui.ButtonBase(c).Label(label)
	open := ui.Local(root, "open", func() bool { return false })
	query := ui.Local(root, "query", func() string { return "" })
	if root.Clicked() {
		*open, *query = !*open, ""
	}
	shown := text(*o.Selected)
	// 门面是个 ButtonBase，得自己说清这是个选择框：否则读屏、键盘和按名字
	// 找件的测试都只看到一个按钮，也念不出当前选的是什么。
	root.Role(ui.RolePopUpButton).Expanded(*open).Value(shown)
	trigger(c, root, *open, o.Width, func() { ui.Text(c, shown).SingleLine() })
	w := root.LayoutBounds().W
	kit.Settle(c, root, []float32{w}, func() []float32 { return []float32{root.LayoutBounds().W} })
	// 那两句文案不填就取内置值（文档早已这么承诺）：过滤框没有名字就读不出
	// 无障碍名，空结果没有文字就只剩一片空白。
	placeholder, empty := cmp.Or(o.Placeholder, "Search"), cmp.Or(o.Empty, "No results")
	ui.PopoverBase(c, root, open, func(p ui.Element) {
		panel(c, p).MinWidth(w).Gap(t.Space(1))
		var matches []T
		q := strings.ToLower(strings.TrimSpace(*query))
		for _, option := range o.Items {
			if strings.Contains(strings.ToLower(text(option)), q) {
				matches = append(matches, option)
			}
		}
		var pick T
		found := false
		ui.Row(c).Gap(t.Space(2)).Padding(t.Space(1.5), t.Space(2.5)).BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
			ui.Icon(c, icon.Must("search")).Size(theme.IconSizePx, theme.IconSizePx).TextColor(t.TextMuted)
			c.Key("filter")
			in := ui.TextInputBase(c, query).Grow(1).Label(placeholder).Placeholder(placeholder).AutoFocus()
			if in.Submitted() && len(matches) > 0 {
				pick, found = matches[0], true
			}
		})
		optionList(c, func() {
			if len(matches) == 0 {
				kit.Muted(c, empty).Padding(t.Space(1.5), t.Space(2.5)).Transition(kit.Enter)
			}
			for _, option := range matches {
				c.Key(option)
				item := ui.ButtonBase(c).Label(text(option)).Justify(ui.Start)
				entry(c, item, text(option), option == *o.Selected, item.Hovered()).Transition(kit.Enter)
				if item.Clicked() {
					pick, found = option, true
				}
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
