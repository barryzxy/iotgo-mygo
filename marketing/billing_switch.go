package marketing

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BillingSwitchOptions word the switch; Save takes the percent saved.
type BillingSwitchOptions struct{ Monthly, Yearly, Save, Currency, Per, Billed string }

// BillingSwitch flips monthly and yearly billing; cue Toggle.
func BillingSwitch(monthly, perYear float64, yearly *bool, o BillingSwitchOptions) ui.Element {
	if yearly == nil || !(monthly >= 0.01 && monthly <= 1e9) || !(perYear >= 0.01 && perYear <= 1e10) {
		panic(fmt.Sprintf("marketing: BillingSwitch needs a yearly state and prices of at least 0.01, got %v and %v", monthly, perYear))
	}
	def(&o.Monthly, "Monthly")
	def(&o.Yearly, "Yearly")
	def(&o.Save, "Save %d%%")
	def(&o.Currency, "$")
	def(&o.Per, "/ month")
	def(&o.Billed, "%s billed yearly")
	t := theme()
	// The host's flag is mirrored: a click moves the signal, every binding
	// follows, and the pointer is written back for the app.
	sel := ptrBool(yearly)
	// Whole cents, so 10 and 96 save exactly 20.
	year := 12 * int64(math.Round(monthly*100))
	save := int(max(0, (year-int64(math.Round(perYear*100)))*100/year))
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			pill := ui.Row().Style(s.NoShrink(true), s.Padding(t.Space(1)), s.Radius(999), s.Background(s.Palette.SurfaceHover))
			x := ui.AnimateTo(func() float32 { return unit(sel.Get()) }, ui.Snappy)
			// The knob moves inside a paint callback, so it needs a frame of
			// its own: follow the spring in an effect and draw what it peeked.
			ui.Effect(func() {
				x.Get()
				pill.Repaint()
			})
			pill.Draw(func(p *ui.Painter, r ui.Rect) {
				pad := t.Space(1)
				w := (r.W - 2*pad) / 2
				p.Fill(ui.Rect{X: r.X + pad + x.Peek()*w, Y: r.Y + pad, W: w, H: r.H - 2*pad}, s.Palette.Background, 999)
			})
			pill.Children(func() {
				for i, name := range [2]string{o.Monthly, o.Yearly} {
					on := func() bool { return (i == 1) == sel.Get() }
					b := kit.Press(ui.ButtonBase().Label(name).Checked(on).Style(s.Width(t.Space(24)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(999)))
					bHot := kit.Hover(b)
					b.Children(func() {
						ui.Text(name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(ui.AnimateColorTo(func() s.Color {
							return t.TextMuted.Mix(t.Text, unit(on() || bHot.Get()))
						}, ui.Snappy).Get), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					})
					b.OnClick(func() {
						if !on() {
							sel.Set(i == 1)
							sound.Play(sound.Toggle)
							kit.Log("BillingSwitch", "switched", "yearly", sel.Peek())
						}
					})
				}
			})
			if save >= 1 {
				chip := kit.Chip(fmt.Sprintf(o.Save, save), s.Palette.Success).Key("save")
				chip.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return 0.45 + 0.55*unit(sel.Get()) }, ui.Smooth)))
			}
		})
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
			kit.Numeric(func() string {
				amount := monthly
				if sel.Get() {
					amount = perYear / 12
				}
				return o.Currency + price(math.Round(amount*100)/100)
			}).Style(s.FontSize(t.Rem(2.2)), s.FontWeight(s.Bold), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			kit.Muted(o.Per).Style(s.FontSize(t.Rem(0.82)), s.NoShrink(true), s.Padding(0, 0, t.Space(1.25), 0))
		})
		kit.Muted(func() string {
			if !sel.Get() {
				return ""
			}
			return fmt.Sprintf(o.Billed, o.Currency+price(perYear))
		}).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true)).ContentTransition(ui.ContentTransition{}).Key("note")
	})
	return root
}
