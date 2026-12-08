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
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("file-text", o.Title, func() { kit.Chip(fmt.Sprintf(o.Views, number(total)), s.Palette.TextMuted) })
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(theme.InsetRow.Pad()))
		list.Children(func() {
			for i, page := range pages {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius)).Key(page.Path)
				rowHot := kit.Hover(row)

				target := float32(page.Views) / float32(peak)
				w := ui.AnimateTo(func() float32 { return target }, ui.Smooth)
				ink := ui.AnimateColorTo(func() s.Color {
					return s.Palette.Accent.Alpha(0.08 + 0.06*unit(rowHot.Get()))
				}, ui.Snappy)
				row.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w.Get(), H: r.H}, ink.Get(), t.Radius)
				}))
				kit.Stagger(list, row, i).Children(func() {
					kit.Numeric(strconv.Itoa(i+1)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(4)), s.NoShrink(true))
					ui.Text(page.Path).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					kit.Numeric(number(page.Views)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			}
		})
	})
	return root
}
