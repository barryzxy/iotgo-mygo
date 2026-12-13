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
	// Open is where the popup's open state lives. Left nil the select keeps
	// its own, and Ident below is what carries it across a rebuild; a host
	// that holds the state hands in a signal of its own and the select stops
	// remembering anything for itself.
	Open *ui.Signal[bool]
	// Ident names the select to its window. With one, a popup the operator
	// opened is still open after the view holding it is built again, and the
	// words typed into a Search filter survive the same rebuild. Left empty
	// the select is forgotten both as soon as the view is built again, which
	// is what a view built once wants. It has to be unique among the selects
	// mounted in the window at one time: two that share it share a popup,
	// which is why the appkit facades pass the element key rather than a
	// label the whole form seems to use.
	Ident string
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
	state := ptrValue(o.Selected)
	var root ui.Element
	if o.Search {
		root = typedSelect(label, o, text, state)
	} else {
		root = listedSelect(label, o, text, state)
	}
	kit.Change(root, sound.Select, func() {
		if o.Changed != nil {
			o.Changed(state.Get())
		}
	})
	return root
}

// listedSelect is a Select whose popup lists every option.
func listedSelect[T comparable](label string, o SelectOptions[T], text func(T) string, state *ui.Signal[T]) ui.Element {
	open := popupSignal(o.Open, keepPopup(o.Ident, o.Open))
	sel := ui.SelectBaseOpen(state, open)
	shown := func() string { return text(state.Get()) }
	root := trigger(sel.Trigger.Label(label), open, o.Width, func() { ui.Text(shown).Style(s.SingleLine(true)) })
	// 框里写着什么就该念什么，而 MyGo 把选中项的原值当作 accValue 念给读
	// 屏（整数 0），所以这里换成给人看的文案。
	root.Value(shown)
	sel.Popup(func(p ui.Element) {
		panel(p)
		optionList(func() {
			for _, option := range o.Items {
				opt := option
				item := sel.Item(option).Key(option)
				hot := wireHover(item)
				entry(item, text(option), func() bool { return opt == state.Get() }, hot.Get)
			}
		})
	})
	return root
}

// typedSelect is a Select whose popup filters as you type.
func typedSelect[T comparable](label string, o SelectOptions[T], text func(T) string, state *ui.Signal[T]) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	keep := keepPopup(o.Ident, o.Open)
	open := popupSignal(o.Open, keep)
	query := keep.querySignal()
	root := ui.ButtonBase().Label(label)
	root.OnClick(func() {
		open.Set(!open.Get())
		if open.Get() {
			query.Set("")
		}
	})
	shown := func() string { return text(state.Get()) }
	root.Role(ui.RolePopUpButton).Expanded(open).Value(shown)
	trigger(root, open, o.Width, func() { ui.Text(shown).Style(s.SingleLine(true)) })
	// 弹层跟住触发器的宽：Size 自报尺寸，量到就变，不再轮询回写。
	size := root.Size()
	w := func() float32 { return size.Get().Width }
	placeholder, empty := cmp.Or(o.Placeholder, "Search"), cmp.Or(o.Empty, "No results")
	choose := func(pick T) {
		open.Set(false)
		if pick != state.Get() {
			state.Set(pick)
			root.SetChanged()
		}
	}
	match := func() []T {
		// 调用它的人要么在 handler 里，要么在 DynamicOn 重建的体内，都要的是「此刻的
		// 输入框」，不是订阅：Peek 正合适。
		q := strings.ToLower(strings.TrimSpace(query.Peek()))
		var matches []T
		for _, option := range o.Items {
			if strings.Contains(strings.ToLower(text(option)), q) {
				matches = append(matches, option)
			}
		}
		return matches
	}
	ui.PopoverBase(root, open, func(p ui.Element) {
		panel(p).Style(s.MinWidth(w), s.Gap(t.Space(1)))
		filter := ui.TextInputBase(query)
		filter.OnSubmit(func() {
			if m := match(); len(m) > 0 {
				choose(m[0])
			}
		})
		ui.Row().Style(s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2.5)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Icon(icon.Must("search")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			filter.Placeholder(placeholder).Label(placeholder).AutoFocus().Key("filter").Style(s.Grow(1))
		})
		optionList(func() {
			ui.DynamicOn(query.Get, func(string) {
				matches := match()
				if len(matches) == 0 {
					kit.Muted(empty).Style(s.Padding(t.Space(1.5), t.Space(2.5)), kit.Enter)
				}
				for _, option := range matches {
					opt := option
					item := ui.ButtonBase().Label(text(opt)).Style(s.Justify(s.Start), s.Width(s.Fill)).Key(opt)
					itemHot := wireHover(item)
					entry(item, text(opt), func() bool { return opt == state.Get() }, itemHot.Get).Style(kit.Enter)
					item.OnClick(func() { choose(opt) })
				}
			})
		})
	})
	return root
}
