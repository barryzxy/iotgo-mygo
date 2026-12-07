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
	c := ui.Current()
	if yearly == nil || !(monthly >= 0.01 && monthly <= 1e9) || !(perYear >= 0.01 && perYear <= 1e10) {
		panic(fmt.Sprintf("marketing: BillingSwitch needs a yearly state and prices of at least 0.01, got %v and %v", monthly, perYear))
	}
	def(&o.Monthly, "Monthly")
	def(&o.Yearly, "Yearly")
	def(&o.Save, "Save %d%%")
	def(&o.Currency, "$")
	def(&o.Per, "/ month")
	def(&o.Billed, "%s billed yearly")
	t := c.Theme()
	// Whole cents, so 10 and 96 save exactly 20.
	year := 12 * int64(math.Round(monthly*100))
	save := int(max(0, (year-int64(math.Round(perYear*100)))*100/year))
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			pill := ui.Row().Style(s.NoShrink(true), s.Padding(t.Space(1)), s.Radius(999), s.Background(s.Palette.SurfaceHover))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			x := pill.AnimateTo("thumb", unit(*yearly), ui.Snappy)
			pill.Draw(func(p *ui.Painter, r ui.Rect) {
				pad := t.Space(1)
				w := (r.W - 2*pad) / 2
				p.Fill(ui.Rect{X: r.X + pad + x*w, Y: r.Y + pad, W: w, H: r.H - 2*pad}, s.Palette.Background, 999)
			})
			pill.Children(func() {
				for i, name := range [2]string{o.Monthly, o.Yearly} {
					on := (i == 1) == *yearly
					// TODO(mygo 1.0): .Width(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(name).Checked(on).Style(s.Width(t.Space(24)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(999)))
					b.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.Text, unit(on || b.Hovered()))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						ui.Text(name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(t.TextMuted.Mix(t.Text, unit(on || b.Hovered()))), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && !on {
						*yearly = i == 1
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("BillingSwitch", "switched", "yearly", *yearly)
					}
				}
			})
			if save >= 1 {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("save")
				chip := kit.Chip(fmt.Sprintf(o.Save, save), s.Palette.Success)
				chip.Style(ui.LiveOpacity(chip.AnimateTo("lit", 0.45+0.55*unit(*yearly), ui.Smooth)))
			}
		})
		amount := monthly
		if *yearly {
			amount = perYear / 12
		}
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(2.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(o.Currency+price(math.Round(amount*100)/100)).Style(s.FontSize(t.Rem(2.2)), s.FontWeight(s.Bold), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Per).Style(s.FontSize(t.Rem(0.82)), s.NoShrink(true), s.Padding(0, 0, t.Space(1.25), 0))
		})
		note := ""
		if *yearly {
			note = fmt.Sprintf(o.Billed, o.Currency+price(perYear))
		}
		c.Key("note")
		// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(note).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true)).ContentTransition(ui.ContentTransition{})
	})
	return root
}
