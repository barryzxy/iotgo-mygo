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

// TableFooterOptions 用于配置 TableFooter。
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
	p, sz := host(page), host(size)
	pages := func() int { return max(1, (total+sz.Get()-1)/sz.Get()) }
	// 校验只在装配这一轮读一眼，包进 ui.Untrack 是说清这里本就不打算订阅：
	// 翻页按钮的可用交给下面的 Disabled 绑定，它随信号现问 pages。
	if n := ui.Untrack(pages); !valid(*page, n) {
		panic(fmt.Sprintf("data: TableFooter page %d is not among %d", *page, n))
	}
	def(&o.Rows, "Rows per page")
	def(&o.Range, "%d–%d of %d")
	def(&o.Prev, "Previous page")
	def(&o.Next, "Next page")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(4)), style.Align(style.Center), style.Justify(style.End), style.Padding(theme.InsetBar.Pad()))
	turn := func(to int) {
		// The page goes through the signal as well as the pointer, so the
		// range text and the end stops follow it in the same frame.
		p.Set(to)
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
		// The choice reaches the host through Changed: the pointer a choice
		// writes lands a tick after the handler runs, so reading *pick in
		// OnChange would still see the old size.
		choice.Select(o.Rows, choice.SelectOptions[string]{Items: names, Selected: &pick, Changed: func(v string) {
			n, _ := strconv.Atoi(v)
			sz.Set(n)
			p.Set(0)
			root.SetChanged()
			kit.Log("TableFooter", "size", "rows", n)
		}})
		// The range reads the page and the size as it paints: a view is
		// built once in 1.0, so a range frozen at build would keep saying
		// "1–10 of 42" however far the user pages.
		kit.Numeric(func() string {
			pg, n := p.Get(), sz.Get()
			return fmt.Sprintf(o.Range, min(total, pg*n+1), min(total, (pg+1)*n), total)
		}).Style(style.TextColor(style.Palette.TextMuted))
		for i, step := range []struct {
			name, glyph string
			delta       int
		}{{o.Prev, "chevron-left", -1}, {o.Next, "chevron-right", 1}} {
			delta := step.delta
			b := kit.Press(ui.ButtonBase().Label(step.name).Tooltip(step.name).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius))).
				Disabled(func() bool { return !valid(p.Get()+delta, pages()) }).Key(i)
			bHot := kit.
				Hover(b)

			b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
				ui.Icon(icon.Must(step.glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
			})
			b.OnClick(func() {
				turn(p.Peek() + delta)
			})
		}
	})
	return root
}
