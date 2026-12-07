package finance

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlowMonth is one month's incoming and outgoing cash.
type FlowMonth struct {
	Label   string
	In, Out float64
}

// CashFlowOptions word the card; Net takes the signed net.
type CashFlowOptions struct{ Title, In, Out, Net string }

// CashFlow charts monthly in and out; hover shows a month.
func CashFlow(months []FlowMonth, currency string, o CashFlowOptions) ui.Element {
	c := ui.Current()
	if len(months) == 0 || len(months) > 24 || currency == "" {
		panic("finance: CashFlow needs 1–24 months and a currency")
	}
	peak, in, out := 0.0, 0.0, 0.0
	for i, month := range months {
		if month.Label == "" || month.In < 0 || month.Out < 0 || !finite(month.In) || !finite(month.Out) ||
			slices.IndexFunc(months, func(m FlowMonth) bool { return m.Label == month.Label }) != i {
			panic(fmt.Sprintf("finance: CashFlow month %q needs a unique label and amounts of zero or more", month.Label))
		}
		peak = max(peak, month.In, month.Out)
		in += month.In
		out += month.Out
	}
	if !finite(in) || !finite(out) || !finite(in-out) {
		panic("finance: CashFlow totals overflow")
	}
	if peak == 0 {
		peak = 1
	}
	def(&o.Title, "Cash flow")
	def(&o.In, "In")
	def(&o.Out, "Out")
	def(&o.Net, "Net %s")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("arrow-up-down", o.Title, func() {
			net := in - out
			sign := ""
			if net > 0 {
				sign = "+"
			}
			kit.Chip(fmt.Sprintf(o.Net, sign+moneyText(net, currency)), changeInk(t, net))
		})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			hover := -1
			// TODO(mygo 1.0): .Height(t.Space(34)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chart := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(34)), s.Gap(t.Space(1)))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := chart.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			chart.Children(func() {
				for i, month := range months {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(month.Label)
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(1), 0), s.Radius(t.Radius))
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if col.Hovered() {
						hover = i
					}
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					col.Background(col.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(col.Hovered())), ui.Snappy))
					col.Children(func() {
						bars := ui.Box().Style(s.Width(s.Fill), s.Grow(1))
						bars.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
							w := min(t.Space(3), r.W/3)
							x := r.X + r.W/2 - w - t.Space(0.25)
							for k, v := range []float64{month.In, month.Out} {
								h := max(t.Space(0.5), r.H*float32(v/peak)*grow)
								ink := []s.Color{s.Palette.Success, s.Palette.Danger}[k]
								p.Fill(ui.Rect{X: x + float32(k)*(w+t.Space(0.5)), Y: r.Y + r.H - h, W: w, H: h}, ink, t.Space(0.75))
							}
						}))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(month.Label).Style(s.FontSize(t.Rem(0.7)), s.Width(s.Fill), s.TextAlign(s.Center), s.SingleLine(true))
					})
				}
			})
			shownIn, shownOut := in, out
			if hover >= 0 {
				shownIn, shownOut = months[hover].In, months[hover].Out
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				for k, v := range []float64{shownIn, shownOut} {
					c.Key(k)
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
						Surface)).Children(func() {
						// TODO(mygo 1.0): .Background([]s.Color{s.Palette.Success, s.Palette.Danger}[k]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(s.NoShrink(true), s.Radius(999), s.Background([]s.Color{s.Palette.Success, s.Palette.Danger}[k]))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted([]string{o.In, o.Out}[k]).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						money(v, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.TextAlign(s.End), s.SingleLine(true)).
							ContentTransition(ui.ContentTransition{Numeric: true})
					})
				}
			})
		})
	})
	return root
}
