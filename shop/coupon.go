package shop

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	bad := ui.Local(root, "bad", func() bool { return false })
	shook := ui.Local(root, "shook", func() time.Time { return time.Time{} })
	kick := c.Now().Sub(*shook) < shakeTime
	if kick {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(shakeTime - c.Now().Sub(*shook))
	}
	var in ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		field := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), s.Radius(t.Radius))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		field.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Danger, unit(*bad)) }, ui.Snappy).Get))
		// A brief push sprung back by Bouncy makes the shake.
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		field.Style(s.Translate(field.AnimateTo("shake", t.Space(3)*unit(kick), ui.Bouncy), 0)).Children(func() {
			ui.Icon(icon.Must("ticket-percent")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
			in = ui.TextInputBase(code).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.Grow(1))
			// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			apply = kit.Press(ui.ButtonBase().Label(o.Apply).Style(s.Padding(t.Space(1.25), t.Space(3)), s.Radius(t.Radius))).Disabled(strings.TrimSpace(*code) == "")
			apply.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(apply.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText)).
				Children(func() { ui.Text(o.Apply).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
		})
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case *bad:
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			ui.Row().Key("bad").Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Transition(kit.Enter).Children(func() {
				ui.Icon(icon.Must("circle-x")).Style(s.Width(12), s.Height(12)).Style(s.TextColor(s.Palette.Danger))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Invalid).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Danger))
			})
		case *applied != "":
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Key("applied").Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Transition(kit.Enter).Children(func() {
				ui.Icon(icon.Must("circle-check")).Style(s.Width(12), s.Height(12)).Style(s.TextColor(s.Palette.Success))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf(o.Applied, *applied).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
			})
		}
	})
	in.OnChange(func() {
		*bad = false
		root.SetChanged()
	})
	if apply.Clicked() || in.Submitted() {
		entered := strings.TrimSpace(*code)
		*bad = true
		for _, valid := range codes {
			if entered != "" && strings.EqualFold(entered, strings.TrimSpace(valid)) {
				*applied, *bad = entered, false
			}
		}
		apply.SetChanged()
		root.SetChanged()
		if *bad {
			*shook = c.Now()
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(shakeTime)
			sound.Play(sound.Error)
			kit.Log("Coupon", "rejected")
		} else {
			sound.Play(sound.Success)
			kit.Log("Coupon", "applied")
		}
	}
	return root, apply
}
