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
//
// In 1.0 the page is a signal mirroring *page; the slot row is redrawn with
// ui.Dynamic because which pages show depends on the current one, and each
// button's tint/check reads the signal through a binding.
func Pagination(label string, page *int, pages int, o PaginationOptions) ui.Element {
	c := ui.Current()
	if label == "" || page == nil || pages < 1 || *page < 1 || *page > pages {
		panic(fmt.Sprintf("navigation: Pagination %q needs a page from 1 to %d", label, pages))
	}
	def(&o.Prev, "Previous")
	def(&o.Next, "Next")
	def(&o.Page, "Page %d")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(1))).FocusGroup(ui.Horizontal).Label(label)
	sel := ptrInt(page)
	to := func(p int) {
		sel.Set(p)
		sound.Play(sound.Tick)
		kit.Log("Pagination", "paged", "page", p)
	}
	return root.Children(func() {
		pageButton(o.Prev, "chevron-left", nil, func() bool { return sel.Peek() == 1 }).OnClick(func() {
			if p := sel.Peek() - 1; p >= 1 {
				to(p)
			}
		})
		// Which pages show (and where the gaps fall) depends on the current one,
		// so the run of buttons is redrawn whenever the page signal moves.
		ui.Dynamic(func() {
			for n, p := range slots(sel.Get(), pages) {
				if p == 0 {
					ui.Text("…").Style(s.TextColor(s.Palette.TextMuted), s.Width(t.Space(6)), s.TextAlign(s.Center)).Key(-n)
					continue
				}
				on := func() bool { return sel.Get() == p }
				b := pageButton(fmt.Sprintf(o.Page, p), "", on, nil).Checked(on).Key(p)
				// The current page springs in; on a redraw only the page that just
				// became current is built with a pop, the rest stay put.
				if p == sel.Peek() {
					pop(b)
				}
				b.Children(func() { kit.Numeric(strconv.Itoa(p)) })
				b.OnClick(func() {
					if p != sel.Peek() {
						to(p)
					}
				})
			}
		})
		pageButton(o.Next, "chevron-right", nil, func() bool { return sel.Peek() == pages }).OnClick(func() {
			if p := sel.Peek() + 1; p <= pages {
				to(p)
			}
		})
	})
}

// pageButton is a square page or arrow button. on/off are bindings so the tint
// and the disabled look follow the current page after the single build pass;
// hover darkens via a tracked signal instead of polling Hovered().
func pageButton(name, glyph string, on, off func() bool) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	b := kit.Press(ui.ButtonBase().Label(name).Style(s.Width(t.Space(9)), s.Height(t.Space(9)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)))
	if off != nil {
		b = b.Disabled(off)
	}
	hot := wireHover(b)
	isOn := func() bool { return on != nil && on() }
	bg := func() s.Color {
		switch {
		case isOn():
			return s.Palette.Accent
		case hot.Get():
			return s.Palette.SurfaceHover
		default:
			return s.Palette.SurfaceHover.Alpha(0)
		}
	}
	fg := func() s.Color {
		if isOn() {
			return s.Palette.AccentText
		}
		return s.Palette.Text
	}
	b = b.Style(s.Background(bg), s.TextColor(fg), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
	if glyph != "" {
		b.Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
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

// pop springs e from small once, as it is built: ui.Keyframes starts playing on
// creation and holds its last value, so the button dips and settles (crychic.pop).
func pop(e ui.Element) {
	k := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 1}, {At: time.Millisecond, Value: 0.8}, {At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	e.Style(s.ScaleX(k.Get), s.ScaleY(k.Get))
}
