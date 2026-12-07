package dashboard

import (
	"fmt"
	"math"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageView is one page and its views.
type PageView struct {
	Path  string
	Views int
}

// TopPagesOptions word the card; Views takes the total.
type TopPagesOptions struct{ Title, Views string }

// TopPages ranks pages with a views bar behind each row.
func TopPages(pages []PageView, o TopPagesOptions) ui.Element {
	c := ui.Current()
	if len(pages) == 0 {
		panic("dashboard: TopPages needs pages")
	}
	names, peak, total := make([]string, len(pages)), 1, 0
	for i, page := range pages {
		if page.Views < 0 {
			panic(fmt.Sprintf("dashboard: TopPages page %q needs views of zero or more", page.Path))
		}
		names[i] = page.Path
		peak = max(peak, page.Views)
		if total > math.MaxInt-page.Views {
			panic("dashboard: TopPages total overflows")
		}
		total += page.Views
	}
	unique("TopPages", names)
	def(&o.Title, "Top pages")
	def(&o.Views, "%s views")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("file-text", o.Title, func() { kit.Chip(fmt.Sprintf(o.Views, number(total)), s.Palette.TextMuted) })
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(theme.InsetRow.Pad()))
		list.Children(func() {
			for i, page := range pages {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(page.Path)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				w := row.AnimateTo("w", float32(page.Views)/float32(peak), ui.Smooth)
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				ink := row.AnimateColor("ink", s.Palette.Accent.Alpha(0.08+0.06*unit(row.Hovered())), ui.Snappy)
				row.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w, H: r.H}, ink, t.Radius)
				}))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(strconv.Itoa(i+1)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(4)), s.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(page.Path).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(number(page.Views)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			}
		})
	})
	return root
}
