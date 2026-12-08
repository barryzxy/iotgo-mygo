package finance

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BalanceOptions word the card; Change sits under the amount.
type BalanceOptions struct{ Label, Show, Hide, Mask, Change string }

// Balance shows rolling digits with a hide toggle; cue Toggle.
func Balance(amount float64, currency string, hidden *bool, o BalanceOptions) ui.Element {
	c := ui.Current()
	if hidden == nil || !finite(amount) || currency == "" {
		panic(fmt.Sprintf("finance: Balance needs a finite amount, a currency and bound state, got %v", amount))
	}
	def(&o.Label, "Available balance")
	def(&o.Show, "Show balance")
	def(&o.Hide, "Hide balance")
	def(&o.Mask, "••••••")
	t := ui.Untrack(c.Theme)
	// 宿主的 *bool 映成一条信号：按钮的字、字形与下方的金额都读它，点一下当场换，
	// 不用整屏重装配（1.0 的视图只跑一次）。
	off := ptrBool(hidden)
	word := func() string {
		if off.Get() {
			return o.Show
		}
		return o.Hide
	}
	glyph := func() string {
		if off.Get() {
			return "eye"
		}
		return "eye-off"
	}
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	var b ui.Element
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			tile("wallet", s.Palette.Accent)
			kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			b = kit.Press(ui.ButtonBase().Label(word).Tooltip(word).Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.TextMuted)))
			hot := kit.Hover(b)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(unit(hot.Get()))
			}, ui.Snappy).Get))
			b.Children(func() {
				ui.Icon(func() *ui.SVG { return icon.Must(glyph()) }).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			})
		})
		// 掩码与金额是同一处的两副面孔：ui.Show 跟着信号换件，换下来的件不占位。
		ui.Show(off.Get, func() {
			kit.Arrive(ui.Text(o.Mask).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2))), s.Transform{Scale: 0.9}, 0).Key("mask")
		}, func() {
			value := money(amount, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2))).ContentTransition(ui.ContentTransition{Numeric: true}).Key("amount")
			if amount < 0 {
				value.Style(s.TextColor(s.Palette.Danger))
			}
			kit.Arrive(value, s.Transform{Scale: 0.9}, 0)
		})
		if o.Change != "" {
			kit.Muted(o.Change).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Wrap(true))
		}
	})
	b.OnClick(func() {
		on := !off.Peek()
		off.Set(on)
		sound.Play(sound.Toggle)
		kit.Log("Balance", "visibility", "hidden", on)
	})
	return root
}
