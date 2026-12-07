package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaginationOptions tune a Pagination.
type PaginationOptions struct {
	// Prev, Next name arrows; Page names a page.
	Prev, Next, Page string
}

// Pagination lists pages with gaps; the current pops.
func Pagination(label string, page *int, pages int, o PaginationOptions) ui.Element {
	c := ui.Current()
	if label == "" || page == nil || pages < 1 || *page < 1 || *page > pages {
		panic(fmt.Sprintf("navigation: Pagination %q needs a page from 1 to %d", label, pages))
	}
	def(&o.Prev, "Previous")
	def(&o.Next, "Next")
	def(&o.Page, "Page %d")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(1))).FocusGroup(ui.Horizontal).Label(label)
	shown := *page
	to := func(p int) {
		*page = p
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Pagination", "paged", "page", p)
	}
	return root.Children(func() {
		pageButton(o.Prev, "chevron-left", false, shown == 1).OnClick(func() {
			to(shown - 1)
		})
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for n, p := range slots(shown, pages) {
			if p == 0 {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(-n)
				// TODO(mygo 1.0): .Width(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("…").Style(s.TextColor(s.Palette.TextMuted), s.Width(t.Space(6)), s.TextAlign(s.Center))
				continue
			}
			c.Key(p)
			b := pageButton(fmt.Sprintf(o.Page, p), "", p == shown, false).Checked(p == shown)
			pop(b, p == shown)
			b.Children(func() { kit.Numeric(strconv.Itoa(p)) })
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if b.Clicked() && p != shown {
				to(p)
			}
		}
		pageButton(o.Next, "chevron-right", false, shown == pages).OnClick(func() {
			to(shown + 1)
		})
	})
}

// pageButton is a square page or arrow button.
func pageButton(name, glyph string, on, off bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(name).Size(t.Space(9), t.Space(9)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius))).Disabled(off)
	bg, fg := s.Palette.SurfaceHover.Alpha(0), s.Palette.Text
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case on:
		bg, fg = s.Palette.Accent, s.Palette.AccentText
	case b.Hovered():
		bg = s.Palette.SurfaceHover
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Background(b.AnimateColor("bg", bg, ui.Snappy)).TextColor(b.AnimateColor("fg", fg, ui.Snappy))
	if glyph != "" {
		b.Children(func() { ui.Icon(icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx) })
	}
	return b
}

// slots lists pages around page; 0 is a gap.
func slots(page, pages int) []int {
	keep := []int{1, pages, page - 1, page, page + 1}
	if page <= 4 {
		keep = append(keep, 2, 3, 4, 5)
	}
	if page >= pages-3 {
		keep = append(keep, pages-4, pages-3, pages-2, pages-1)
	}
	if pages <= 7 {
		keep = keep[:0]
		for p := 1; p <= pages; p++ {
			keep = append(keep, p)
		}
	}
	slices.Sort(keep)
	var out []int
	for _, p := range slices.Compact(keep) {
		if p < 1 || p > pages {
			continue
		}
		if len(out) > 0 && p > out[len(out)-1]+1 {
			out = append(out, 0)
		}
		out = append(out, p)
	}
	return out
}

// pop springs e from small whenever on turns true.
func pop(e ui.Element, on bool) {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	run := ui.Local(e, "run", func() uint64 { return 0 })
	was := ui.Local(e, "was", func() bool { return on })
	if on && !*was {
		*run++
	}
	*was = on
	if *run == 0 {
		return
	}
	k := e.Keyframes("crychic.pop", []ui.Keyframe{{Value: 1}, {At: time.Millisecond, Value: 0.8},
		{At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Run: *run})
	e.Scale(k, k)
}
