package navigation

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaginationOptions 调整 Pagination。
type PaginationOptions struct {
	// 上一个、下一个名称箭头；页面命名一个页面。
	Prev, Next, Page string
}

// Pagination 列出页码、中间留缺口；当前那一颗会被顶出来。
//
// 1.0 里页码是一支镜像 *page 的信号；槽位行用 ui.Dynamic 重画，因为显示哪些页
// 取决于当前页，而每颗按钮的底色与对勾都是经绑定读这支信号。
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
		// 显示哪些页面（以及空白在哪里）取决于当前页面，
		// 因此，只要页面信号移动，按钮的运行就会重新绘制。
		ui.Dynamic(func() {
			for n, p := range slots(sel.Get(), pages) {
				if p == 0 {
					ui.Text("…").Style(s.TextColor(s.Palette.TextMuted), s.Width(t.Space(6)), s.TextAlign(s.Center)).Key(-n)
					continue
				}
				on := func() bool { return sel.Get() == p }
				b := pageButton(fmt.Sprintf(o.Page, p), "", on, nil).Checked(on).Key(p)
				// 当前页会弹进来；重画时只有刚变成当前页的那一颗是带着 pop 建的，
				// 其余原样不动。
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

// pageButton 是一颗方形的页码或箭头按钮。on/off 是绑定，所以在只跑一趟的装配之后，
// 底色与禁用模样仍能跟着当前页走；悬停变深是靠一支被跟踪的信号，
// 而不是轮询 Hovered()。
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

// 槽列出页面周围的页面； 0 是一个间隙。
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

// pop 在建好时把 e 从略小弹回原大。
// ui.Keyframes 一创建就开始，并停在最后一帧。
func pop(e ui.Element) {
	k := ui.Keyframes([]ui.Keyframe{{At: 0, Value: 1}, {At: time.Millisecond, Value: 0.8}, {At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	e.Style(s.ScaleX(k.Get), s.ScaleY(k.Get))
}
