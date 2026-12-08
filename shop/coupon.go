package shop

import (
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shakeTime is how long a refusal pushes the field.
const shakeTime = 60 * time.Millisecond

// CouponOptions word the coupon field; Applied takes the code.
type CouponOptions struct{ Placeholder, Apply, Invalid, Applied string }

// Coupon applies a valid code or shakes; cue Success, Error.
func Coupon(code *string, codes []string, applied *string, o CouponOptions) (root, apply ui.Element) {
	c := ui.Current()
	if code == nil || applied == nil || len(codes) == 0 {
		panic("shop: Coupon needs a code, the valid codes and bound state")
	}
	def(&o.Placeholder, "Coupon code")
	def(&o.Apply, "Apply")
	def(&o.Invalid, "Invalid coupon")
	def(&o.Applied, "%s applied")
	t := ui.Untrack(c.Theme)
	// 输入与两枚状态都住信号：code 镜像宿主 *string 供 TextInputBase 绑定，
	// bad 管红框与提示行的进出，shaking 是抖动弹簧的一次性开关。
	codeSig := ptrString(code)
	bad := ui.NewSignal(false)
	shaking := ui.NewSignal(false)
	// 抖动靠 Bouncy 自己回弹：shaking 为真时目标偏 t.Space(3)，落回后置假，弹过零点即抖。
	shake := ui.AnimateTo(func() float32 {
		if shaking.Get() {
			return t.Space(3)
		}
		return 0
	}, ui.Bouncy)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	appliedSig := ptrString(applied)
	var in *ui.TextInputElement
	root.Children(func() {
		field := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), s.Radius(t.Radius))
		field.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Danger, unit(bad.Get())) }, ui.Snappy).Get),
			s.X(func() float32 { return shake.Get() }), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Bouncy})).Children(func() {
			ui.Icon(icon.Must("ticket-percent")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
			in = ui.TextInputBase(codeSig).Placeholder(o.Placeholder)
			in.Label(o.Placeholder).Style(s.Grow(1))
			apply = kit.Press(ui.ButtonBase().Label(o.Apply).Style(s.Padding(t.Space(1.25), t.Space(3)), s.Radius(t.Radius))).Disabled(func() bool { return strings.TrimSpace(codeSig.Get()) == "" })
			// 悬停加深底色：走 wireHover 的信号，不再每帧轮询 apply.Hovered()。
			hover := wireHover(apply)
			apply.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(hover.Get())) }, ui.Snappy).Get), s.TextColor(s.Palette.AccentText)).
				Children(func() { ui.Text(o.Apply).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
		})
		// 两条提示随 bad / applied 信号进出，替代旧代码里只跑一次的 switch。
		ui.Show(bad.Get, func() {
			ui.Row().Key("bad").Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Style(kit.Enter).Children(func() {
				ui.Icon(icon.Must("circle-x")).Style(s.Width(12), s.Height(12)).Style(s.TextColor(s.Palette.Danger))
				ui.Text(o.Invalid).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Danger))
			})
		})
		ui.Show(func() bool { return appliedSig.Get() != "" }, func() {
			ui.Row().Key("applied").Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Style(kit.Enter).Children(func() {
				ui.Icon(icon.Must("circle-check")).Style(s.Width(12), s.Height(12)).Style(s.TextColor(s.Palette.Success))
				// 码是信号，交给 Textf 自己跟：换码时提示行原地换字，不再等重绘。
				ui.Textf(o.Applied, appliedSig).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
			})
		})
	})
	// 改动即撤下红框；提交与点击共用同一段校验。
	in.OnChange(func() { bad.Set(false) })
	tryApply := func() {
		entered := strings.TrimSpace(codeSig.Get())
		bad.Set(true)
		for _, valid := range codes {
			if entered != "" && strings.EqualFold(entered, strings.TrimSpace(valid)) {
				appliedSig.Set(entered)
				bad.Set(false)
			}
		}
		if bad.Get() {
			shaking.Set(true)
			cancel := c.After(shakeTime, func() { shaking.Set(false) })
			ui.OnCleanup(cancel)
			sound.Play(sound.Error)
			kit.Log("Coupon", "rejected")
		} else {
			sound.Play(sound.Success)
			kit.Log("Coupon", "applied")
		}
	}
	apply.OnClick(tryApply)
	in.OnSubmit(tryApply)
	return root, apply
}
