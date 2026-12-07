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

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	draft := ui.Local(root, "draft", func() string { return "" })
	pending := ui.Local(root, "pending", func() string { return "" })
	delAt := -1
	var add ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Icon(icon.Must("eye")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(strconv.Itoa(len(*watches))).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).Children(func() {
			if len(*watches) == 0 {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.Padding(t.Space(2), t.Space(3))).Transition(kit.Enter)
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, w := range *watches {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(w.Expr)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3))).
					Transition(watchExit).Role(ui.RoleListItem).Label(w.Expr)
				kit.Stagger(root, row, i)
				var del ui.Element
				row.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(w.Expr).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true), s.MaxWidth(s.Percent(55)), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted("=").Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
					value, ink := w.Value, valueInk(t, w.Value)
					if value == "" {
						value, ink = o.Missing, s.Palette.TextMuted
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(ink), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					del = kit.Press(ui.ButtonBase().Label(o.Remove+" "+w.Expr).Tooltip(o.Remove).Size(t.Space(6), t.Space(6)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
					del.Background(del.AnimateColor("bg", s.Palette.Danger.Alpha(0.12*unit(del.Hovered())), ui.Snappy)).
						TextColor(del.AnimateColor("ink", t.TextMuted.Mix(t.Danger, unit(del.Hovered())), ui.Snappy)).
						Children(func() { ui.Icon(icon.Must("x")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx) })
				})
				if del.Clicked() {
					delAt = i
				}
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Icon(icon.Must("plus")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInput(draft).Placeholder(o.Placeholder).Style(s.Grow(1), s.Font("monospace"), s.FontSize(t.Rem(0.8))).Label(o.Placeholder)
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || k.Mods != 0 {
					return false
				}
				if expr := strings.TrimSpace(k.Text()); expr != "" {
					*pending = expr
					k.SetText("")
				}
				return true
			})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			add = kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(999))).Disabled(strings.TrimSpace(*draft) == "")
			add.Background(add.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(add.Hovered())), ui.Snappy)).TextColor(s.Palette.AccentText).
				Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Add).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
		})
	})
	if add.Clicked() && strings.TrimSpace(*draft) != "" {
		if addWatch(root, watches, strings.TrimSpace(*draft)) {
			*draft = ""
		}
	}
	if expr := *pending; expr != "" {
		*pending = ""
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
