package finance

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Holding is one market position; Name is optional.
type Holding struct {
	Symbol, Name  string
	Shares, Price float64
	Change        float64
}

// HoldingsOptions word the card; Shares takes the share count.
type HoldingsOptions struct{ Title, Shares string }

// Holdings lists positions with value and change under a total.
func Holdings(positions []Holding, currency string, o HoldingsOptions) ui.Element {
	c := ui.Current()
	if len(positions) == 0 || currency == "" {
		panic("finance: Holdings needs positions and a currency")
	}
	total := 0.0
	for _, p := range positions {
		if p.Symbol == "" || p.Shares < 0 || p.Price < 0 || !finite(p.Shares) || !finite(p.Price) || !finite(p.Change) {
			panic(fmt.Sprintf("finance: Holdings position %q needs finite shares, price and change", p.Symbol))
		}
		total += p.Shares * p.Price
	}
	if !finite(total) {
		panic("finance: Holdings total overflows")
	}
	def(&o.Title, "Holdings")
	def(&o.Shares, "%s shares")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("briefcase", o.Title, func() { money(total, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(3), t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, p := range positions {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .BorderColor(s.Palette.Border.Alpha(unit(i < len(positions)-1))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), 0), s.BorderColor(s.Palette.
					Border.Alpha(unit(i < len(positions)-1))), s.BorderWidth(0, 0, 1, 0))
				kit.Stagger(list, row, i).Children(func() {
					symbolTile(p.Symbol)
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(p.Symbol).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
						meta := fmt.Sprintf(o.Shares, strconv.FormatFloat(p.Shares, 'f', -1, 64))
						if p.Name != "" {
							meta = p.Name + " · " + meta
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(meta).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
					})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						money(p.Shares*p.Price, currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)))
						changePill(p.Change)
					})
				})
			}
		})
	})
	return root
}
