package finance

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaymentRequestOptions word the request; Requests takes the payer.
type PaymentRequestOptions struct{ Pay, Paid, Requests, Note string }

// PaymentRequest shows who asks for how much; cue Success.
func PaymentRequest(amount float64, payer, currency string, paid *bool, o PaymentRequestOptions) (root, pay ui.Element) {
	c := ui.Current()
	if amount <= 0 || !finite(amount) || payer == "" || currency == "" || paid == nil {
		panic(fmt.Sprintf("finance: PaymentRequest from %q needs a positive amount, a currency and bound state", payer))
	}
	def(&o.Pay, "Pay")
	def(&o.Paid, "Paid")
	def(&o.Requests, "%s requests")
	t := ui.Untrack(c.Theme)
	// 付没付是宿主的状态，界面读镜像信号：按钮的文字、图标、禁用与底色都跟着它走，
	// 不用再让整张卡重跑一轮。
	done := ptrBool(paid)
	word := func() string {
		if done.Get() {
			return o.Paid
		}
		return o.Pay
	}
	glyph := func() string {
		if done.Get() {
			return "circle-check"
		}
		return "send-horizontal"
	}
	root = kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			display.Avatar(payer, nil).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Textf(o.Requests, payer).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
				if o.Note != "" {
					kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Wrap(true))
				}
			})
		})
		money(amount, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(2)))
		pay = kit.Press(ui.ButtonBase().Label(word).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.TextColor(s.Palette.
			AccentText)).Disabled(done.Get))
		hot := kit.Hover(pay)
		pay.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.Accent.Mix(t.AccentHover, unit(hot.Get())).Mix(t.Success, unit(done.Get()))
		}, ui.Snappy).Get))
		pay.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Icon(func() *ui.SVG { return icon.Must(glyph()) }).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
				ui.Text(word).Style(s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
			})
		})
	})
	pay.OnClick(func() {
		if done.Peek() {
			return
		}
		done.Set(true)
		sound.Play(sound.Success)
		kit.Log("PaymentRequest", "paid")
	})
	return root, pay
}
