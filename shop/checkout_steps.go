package shop

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckoutStep is one checkout stage.
type CheckoutStep uint8

// Checkout stages.
const (
	Cart CheckoutStep = iota
	Shipping
	Payment
	Done
)

// CheckoutStepsOptions name the stages.
type CheckoutStepsOptions struct{ Cart, Shipping, Payment, Done string }

// CheckoutSteps steps through checkout, done stages checked; cue Tick.
func CheckoutSteps(current *CheckoutStep, o CheckoutStepsOptions) ui.Element {
	c := ui.Current()
	if current == nil || *current > Done {
		panic("shop: CheckoutSteps needs a known step")
	}
	def(&o.Cart, "Cart")
	def(&o.Shipping, "Shipping")
	def(&o.Payment, "Payment")
	def(&o.Done, "Done")
	t := c.Theme()
	names := [...]string{o.Cart, o.Shipping, o.Payment, o.Done}
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(names[*current])
	root.Children(func() {
		for i, name := range names {
			step := CheckoutStep(i)
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(step)
			if i > 0 {
				// TODO(mygo 1.0): .Height(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Margin(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				line := ui.Box().Style(s.Grow(1), s.Height(t.Space(0.5)), s.Margin(t.Space(4), t.Space(1), 0, t.Space(1)), s.Radius(999), s.Background(s.Palette.Border))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				fill := line.AnimateTo("fill", unit(step <= *current), ui.Smooth)
				line.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, s.Palette.Accent, 999)
				}))
			}
			done, on := step < *current, step == *current
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(name).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1)), s.Radius(t.Radius)).Checked(on))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered() && !on)) }, ui.Snappy).Get))
			b.Children(func() {
				dot := ui.Box().Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				dot.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Surface.Mix(t.Accent, unit(done || on)) }, ui.Snappy).Get))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				dot.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.AccentText, unit(done || on)) }, ui.Snappy).Get))
				ring := dot.AnimateTo("ring", unit(on), ui.Snappy)
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				dot.Style(s.BorderWidth(t.Space(0.75)*ring), s.BorderColor(s.Palette.Accent.Alpha(0.25)))
				dot.Children(func() {
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					if done {
						ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
					} else {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(strconv.Itoa(i+1)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
					}
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				txt := ui.Text(name).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				if on {
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					txt.Style(s.FontWeight(s.Bold))
				} else {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					txt.Style(s.TextColor(s.Palette.TextMuted))
				}
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			b.OnClick(func() {
				if !on {
					*current = step
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("CheckoutSteps", "step", "value", int(step))
				}
			})
		}
	})
	return root
}
