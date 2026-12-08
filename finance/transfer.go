package finance

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TransferOptions word the card; SentTo takes amount and account.
type TransferOptions struct{ Title, From, To, Amount, Confirm, Invalid, Done, SentTo string }

// Transfer moves an amount between accounts on confirm; cue Send.
func Transfer(from, to string, amount *string, currency string, confirmed *bool, o TransferOptions) (root, confirm ui.Element) {
	c := ui.Current()
	if from == "" || to == "" || amount == nil || currency == "" || confirmed == nil {
		panic("finance: Transfer has invalid data")
	}
	def(&o.Title, "Transfer")
	def(&o.From, "From")
	def(&o.To, "To")
	def(&o.Amount, "Amount")
	def(&o.Confirm, "Confirm")
	def(&o.Invalid, "Enter a positive amount")
	def(&o.Done, "Sent")
	def(&o.SentTo, "%s sent to %s")
	t := ui.Untrack(c.Theme)
	// 金额与「已确认」都是宿主的状态：各镜成信号，输入框、错误行、横幅与按钮全跟着
	// 它们走，不用再让整张卡重跑。
	amt := ptrString(amount)
	done := ptrBool(confirmed)
	// 解析只读信号，装配时与点击时用同一份，免得两处校验说法不一。
	parse := func() (float64, bool) {
		value, err := strconv.ParseFloat(strings.TrimSpace(amt.Get()), 64)
		return value, err == nil && value > 0 && finite(value)
	}
	ui.Watch(amt.Get, func(v, _ string) { kit.Log("Transfer", "edited", "runes", utf8.RuneCountInString(v)) })
	account := func(label, name string, ink s.Color) {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.Surface)).
			Children(func() {
				kit.Muted(label).Style(s.FontSize(t.Rem(0.7)))
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					tile("landmark", ink).Style(s.Width(t.Space(8)), s.Height(t.Space(8)))
					ui.Text(name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				})
			})
	}
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("arrow-left-right", o.Title, nil)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				account(o.From, from, s.Palette.Accent)
				ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
					ui.Icon(icon.Must("arrow-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
				})
				account(o.To, to, s.Palette.Success)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				kit.Muted(currency).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				ui.TextInput(amt).Label(o.Amount).Style(s.FontSize(t.Rem(1.2)), s.Grow(1)).Disabled(done.Get)
			})
			// 只在打了字却解析不出正数时露头：空输入不是错误，是还没开始填。
			ui.Show(func() bool {
				_, ok := parse()
				return !ok && strings.TrimSpace(amt.Get()) != ""
			}, func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.Danger)).Children(func() {
					ui.Icon(icon.Must("circle-alert")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
					ui.Text(o.Invalid).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			})
			// 确认过且金额仍然有效才报「已发出」：退回改金额就不该再挂着一张成功的条。
			ui.Show(func() bool {
				value, ok := parse()
				return ok && done.Get() && value > 0
			}, func() {
				value, _ := parse()
				banner := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
					Success.Alpha(0.1)), s.TextColor(s.Palette.
					Success)).Key("sent")
				kit.Arrive(banner, s.Transform{Scale: 0.95}, 0).Children(func() {
					ui.Icon(icon.Must("circle-check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					ui.Textf(o.SentTo, moneyText(value, currency), to).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
				})
			})
			text := func() string {
				if done.Get() {
					return o.Done
				}
				return o.Confirm
			}
			glyph := func() string {
				if done.Get() {
					return "check"
				}
				return "send"
			}
			confirm = kit.Press(ui.ButtonBase().Label(o.Confirm).Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.TextColor(s.Palette.
				AccentText))).Disabled(func() bool {
				_, ok := parse()
				return !ok || done.Get()
			})
			hot := kit.Hover(confirm)
			confirm.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Accent.Mix(t.AccentHover, unit(hot.Get())).
					Mix(t.Success, unit(done.Get()))
			}, ui.Snappy).Get))
			confirm.Children(func() {
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					ui.Icon(func() *ui.SVG { return icon.Must(glyph()) }).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
					ui.Text(text).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
				})
			})
		})
	})
	confirm.OnClick(func() {
		if done.Peek() {
			return
		}
		if _, ok := parse(); !ok {
			panic("finance: Transfer confirmed an invalid amount")
		}
		done.Set(true)
		sound.Play(sound.Send)
		kit.Log("Transfer", "confirmed")
	})
	return root, confirm
}
