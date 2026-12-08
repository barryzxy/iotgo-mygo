package code

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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

// watchExit 让删掉的行缩着退场；进场交给 For 的 Stagger。
var watchExit = s.Of(
	s.Exit(s.Scale(0.9), s.Opacity(0)),
	ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Opacity: true}),
)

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
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	draft := ui.NewSignal("")
	// 列表归宿主：轮询把宿主的写入搬进信号，For 跟着信号增删行。
	// 切片不是 comparable，用 NewSignalFunc 配 slices.Equal 才有「相等就不唤醒」。
	rows := ui.NewSignalFunc(slices.Clone(*watches), slices.Equal)
	var tick func()
	tick = func() {
		if v := *watches; !slices.Equal(v, rows.Peek()) {
			rows.Set(slices.Clone(v))
		}
		c.After(50*time.Millisecond, tick)
	}
	c.After(0, tick)
	var add ui.Element
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Icon(icon.Must("eye")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Numeric(func() string { return strconv.Itoa(len(rows.Get())) }).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).Children(func() {
			ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
				kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.Padding(t.Space(2), t.Space(3))).Style(kit.Enter)
			})
			ui.For(rows.Get, func(w Watch) string { return w.Expr }, func(w Watch) {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3))).
					Style(watchExit).Role(ui.RoleListItem).Label(w.Expr).Key(w.Expr).Children(func() {
					ui.Text(w.Expr).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true), s.MaxWidth(s.Percent(55)), s.SingleLine(true))
					kit.Muted("=").Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
					value, ink := w.Value, valueInk(t, w.Value)
					if value == "" {
						value, ink = o.Missing, s.Palette.TextMuted
					}
					ui.Text(value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(ink), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					del := kit.Press(ui.ButtonBase().Label(o.Remove+" "+w.Expr).Tooltip(o.Remove).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
					hot := kit.Hover(del)
					del.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.Danger.Alpha(0.12 * unit(hot.Get()))
					}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
						return t.TextMuted.Mix(t.Danger, unit(hot.Get()))
					}, ui.Snappy).Get)).
						Children(func() { ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)) })
					del.OnClick(func() {
						removeWatch(watches, rows, w.Expr)
					})
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Icon(icon.Must("plus")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
			in := ui.TextInput(draft).Placeholder(o.Placeholder)
			// OnTextKey 只在 *TextInputElement 上，先挂键再退化成 Element 做样式。
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || k.Mods != 0 {
					return false
				}
				if expr := strings.TrimSpace(k.Text()); expr != "" {
					if addWatch(watches, rows, expr) {
						k.SetText("")
					}
				}
				return true
			})
			in.Style(s.Grow(1), s.Font("monospace"), s.FontSize(t.Rem(0.8))).Label(o.Placeholder)
			add = kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(999))).
				Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" })
			hot := kit.Hover(add)
			add.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Accent.Mix(t.AccentHover, unit(hot.Get()))
			}, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).
				Children(func() {
					ui.Text(o.Add).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
		})
	})
	add.OnClick(func() {
		if expr := strings.TrimSpace(draft.Get()); expr != "" {
			if addWatch(watches, rows, expr) {
				draft.Set("")
			}
		}
	})
	return root
}

// addWatch appends expr unless present; reports which way it went.
func addWatch(watches *[]Watch, rows *ui.Signal[[]Watch], expr string) (added bool) {
	if slices.ContainsFunc(*watches, func(w Watch) bool { return w.Expr == expr }) {
		kit.Log("Watches", "duplicate")
		return false
	}
	*watches = append(slices.Clone(*watches), Watch{Expr: expr})
	rows.Set(slices.Clone(*watches))
	sound.Play(sound.Pop)
	kit.Log("Watches", "added", "count", len(*watches))
	return true
}

// removeWatch drops the expression and its row.
func removeWatch(watches *[]Watch, rows *ui.Signal[[]Watch], expr string) {
	i := slices.IndexFunc(*watches, func(w Watch) bool { return w.Expr == expr })
	if i < 0 {
		return
	}
	*watches = slices.Delete(slices.Clone(*watches), i, i+1)
	rows.Set(slices.Clone(*watches))
	sound.Play(sound.Pop)
	kit.Log("Watches", "removed", "count", len(*watches))
}
