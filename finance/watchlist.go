package finance

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WatchItem is one watched symbol and its recent prices.
type WatchItem struct {
	Symbol, Name  string
	Price, Change float64
	Points        []float64
}

// WatchlistOptions word the card.
type WatchlistOptions struct{ Title string }

// Watchlist lists symbols with sparklines and change; cue Select.
func Watchlist(items []WatchItem, currency string, selected *int, o WatchlistOptions) ui.Element {
	c := ui.Current()
	if len(items) == 0 || currency == "" || selected == nil || *selected < -1 || *selected >= len(items) {
		panic("finance: Watchlist needs items, a currency and a selection or -1")
	}
	for i, item := range items {
		if item.Symbol == "" || item.Price < 0 || !finite(item.Price) || !finite(item.Change) || len(item.Points) < 2 ||
			slices.IndexFunc(items, func(w WatchItem) bool { return w.Symbol == item.Symbol }) != i {
			panic(fmt.Sprintf("finance: Watchlist item %q needs a unique symbol, finite values and two points", item.Symbol))
		}
	}
	def(&o.Title, "Watchlist")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("activity", o.Title, func() { kit.Chip(fmt.Sprint(len(items)), s.Palette.TextMuted) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5))).FocusGroup(ui.Vertical)
		list.Children(func() {
			for i, item := range items {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(item.Symbol)
				on := i == *selected
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := kit.Press(ui.ButtonBase().Label(item.Symbol).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(row.Hovered())).Mix(s.Palette.Accent.Alpha(0.1), unit(on))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					symbolTile(item.Symbol)
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(item.Symbol).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
						if item.Name != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(item.Name).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						}
					})
					sparkline(item.Points, changeInk(t, item.Change))
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						money(item.Price, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)))
						changePill(item.Change)
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				row.OnClick(func() {
					if !on {
						*selected = i
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Watchlist", "selected", "index", i)
					}
				})
			}
		})
	})
	return root
}

// sparkline draws points as a line over a faint area.
func sparkline(points []float64, ink s.Color) ui.Element {
	c := ui.Current()
	lo, hi := points[0], points[0]
	for _, point := range points {
		if !finite(point) {
			panic("finance: sparkline points must be finite")
		}
		lo, hi = min(lo, point), max(hi, point)
	}
	span := hi - lo
	if !finite(span) {
		panic("finance: sparkline range overflows")
	}
	t := c.Theme()
	box := ui.Box().Style(s.Width(t.Space(18)), s.Height(t.Space(8))).Style(s.NoShrink(true))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	draw := box.Keyframes("crychic.draw", []ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	return box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		var line, area ui.Path
		pad := t.Space(0.5)
		area.MoveTo(r.X, r.Y+r.H)
		for i, point := range points {
			x := r.X + r.W*float32(i)/float32(len(points)-1)
			y := r.Y + r.H/2
			if hi > lo {
				y = r.Y + pad + (r.H-2*pad)*(1-float32((point-lo)/span))
			}
			if i == 0 {
				line.MoveTo(x, y)
			} else {
				line.LineTo(x, y)
			}
			area.LineTo(x, y)
		}
		area.LineTo(r.X+r.W, r.Y+r.H).Close()
		p.FillPath(&area, ink.Alpha(0.12*draw))
		p.StrokePath(line.Trim(0, draw), t.Space(0.4), ink)
	}))
}
