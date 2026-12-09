package finance

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Bill is one due bill; Icon is a Lucide name.
type Bill struct {
	Name, Due string
	Amount    float64
	Icon      string
	Overdue   bool
}

// BillsOptions word the card; PayFor names each pay button.
type BillsOptions struct{ Title, Pay, PayFor, Paid, AllPaid string }

// Bills lists due bills under their unpaid total; cue Success.
func Bills(bills []Bill, paid *[]bool, currency string, o BillsOptions) ui.Element {
	c := ui.Current()
	if len(bills) == 0 || paid == nil || len(*paid) != len(bills) || currency == "" {
		panic("finance: Bills needs bills, one paid flag each and a currency")
	}
	for i, b := range bills {
		if b.Name == "" || b.Due == "" || b.Amount <= 0 || !finite(b.Amount) ||
			slices.IndexFunc(bills, func(x Bill) bool { return x.Name == b.Name }) != i {
			panic(fmt.Sprintf("finance: Bills bill %q needs a unique name, a due date and a positive amount", b.Name))
		}
	}
	def(&o.Title, "Upcoming bills")
	def(&o.Pay, "Pay")
	def(&o.PayFor, "Pay %s")
	def(&o.Paid, "Paid")
	def(&o.AllPaid, "All bills paid")
	t := ui.Untrack(c.Theme)
	// 一行一张账单，各带一条「付了没」的信号：金额划线、应付总额与「全部付清」
	// 横幅都读它，点一下就换，不必整屏重装配；信号再抄回宿主的 *[]bool。
	rows := slices.Clone(bills)
	done := make([]*ui.Signal[bool], len(rows))
	for i := range rows {
		done[i] = ui.NewSignal((*paid)[i])
		ui.Watch(done[i].Get, func(v, _ bool) { (*paid)[i] = v })
	}
	due := func() float64 {
		sum := 0.0
		for i := range rows {
			if !done[i].Get() {
				sum += rows[i].Amount
			}
		}
		return sum
	}
	// 只校验这一下，取它走 Untrack：装配体里的读数不算订阅，金额跟着 done 走的是下面那些绑定。
	if !finite(ui.Untrack(due)) {
		panic("finance: Bills total overflows")
	}
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("calendar", o.Title, func() {
			ui.Dynamic(func() {
				money(due(), currency).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		ui.Show(func() bool { return due() == 0 }, func() {
			banner := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Margin(t.Space(2), t.Space(3), 0, t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
				Success.Alpha(0.1)), s.TextColor(s.Palette.
				Success)).Key("all")
			kit.Arrive(banner, s.Transform{Scale: 0.95}, 0).Children(func() {
				ui.Icon(icon.Must("circle-check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(o.AllPaid).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true))
			})
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3))).Key("rows")
		list.Children(func() {
			for i, b := range rows {
				on := done[i]
				late := func() bool { return b.Overdue && !on.Get() }
				glyph := b.Icon
				if glyph == "" {
					glyph = "receipt"
				}
				ink := func() s.Color {
					if late() {
						return s.Palette.Danger
					}
					return palette(t, i)
				}
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(rows)-1))), s.BorderWidth(0, 0, 1, 0))
				kit.Stagger(list, row, i).Children(func() {
					tintTile(glyph, ink)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(b.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
						// 逾期的日子由红转灰：付过之后它不再是坏消息。
						when := kit.Muted(b.Due).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						when.Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
							if late() {
								return s.Palette.Danger
							}
							return t.TextMuted
						}, ui.Snappy).Get))
					})
					amount := money(b.Amount, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.Strikethrough(on.Get))
					amount.Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
						if on.Get() {
							return t.TextMuted
						}
						return t.Text
					}, ui.Snappy).Get))
					// 付过的位置换成「Paid」章：钱一付，那颗按钮就不该再在。
					ui.Show(on.Get, func() {
						kit.Arrive(kit.Chip(o.Paid, s.Palette.Success), s.Transform{Scale: 0.8}, 0)
					}, func() {
						pay := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.PayFor, b.Name)).Style(s.Radius(999), s.NoShrink(true), s.TextColor(s.Palette.AccentText)))
						hot := kit.Hover(pay)
						pay.Style(s.Background(ui.AnimateColorTo(func() s.Color {
							return t.Accent.Mix(t.AccentHover, unit(hot.Get()))
						}, ui.Snappy).Get))
						pay.Children(func() {
							ui.Text(o.Pay).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(3)), s.NoShrink(true))
						})
						pay.OnClick(func() {
							if on.Peek() {
								return
							}
							on.Set(true)
							sound.Play(sound.Success)
							kit.Log("Bills", "paid", "name", b.Name)
						})
					})
				})
			}
		})
	})
	return root
}
