package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaginatedOptions 用于配置 Paginated。
type PaginatedOptions struct {
	// Size is rows per page; zero gives 10.
	Size int
	// Of takes the page and the page count.
	Prev, Next, Of string
}

// Paginated pages a table from 0; pages cross-fade.
func Paginated(label string, cols []Column, n int, cell func(row, col int), page *int, o PaginatedOptions) ui.Element {
	c := ui.Current()
	columns("Paginated", label, cols)
	if n < 0 || cell == nil || page == nil || o.Size < 0 {
		panic(fmt.Sprintf("data: Paginated %q needs a row count, cells, a page and a size", label))
	}
	if o.Size == 0 {
		o.Size = 10
	}
	pages := max(1, (n+o.Size-1)/o.Size)
	if !valid(*page, pages) {
		panic(fmt.Sprintf("data: Paginated %q page %d is not among %d", label, *page, pages))
	}
	def(&o.Prev, "Previous page")
	def(&o.Next, "Next page")
	def(&o.Of, "Page %d of %d")
	t := ui.Untrack(c.Theme)
	root := frame(label)
	// shown follows the page either way: the arrows write it, and a page the
	// app set from the outside reaches the view a tick later.
	shown := host(page)
	return root.Children(func() {
		head(root, "Paginated", cols, nil, nil, nil)
		// The page's rows are made anew for the page, entering as they arrive:
		// 1.0's view is assembled once, so the page swap is a keyed rebuild.
		ui.DynamicOn(shown.Get, func(at int) {
			ui.Column().Style(s.Width(s.Fill), kit.Enter).Children(func() {
				for i := at * o.Size; i < min(n, (at+1)*o.Size); i++ {
					i := i
					line(hovered(nil), cols, nil, func(col int) { cell(i, col) }).Key(i)
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.End), s.Padding(theme.InsetBar.Pad()), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			// The count and the arrows read the page as they paint: a frozen
			// page would leave the footer naming the old one.
			kit.Numeric(func() string { return fmt.Sprintf(o.Of, shown.Get()+1, pages) }).Style(s.TextColor(s.Palette.TextMuted))
			for i, step := range []struct {
				name, glyph string
				by          int
			}{{o.Prev, "chevron-left", -1}, {o.Next, "chevron-right", 1}} {
				step := step
				b := kit.Press(ui.ButtonBase().Label(step.name).Tooltip(step.name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).
					Disabled(func() bool { return !valid(shown.Get()+step.by, pages) })).Key(i)
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
					ui.Icon(icon.Must(step.glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				})
				b.OnClick(func() {
					to := shown.Get() + step.by
					if !valid(to, pages) {
						return
					}
					shown.Set(to)
					sound.Play(sound.Tick)
					kit.Log("Paginated", "page", "index", to)
				})
			}
		})
	})
}
