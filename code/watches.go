package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Watch is an expression and its value.
type Watch struct {
	Expr, Value string
}

// WatchesOptions word a Watches list.
type WatchesOptions struct {
	Placeholder, Add, Remove, Missing, Empty string
}

var watchExit = ui.ElementTransition{Animation: &ui.Snappy, Exit: &ui.Motion{Scale: 0.9}}

// Watches shows expressions and values; add and remove.
func Watches(label string, watches *[]Watch, o WatchesOptions) ui.Element {
	c := ui.Current()
	if label == "" || watches == nil {
		panic(fmt.Sprintf("code: Watches %q needs a label and watches", label))
	}
	seen := map[string]bool{}
	for _, w := range *watches {
		if w.Expr == "" || seen[w.Expr] {
			panic(fmt.Sprintf("code: Watches %q watches need unique expressions", label))
		}
		seen[w.Expr] = true
	}
	def(&o.Placeholder, "Watch an expression")
	def(&o.Add, "Add")
	def(&o.Remove, "Remove")
	def(&o.Missing, "not available")
	def(&o.Empty, "No expressions watched")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	draft := ui.NewSignal("")
	pending := ui.NewSignal[string]("")
	delAt := -1
	var add ui.Element
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Icon(icon.Must("eye")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Numeric(strconv.Itoa(len(*watches))).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).Children(func() {
			if len(*watches) == 0 {
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.Padding(t.Space(2), t.Space(3))).Transition(kit.Enter)
			}
			for i, w := range *watches {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3))).
					Transition(watchExit).Role(ui.RoleListItem).Label(w.Expr).Key(w.Expr)
				kit.Stagger(root, row, i)
				var del ui.Element
				row.Children(func() {
					ui.Text(w.Expr).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true), s.MaxWidth(s.Percent(55)), s.SingleLine(true))
					kit.Muted("=").Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
					value, ink := w.Value, valueInk(t, w.Value)
					if value == "" {
						value, ink = o.Missing, s.Palette.TextMuted
					}
					ui.Text(value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(ink), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					del = kit.Press(ui.ButtonBase().Label(o.Remove+" "+w.Expr).Tooltip(o.Remove).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
					del.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(0.12 * unit(del.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Danger, unit(del.Hovered())) }, ui.Snappy).Get)).
						Children(func() { ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)) })
				})
				if del.Clicked() {
					delAt = i
				}
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Icon(icon.Must("plus")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
			in := ui.TextInput(draft).Placeholder(o.Placeholder).Style(s.Grow(1), s.Font("monospace"), s.FontSize(t.Rem(0.8))).Label(o.Placeholder)
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || k.Mods != 0 {
					return false
				}
				if expr := strings.TrimSpace(k.Text()); expr != "" {
					pending.Set(expr)
					k.SetText("")
				}
				return true
			})
			add = kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(999))).Disabled(strings.TrimSpace(*draft) == "")
			add.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(add.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).
				Children(func() {
					ui.Text(o.Add).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
		})
	})
	add.OnClick(func() {
		if strings.TrimSpace(*draft) != "" {
			if addWatch(root, watches, strings.TrimSpace(*draft)) {
				*draft = ""
			}
		}
	})
	if expr := pending.Peek(); expr != "" {
		pending.Set("")
		addWatch(root, watches, expr)
	}
	if delAt >= 0 {
		*watches = slices.Delete(slices.Clone(*watches), delAt, delAt+1)
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("Watches", "removed", "count", len(*watches))
	}
	return root
}

// addWatch appends expr unless present; reports which way it went.
func addWatch(root ui.Element, watches *[]Watch, expr string) (added bool) {
	if slices.ContainsFunc(*watches, func(w Watch) bool { return w.Expr == expr }) {
		kit.Log("Watches", "duplicate")
		return false
	}
	*watches = append(slices.Clone(*watches), Watch{Expr: expr})
	root.SetChanged()
	sound.Play(sound.Pop)
	kit.Log("Watches", "added", "count", len(*watches))
	return true
}
