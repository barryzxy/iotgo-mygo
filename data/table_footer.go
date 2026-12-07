package data

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TableFooterOptions tune a TableFooter.
type TableFooterOptions struct {
	// Sizes offered; nil gives 10, 25, 50.
	Sizes []int
	// Range takes first, last and total rows.
	Rows, Range, Prev, Next string
}

// TableFooter picks page size and pages from 0.
func TableFooter(total int, page, size *int, o TableFooterOptions) ui.Element {
	c := ui.Current()
	if o.Sizes == nil {
		o.Sizes = []int{10, 25, 50}
	}
	if total < 0 || page == nil || size == nil || !slices.Contains(o.Sizes, *size) {
		panic("data: TableFooter needs a total, a page and an offered size")
	}
	for _, s := range o.Sizes {
		if s <= 0 {
			panic(fmt.Sprintf("data: TableFooter size %d is not positive", s))
		}
	}
	pages := max(1, (total+*size-1) / *size)
	if !valid(*page, pages) {
		panic(fmt.Sprintf("data: TableFooter page %d is not among %d", *page, pages))
	}
	def(&o.Rows, "Rows per page")
	def(&o.Range, "%d–%d of %d")
	def(&o.Prev, "Previous page")
	def(&o.Next, "Next page")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(4)), style.Align(style.Center), style.Justify(style.End), style.Padding(theme.InsetBar.Pad()))
	turn := func(to int) {
		*page = to
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("TableFooter", "page", "index", to)
	}
	root.Children(func() {
		kit.Muted(o.Rows)
		var names []string
		for _, s := range o.Sizes {
			names = append(names, strconv.Itoa(s))
		}
		pick := strconv.Itoa(*size)
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if choice.Dropdown(o.Rows, names, &pick).Changed() {
			*size, _ = strconv.Atoi(pick)
			*page = 0
			root.SetChanged()
			kit.Log("TableFooter", "size", "rows", *size)
		}
		first, last := min(total, *page**size+1), min(total, (*page+1)**size)
		kit.Numeric(fmt.Sprintf(o.Range, first, last, total)).Style(style.TextColor(style.Palette.TextMuted))
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, step := range []struct {
			name, glyph string
			to          int
		}{{o.Prev, "chevron-left", *page - 1}, {o.Next, "chevron-right", *page + 1}} {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			b := kit.Press(ui.ButtonBase().Label(step.name).Tooltip(step.name).Size(t.Space(8), t.Space(8)).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius))).
				Disabled(!valid(step.to, pages))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Background(b.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).Children(func() {
				ui.Icon(icon.Must(step.glyph)).Size(theme.IconSizePx, theme.IconSizePx)
			})
			b.OnClick(func() {
				turn(step.to)
			})
		}
	})
	return root
}
