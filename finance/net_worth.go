package finance

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NetPoint is one net-worth point in time.
type NetPoint struct {
	Label         string
	Assets, Debts float64
}

// NetWorthOptions word the card.
type NetWorthOptions struct{ Value, Assets, Debts string }

// NetWorth charts assets minus debts over time.
func NetWorth(points []NetPoint, currency string, o NetWorthOptions) ui.Element {
	c := ui.Current()
	if len(points) < 2 || currency == "" {
		panic("finance: NetWorth needs two points and a currency")
	}
	values := make([]float64, len(points))
	for i, p := range points {
		if p.Label == "" || p.Assets < 0 || p.Debts < 0 || !finite(p.Assets) || !finite(p.Debts) {
			panic(fmt.Sprintf("finance: NetWorth point %q needs assets and debts of zero or more", p.Label))
		}
		values[i] = p.Assets - p.Debts
	}
	lo, hi := slices.Min(values), slices.Max(values)
	span := hi - lo
	if !finite(span) {
		panic("finance: NetWorth range overflows")
	}
	def(&o.Value, "Net worth")
	def(&o.Assets, "Assets")
	def(&o.Debts, "Debts")
	first, last := values[0], values[len(values)-1]
	change := 0.0
	if first != 0 {
		change = 100 * ((last - first) / abs(first))
	}
	if !finite(change) {
		panic("finance: NetWorth change overflows")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Value).Style(s.FontSize(t.Rem(0.8)))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				money(last, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.8))).ContentTransition(ui.ContentTransition{Numeric: true})
			})
			if first != 0 {
				changePill(change)
			}
		})
		ink := changeInk(t, last-first)
		if last == first {
			ink = s.Palette.Accent
		}
		// TODO(mygo 1.0): .Height(t.Space(32)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		chart := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(32)))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		draw := chart.Keyframes("crychic.draw", []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			for g := range 4 {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*float32(g)/3, W: r.W, H: 1}, s.Palette.Border.Alpha(0.6), 0)
			}
			pad := t.Space(1.5)
			at := func(i int) (float32, float32) {
				x := r.X + pad + (r.W-2*pad)*float32(i)/float32(len(values)-1)
				y := r.Y + r.H/2
				if hi > lo {
					y = r.Y + pad + (r.H-2*pad)*(1-float32((values[i]-lo)/span))
				}
				return x, y
			}
			var line, area ui.Path
			x0, _ := at(0)
			xn, _ := at(len(values) - 1)
			area.MoveTo(x0, r.Y+r.H)
			for i := range values {
				x, y := at(i)
				if i == 0 {
					line.MoveTo(x, y)
				} else {
					line.LineTo(x, y)
				}
				area.LineTo(x, y)
			}
			area.LineTo(xn, r.Y+r.H).Close()
			p.FillPath(&area, ink.Alpha(0.12*draw))
			p.StrokePath(line.Trim(0, draw), t.Space(0.5), ink)
			if draw >= 1 {
				x, y := at(len(values) - 1)
				d := t.Space(2.5)
				p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, ink, 999)
			}
		}))
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			for i, p := range points {
				if len(points) > 7 && i != 0 && i != len(points)-1 {
					continue
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				label := kit.Muted(p.Label).Style(s.FontSize(t.Rem(0.7)), s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true))
				if i == len(points)-1 {
					// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
					label.TextAlign(s.End)
				} else if i > 0 {
					// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
					label.TextAlign(s.Center)
				}
			}
		})
		latest := points[len(points)-1]
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Padding(t.Space(2.5), 0, 0, 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			for i, part := range []struct {
				name  string
				value float64
				ink   s.Color
			}{{o.Assets, latest.Assets, s.Palette.Success}, {o.Debts, latest.Debts, s.Palette.Danger}} {
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Grow(1), s.Basis(0), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .Background(part.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(s.NoShrink(true), s.Radius(999), s.Background(part.ink))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(part.name).Style(s.FontSize(t.Rem(0.75)))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						money(part.value, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)))
					})
				})
			}
		})
	})
	return root
}
