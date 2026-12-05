package choice

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"strings"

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
	root := trigger(c, sel.Trigger.Label(label), sel.Open(), func() { ui.Text(c, shown).SingleLine() })
	if o.Width > 0 {
		root.Width(o.Width)
	}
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
	trigger(c, root, *open, func() { ui.Text(c, shown).SingleLine() })
	if o.Width > 0 {
		root.Width(o.Width)
	}
	w := root.LayoutBounds().W
	kit.Settle(c, root, []float32{w}, func() []float32 { return []float32{root.LayoutBounds().W} })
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
			in := ui.TextInputBase(c, query).Grow(1).Label(o.Placeholder).Placeholder(o.Placeholder).AutoFocus()
			if in.Submitted() && len(matches) > 0 {
				pick, found = matches[0], true
			}
		})
		optionList(c, func() {
			if len(matches) == 0 {
				kit.Muted(c, o.Empty).Padding(t.Space(1.5), t.Space(2.5)).Transition(kit.Enter)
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
